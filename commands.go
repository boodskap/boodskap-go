// SPDX-License-Identifier: Apache-2.0

package boodskap

// Commands: asked for or handed over a held connection, done in order, answered.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/boodskap/boodskap-go/api"
)

// Command is what the Space asks the Thing to do: a name, and sometimes a value.
type Command struct {
	ID   string
	Name string
	// Value is a bool, a float64 or a string; nil when it is a plain press.
	Value any
}

func (c Command) String() string {
	return fmt.Sprintf("Command(id=%q, name=%q, value=%v)", c.ID, c.Name, c.Value)
}

// What the API hands over for one command.
type commandRow struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Name  string `json:"name"`
	Value any    `json:"value"`
}

// errAway: worth asking again later.
var errAway = errors.New("the API did not answer")

// How many commands done here are remembered, to do one handed out twice only once.
const remembered = 500

// commands is what a client remembers while it listens, and the two things it asks of the API.
// Only the listening goroutine uses it.
type commands struct {
	client    *Client
	url       string
	ack       string
	socketURL string
	last      string
	handled   []string
	// Done here, but the Space may not know yet: it is told again until it does.
	unanswered []string
}

func newCommands(client *Client) *commands {
	// The paths as the API documents them, after the Space address.
	under := strings.Index(api.PathMessages, "{key}") + len("{key}")
	return &commands{
		client: client,
		url:    client.address + api.PathCommands[under:],
		ack:    client.address + api.PathAck[under:],
		// Where a connection is held for commands: the Space's address, as a WebSocket.
		socketURL: "ws" + strings.TrimPrefix(client.address, "http") + "/socket",
	}
}

