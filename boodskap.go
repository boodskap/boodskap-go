// SPDX-License-Identifier: Apache-2.0

// Package boodskap sends values to a Space as one of its Things.
//
//	thing, _ := boodskap.Connect("YOUR_SPACE_ADDRESS", "YOUR_THING_TOKEN")
//	thing.Send(map[string]any{"temperature": 21.5})
//	thing.Flush()
//
// Send returns at once: a small queue waits while the network is away, tries again with a growing
// wait, and stops at a limit of the plan, saying which one. Every message carries a random
// Idempotency-Key that stays the same over every try, so a retry is never counted twice.
//
// License: Apache-2.0.
package boodskap

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	mathrand "math/rand/v2"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/boodskap/boodskap-go/api"
)

// The one 429 that means "slow down and try again" and not "a limit of your plan is reached".
const slowDown = "apiRequestsPerMinute"

// What comes before the Space's key in an address, and after it for messages: as the API documents them.
var (
	spacePrefix    = api.PathMessages[:strings.Index(api.PathMessages, "{key}")]
	messagesSuffix = api.PathMessages[strings.Index(api.PathMessages, "{key}")+len("{key}"):]
	spaceAddress   = regexp.MustCompile(`^https?://[^/]+` + regexp.QuoteMeta(spacePrefix) + `[^/]+$`)
)

// ProblemError says why a message was not delivered and will not be, or why a command was not done.
// Status is the API's answer (401 for a wrong token); 0 when the API was not what refused.
type ProblemError = api.ProblemError

// LimitError says a limit of the plan is reached. Sending again does not help until it is raised or
// the period ends.
type LimitError struct {
	// Meter is which limit, for example messagesPerMonth.
	Meter string
	// Used and Limit are how much is used and how much the plan allows (0 when the API did not say).
	Used, Limit float64
	// Problem is the API's whole answer.
	Problem *ProblemError
}

func (e *LimitError) Error() string {
	if e.Problem != nil && e.Problem.Detail != "" {
		return e.Problem.Detail
	}
	return fmt.Sprintf("The limit %s is reached.", e.Meter)
}

// Unwrap gives the API's answer, so errors.As finds a *ProblemError too.
func (e *LimitError) Unwrap() error { return e.Problem }

func problem(text string) *ProblemError { return &ProblemError{Detail: text} }

// Accepted is what the API answers when it takes a message.
type Accepted struct {
	Accepted bool   `json:"accepted"`
	Thing    string `json:"thing"`
	// Signals are the values it read from the message, each a Signal of the Thing.
	Signals []Signal `json:"signals"`
	Usage   Usage    `json:"usage"`
	// Note is said when the message was kept but could not be read.
	Note string `json:"note,omitempty"`
}

// Signal is one kind of value a Thing sends.
type Signal struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// Usage is how much of the plan's messages is used. Limit is nil when there is none.
type Usage struct {
	Used  float64  `json:"used"`
	Limit *float64 `json:"limit"`
	Warn  bool     `json:"warn"`
}

// Sent is a message on its way.
type Sent struct {
	done     chan struct{}
	accepted *Accepted
	err      error
	once     sync.Once
}

// Done is closed when the API answered, or the message was given up on.
func (s *Sent) Done() <-chan struct{} { return s.done }

// Result waits for the API's answer, or says why the message was not taken.
func (s *Sent) Result() (*Accepted, error) {
	<-s.done
	return s.accepted, s.err
}

func (s *Sent) settle(accepted *Accepted, err error) bool {
	settled := false
	s.once.Do(func() {
		s.accepted, s.err, settled = accepted, err, true
		close(s.done)
	})
	return settled
}

type options struct {
	thing     string
	queueSize int
	retry     time.Duration
	maxRetry  time.Duration
	timeout   time.Duration
	onProblem func(error)
}

// Option changes how a client works. See the With functions.
type Option func(*options)

// WithThing sends as this Thing. For an API key only: a Thing's own token already says which Thing.
func WithThing(name string) Option { return func(o *options) { o.thing = name } }

// WithQueueSize says how many messages may wait (1,000). When more wait, the oldest are dropped.
func WithQueueSize(size int) Option { return func(o *options) { o.queueSize = size } }

// WithRetry says how long the first wait before trying again is (1 second). Each wait after is longer.
func WithRetry(first time.Duration) Option { return func(o *options) { o.retry = first } }

// WithMaxRetry says the longest wait before trying again (60 seconds).
func WithMaxRetry(longest time.Duration) Option { return func(o *options) { o.maxRetry = longest } }

// WithTimeout says how long one try may take (15 seconds).
func WithTimeout(each time.Duration) Option { return func(o *options) { o.timeout = each } }

// WithOnProblem is told of every message that was not delivered and every command that was not done.
func WithOnProblem(told func(error)) Option { return func(o *options) { o.onProblem = told } }

type item struct {
	body        []byte
	contentType string
	key         string
	sent        *Sent
}

// Client sends as one Thing. Make one with Connect.
type Client struct {
	address string
	url     string
	token   string
	o       options
	http    *http.Client

	mu      sync.Mutex
	queue   []*item
	sending *item
	working bool
	closed  bool
	// Closed and made anew whenever something was delivered or given up on: what Flush waits on.
	changed chan struct{}
	ended   chan struct{}

	listenMu  sync.Mutex
	commands  *commands
	listening *Listening
}

// Connect makes a client from the Space address and a Thing token. Both are on the Thing's page,
// under "Show the code". Nothing is asked of the API yet.
func Connect(spaceAddress, thingToken string, opts ...Option) (*Client, error) {
	o := options{queueSize: 1000, retry: time.Second, maxRetry: 60 * time.Second, timeout: 15 * time.Second}
	for _, opt := range opts {
		opt(&o)
	}
	if o.queueSize < 1 {
		o.queueSize = 1
	}
	address, err := spaceURL(spaceAddress)
	if err != nil {
		return nil, err
	}
	if thingToken == "" {
		return nil, errors.New("a token is needed: the Thing's token, from its page")
	}
	target := address + messagesSuffix
	if o.thing != "" {
		target += "?thing=" + url.QueryEscape(o.thing)
	}
	return &Client{
		address: address,
		url:     target,
		token:   thingToken,
		o:       o,
		http:    &http.Client{Timeout: o.timeout, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, MaxIdleConnsPerHost: 2, IdleConnTimeout: 90 * time.Second}},
		changed: make(chan struct{}),
		ended:   make(chan struct{}),
	}, nil
}

func spaceURL(address string) (string, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(address), "/")
	if !spaceAddress.MatchString(trimmed) {
		return "", fmt.Errorf("%q is not a Space address. It looks like https://<api host>%s<space>; copy it from your Space", address, spacePrefix)
	}
	return trimmed, nil
}

// A message key: random, never a counter, because a program starts again.
func newKey() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err) // no randomness: nothing can be sent safely
	}
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func newItem(values any) (*item, error) {
	made := &item{contentType: "application/json", key: newKey(), sent: &Sent{done: make(chan struct{})}}
	switch value := values.(type) {
	case nil:
		return made, problem("There is nothing to send.")
	case string:
		made.body, made.contentType = []byte(value), "text/plain"
	case []byte:
		made.body, made.contentType = value, "text/plain"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, json.Number:
		made.body, made.contentType = []byte(fmt.Sprint(value)), "text/plain"
	default:
		encoded, err := json.Marshal(values)
		if err != nil {
			return made, problem("The values could not be written as JSON: " + err.Error())
		}
		made.body = encoded
	}
	if len(bytes.TrimSpace(made.body)) == 0 {
		return made, problem("There is nothing to send.")
	}
	return made, nil
}

// Send queues a message and returns at once. values is the names and their values
// (map[string]any, or anything that becomes a JSON object); a string such as "temperature=21.5" or a
// bare number is sent as it is. Result on what it returns waits for the API's answer.
func (c *Client) Send(values any) *Sent {
	made, err := newItem(values)
	if err != nil {
		made.sent.settle(nil, err)
		return made.sent
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		made.sent.settle(nil, problem("This client is closed."))
		return made.sent
	}
	c.queue = append(c.queue, made)
	var dropped *item
	if len(c.queue) > c.o.queueSize {
		dropped, c.queue = c.queue[0], c.queue[1:]
	}
	if !c.working {
		c.working = true
		go c.work()
	}
	c.mu.Unlock()
	if dropped != nil {
		c.fail(dropped, problem("Dropped: too many messages were waiting to be sent."))
	}
	return made.sent
}

// SendNow sends a message and waits for the API's answer. While the network is away it keeps waiting.
func (c *Client) SendNow(values any) (*Accepted, error) { return c.Send(values).Result() }

// Pending says how many messages wait to be delivered.
func (c *Client) Pending() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pending()
}

func (c *Client) pending() int {
	if c.sending != nil {
		return len(c.queue) + 1
	}
	return len(c.queue)
}

// Flush waits until everything queued is delivered or given up on.
func (c *Client) Flush() { c.FlushWithin(-1) }

// FlushWithin is Flush that gives up waiting after a time. false: that was not enough.
func (c *Client) FlushWithin(longest time.Duration) bool {
	var end <-chan time.Time
	if longest >= 0 {
		timer := time.NewTimer(longest)
		defer timer.Stop()
		end = timer.C
	}
	for {
		c.mu.Lock()
		idle, changed := c.pending() == 0, c.changed
		c.mu.Unlock()
		if idle {
			return true
		}
		select {
		case <-changed:
		case <-end:
			return false
		}
	}
}

// Close stops the client. Messages still waiting are refused (Flush first to deliver them), and it
// stops listening for commands.
func (c *Client) Close() {
	c.mu.Lock()
	already := c.closed
	c.closed = true
	waiting := c.queue
	c.queue = nil
	if !already {
		close(c.ended)
	}
	c.wake()
	c.mu.Unlock()
	for _, left := range waiting {
		c.fail(left, problem("This client was closed before the message was sent."))
	}
	c.listenMu.Lock()
	listening := c.listening
	c.listenMu.Unlock()
	if listening != nil {
		listening.Stop()
	}
	c.http.CloseIdleConnections()
}