// ask gives the commands that wait, oldest first. *ProblemError: this will never work (a wrong
// token, no such Space). Any other error: worth asking again later.
func (c *commands) ask() ([]commandRow, error) {
	address := c.url
	if c.last != "" {
		address += "?after=" + url.QueryEscape(c.last)
	}
	status, header, body, err := c.client.ask(http.MethodGet, address, nil, nil)
	if err != nil {
		return nil, errAway
	}
	if status == 401 || status == 403 || status == 404 {
		return nil, api.ReadProblem(status, header.Get("Content-Type"), body)
	}
	if status < 200 || status >= 300 {
		return nil, errAway
	}
	var page struct {
		Data []json.RawMessage `json:"data"`
	}
	if json.Unmarshal(body, &page) != nil {
		return nil, errAway
	}
	rows := make([]commandRow, 0, len(page.Data))
	for _, raw := range page.Data {
		var row commandRow
		if json.Unmarshal(raw, &row) == nil && row.ID != "" {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

// take gives the command to do now; false when it was already done here (the API hands one out
// again when it did not hear the answer).
func (c *commands) take(row commandRow) (Command, bool) {
	c.last = row.ID
	for _, id := range c.handled {
		if id == row.ID {
			return Command{}, false
		}
	}
	c.handled = append(c.handled, row.ID)
	if len(c.handled) > remembered {
		c.handled = c.handled[len(c.handled)-remembered:]
	}
	return Command{ID: row.ID, Name: row.Name, Value: row.Value}, true
}

func (c *commands) done(command Command) { c.unanswered = append(c.unanswered, command.ID) }

// answer tells the Space what was done. Gone or too late: nothing more to say. Anything else: it is
// said again next round.
func (c *commands) answer() {
	waiting := c.unanswered
	c.unanswered = nil
	for _, id := range waiting {
		status, _, _, err := c.client.ask(http.MethodPost, strings.Replace(c.ack, "{command}", url.PathEscape(id), 1), []byte{}, nil)
		if err != nil {
			status = 0
		}
		if !(status >= 200 && status < 300 || status == 404 || status == 409) {
			c.unanswered = append(c.unanswered, id)
		}
	}
}

type listenOptions struct {
	every time.Duration
	hold  bool
}

// ListenOption changes how OnCommand listens.
type ListenOption func(*listenOptions)

// Every says how often the Thing asks for commands while no connection is held (2 seconds).
func Every(gap time.Duration) ListenOption { return func(o *listenOptions) { o.every = gap } }

// WithoutHold only asks: no connection is held open.
func WithoutHold() ListenOption { return func(o *listenOptions) { o.hold = false } }

// Listening is what OnCommand returns. Stop stops listening.
type Listening struct {
	client   *Client
	commands *commands
	handler  func(Command) error
	every    time.Duration
	held     *held

	stopOnce sync.Once
	stopped  chan struct{}
	finished chan struct{}
	// The goroutine that runs the handler, so a Stop from inside the handler does not wait for itself.
	runner atomic.Uint64

	mu   sync.Mutex
	rows []commandRow
	// Something was handed over, or the held connection came or went: look now.
	wake chan struct{}
}

// OnCommand does what the Space asks. handler is called for each command, in order. When it returns
// nil the Space is told it was done; when it returns an error (or panics) the Space is not told, and
// WithOnProblem hears why. A connection is held open, so a command arrives the moment it is sent;
// while it is away (or WithoutHold) the Thing asks every two seconds (Every). It needs the Thing's
// own token. Stop on what it returns stops listening; so does Close.
func (c *Client) OnCommand(handler func(Command) error, opts ...ListenOption) (*Listening, error) {
	if c.o.thing != "" {
		return nil, errors.New("OnCommand needs the Thing's own token, not an API key with a Thing's name")
	}
	o := listenOptions{every: 2 * time.Second, hold: true}
	for _, opt := range opts {
		opt(&o)
	}
	c.listenMu.Lock()
	before := c.listening
	c.listenMu.Unlock()
	if before != nil {
		before.Stop() // one listener at a time: two would take each other's commands
	}
	c.listenMu.Lock()
	defer c.listenMu.Unlock()
	c.mu.Lock()
	closed := c.closed
	c.mu.Unlock()
	if closed {
		return nil, problem("This client is closed.")
	}
	if c.commands == nil {
		c.commands = newCommands(c)
	}
	l := &Listening{
		client:   c,
		commands: c.commands,
		handler:  handler,
		every:    max(100*time.Millisecond, o.every),
		stopped:  make(chan struct{}),
		finished: make(chan struct{}),
		wake:     make(chan struct{}, 1),
	}
	if o.hold {
		l.held = newHeld(c.commands.socketURL, c.token, c.o.timeout, c.o.retry, c.o.maxRetry, l.hand, l.look)
	}
	c.listening = l
	go l.listen()
	return l, nil
}

// Stop stops listening, and returns when it has: a question already on its way is answered, and
// every command that was taken is run, never taken and then forgotten. A command asked from now on
// waits for the next OnCommand.
func (l *Listening) Stop() {
	l.stopOnce.Do(func() { close(l.stopped) })
	if l.runner.Load() == goroutineID() {
		return // called by the handler: the listener ends when the handler returns
	}
	if l.held != nil {
		l.held.stop()
	}
	select {
	case <-l.finished:
	case <-time.After(l.client.o.timeout*2 + 3*time.Second):
	}
}

func (l *Listening) isStopped() bool {
	select {
	case <-l.stopped:
		return true
	default:
		return false
	}
}

// hand is called by the held connection with a command.
func (l *Listening) hand(row commandRow) {
	l.mu.Lock()
	l.rows = append(l.rows, row)
	l.mu.Unlock()
	l.look()
}

func (l *Listening) look() {
	select {
	case l.wake <- struct{}{}:
	default:
	}
}

func (l *Listening) listen() {
	defer close(l.finished)
	l.runner.Store(goroutineID())
	client, wait := l.client, l.every
	for !l.isStopped() {
		var err error
		if l.held != nil && l.held.isReady() {
			// Commands come by themselves; what was done is still told.
			l.commands.answer()
		} else {
			err = l.round()
		}
		var never *ProblemError
		switch {
		case err == nil:
			wait = l.every
		case errors.As(err, &never):
			// A wrong token, no such Space: this will never work, so stop asking.
			l.stopOnce.Do(func() { close(l.stopped) })
			client.tell(err)
		default:
			wait = longer(wait, client.o.retry, client.o.maxRetry)
		}
		l.handed(wait)
	}
	// Stopped: what the connection handed over before it said goodbye is still run.
	if l.held != nil {
		l.held.stop()
	}
	l.handed(0)
	l.commands.answer()
}

// handed does what the held connection handed over; it waits up to wait for the first.
func (l *Listening) handed(wait time.Duration) {
	if wait > 0 && !l.isStopped() {
		timer := time.NewTimer(wait)
		select {
		case <-l.wake:
		case <-l.stopped:
		case <-timer.C:
		}
		timer.Stop()
	}
	for {
		l.mu.Lock()
		if len(l.rows) == 0 {
			l.mu.Unlock()
			return
		}
		row := l.rows[0]
		l.rows = l.rows[1:]
		l.mu.Unlock()
		l.do(row)
		l.commands.answer()
	}
}

func (l *Listening) do(row commandRow) {
	command, fresh := l.commands.take(row)
	if !fresh {
		return
	}
	if err := l.run(command); err != nil {
		l.client.tell(problem(fmt.Sprintf("The command %q was not done: %s", command.Name, err)))
		return
	}
	l.commands.done(command)
}

func (l *Listening) run(command Command) (err error) {
	defer func() {
		if broke := recover(); broke != nil {
			err = fmt.Errorf("%v", broke)
		}
	}()
	return l.handler(command)
}

func (l *Listening) round() error {
	l.commands.answer()
	rows, err := l.commands.ask()
	if err != nil {
		return err
	}
	// What was taken is run, also when Stop came while the question was on its way.
	for _, row := range rows {
		l.do(row)
	}
	l.commands.answer()
	return nil
}

// goroutineID reads this goroutine's number from its own stack trace ("goroutine 12 [running]:").
func goroutineID() uint64 {
	var buffer [64]byte
	text := bytes.TrimPrefix(buffer[:runtime.Stack(buffer[:], false)], []byte("goroutine "))
	var id uint64
	for _, digit := range text {
		if digit < '0' || digit > '9' {
			break
		}
		id = id*10 + uint64(digit-'0')
	}
	return id
}