// wake tells whoever waits in Flush to look again. Call with mu held.
func (c *Client) wake() {
	close(c.changed)
	c.changed = make(chan struct{})
}

func (c *Client) fail(failed *item, err error) {
	if failed.sent.settle(nil, err) {
		c.tell(err)
	}
}

func (c *Client) tell(err error) {
	if c.o.onProblem == nil {
		return
	}
	defer func() { _ = recover() }() // a broken callback must not stop the queue or the listening
	c.o.onProblem(err)
}

type outcomeKind int

const (
	outcomeOK outcomeKind = iota
	outcomeRetry
	outcomeLimit
	outcomeFail
)

// outcome says what an answer means: taken, worth another try (after: what the server asked, or 0),
// a limit of the plan, or never.
func outcome(status int, header http.Header, body []byte) (kind outcomeKind, after time.Duration, err error) {
	if status >= 200 && status < 300 {
		return outcomeOK, 0, nil
	}
	said := api.ReadProblem(status, header.Get("Content-Type"), body)
	if status == 429 && said.Meter != "" && said.Meter != slowDown {
		limit := &LimitError{Meter: said.Meter, Problem: said}
		if said.Used != nil {
			limit.Used = *said.Used
		}
		if said.Limit != nil {
			limit.Limit = *said.Limit
		}
		return outcomeLimit, 0, limit
	}
	if status == 408 || status == 429 || status >= 500 {
		if seconds, bad := strconv.ParseFloat(strings.TrimSpace(header.Get("Retry-After")), 64); bad == nil && seconds > 0 {
			after = time.Duration(seconds * float64(time.Second))
		}
		return outcomeRetry, after, nil
	}
	return outcomeFail, 0, said
}

// pause is how long to wait before the next try: what the server asked, else wait, a little
// different each time.
func pause(wait, after, longest time.Duration) time.Duration {
	if after <= 0 {
		after = time.Duration(float64(wait) * (0.75 + mathrand.Float64()*0.5))
	}
	return min(longest, after)
}

// longer: the network is away, so ask again, less often, until it is back.
func longer(wait, first, longest time.Duration) time.Duration {
	return min(longest, max(wait, first)*2)
}

// ask is one request with the caller's token. An error: the network is away.
func (c *Client) ask(method, address string, body []byte, headers map[string]string) (int, http.Header, []byte, error) {
	var sending io.Reader
	if body != nil {
		sending = bytes.NewReader(body)
	}
	request, err := http.NewRequest(method, address, sending)
	if err != nil {
		return 0, nil, nil, err
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("User-Agent", api.Agent)
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	answer, err := c.http.Do(request)
	if err != nil {
		return 0, nil, nil, err
	}
	defer answer.Body.Close()
	read, err := io.ReadAll(io.LimitReader(answer.Body, 8<<20))
	if err != nil {
		return 0, nil, nil, err
	}
	return answer.StatusCode, answer.Header, read, nil
}

// work delivers what waits, in order, one at a time, and ends when nothing waits.
func (c *Client) work() {
	wait := c.o.retry
	for {
		c.mu.Lock()
		if c.closed || len(c.queue) == 0 {
			c.sending, c.working = nil, false
			c.wake()
			c.mu.Unlock()
			return
		}
		next := c.queue[0]
		c.queue = c.queue[1:]
		c.sending = next
		c.mu.Unlock()

		var kind outcomeKind
		var failure error
		var answered []byte
		stopped := false
		for {
			after := time.Duration(0)
			status, header, body, err := c.ask(http.MethodPost, c.url, next.body, map[string]string{"Content-Type": next.contentType, "Idempotency-Key": next.key})
			if err != nil {
				kind = outcomeRetry
			} else {
				kind, after, failure = outcome(status, header, body)
				answered = body
			}
			if kind != outcomeRetry {
				break
			}
			// Sleep, but wake at once when the client is closed.
			timer := time.NewTimer(pause(wait, after, c.o.maxRetry))
			select {
			case <-c.ended:
				stopped = true
			case <-timer.C:
			}
			timer.Stop()
			if stopped {
				break
			}
			wait = min(c.o.maxRetry, wait*2)
		}

		var behind []*item
		switch {
		case stopped:
			c.fail(next, problem("This client was closed before the message was sent."))
		case kind == outcomeOK:
			accepted := &Accepted{}
			_ = json.Unmarshal(answered, accepted)
			next.sent.settle(accepted, nil)
			wait = c.o.retry
		default:
			c.fail(next, failure)
			if kind == outcomeLimit {
				// Over the limit: the ones behind it would be refused too. They are not even tried.
				c.mu.Lock()
				behind, c.queue = c.queue, nil
				c.mu.Unlock()
			}
		}
		for _, waiting := range behind {
			c.fail(waiting, failure)
		}
		c.mu.Lock()
		c.sending = nil
		c.wake()
		c.mu.Unlock()
	}
}
