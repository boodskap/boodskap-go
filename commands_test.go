// SPDX-License-Identifier: Apache-2.0

package boodskap

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// got keeps what a handler was asked, for any goroutine to read.
type got struct {
	mu   sync.Mutex
	all  []Command
	when []time.Time
}

func (g *got) take(command Command) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.all = append(g.all, command)
	g.when = append(g.when, time.Now())
	return nil
}

func (g *got) list() []Command {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]Command(nil), g.all...)
}

func (g *got) has(test func(Command) bool) bool {
	for _, command := range g.list() {
		if test(command) {
			return true
		}
	}
	return false
}

func (g *got) named(prefix string) []Command {
	var mine []Command
	for _, command := range g.list() {
		if strings.HasPrefix(command.Name, prefix) {
			mine = append(mine, command)
		}
	}
	return mine
}

// ---------- Commands, against the API of this repository ----------

func TestOnCommandDoesWhatTheSpaceAsksOnceEachAndInOrder(t *testing.T) {
	// Asked while the Thing was away: it gets it when it starts listening.
	early := server.order(t, map[string]any{"name": "go_pump", "value": true})
	seen := &got{}
	thing := must(Connect(server.info.Address, server.info.Token))
	listening := must(thing.OnCommand(seen.take, Every(100*time.Millisecond)))
	until(func() bool { return seen.has(func(c Command) bool { return c.ID == early }) })
	later := server.order(t, map[string]any{"name": "go_speed", "value": 40})
	text := server.order(t, map[string]any{"name": "go_say", "value": `he said "hi"`})
	plain := server.order(t, map[string]any{"name": "go_beep"})
	until(func() bool { return server.stateOf(plain) == "done" })
	time.Sleep(400 * time.Millisecond)
	// Whatever waited for this Thing before the test came too; only these four matter here.
	want := []Command{{early, "go_pump", true}, {later, "go_speed", 40.0}, {text, "go_say", `he said "hi"`}, {plain, "go_beep", nil}}
	if mine := seen.named("go_"); !reflect.DeepEqual(mine, want) {
		t.Fatalf("did %v", mine)
	}
	for _, id := range []string{early, later, text, plain} {
		if state := server.stateOf(id); state != "done" {
			t.Fatalf("%s is %s", id, state)
		}
	}
	if said := want[3].String(); said != `Command(id="`+plain+`", name="go_beep", value=<nil>)` {
		t.Fatal(said)
	}
	// Stopped: the next one waits.
	listening.Stop()
	count := len(seen.list())
	waiting := server.order(t, map[string]any{"name": "go_pump", "value": false})
	time.Sleep(400 * time.Millisecond)
	if len(seen.list()) != count || server.stateOf(waiting) != "waiting" {
		t.Fatalf("a stopped listener took a command (%s)", server.stateOf(waiting))
	}
	// Listening again takes it; Close stops listening too.
	must(thing.OnCommand(seen.take, Every(100*time.Millisecond)))
	until(func() bool { return len(seen.list()) == count+1 })
	if last := seen.list()[count]; last.ID != waiting || last.Value != false {
		t.Fatalf("did %v", last)
	}
	until(func() bool { return server.stateOf(waiting) == "done" })
	thing.Close()
	left := server.order(t, map[string]any{"name": "go_left"})
	time.Sleep(400 * time.Millisecond)
	if len(seen.list()) != count+1 || server.stateOf(left) != "waiting" {
		t.Fatalf("a closed client took a command (%s)", server.stateOf(left))
	}
	if _, err := thing.OnCommand(seen.take); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("after Close: %v", err)
	}
	// So that the next test does not start with it.
	mop := must(Connect(server.info.Address, server.info.Token))
	must(mop.OnCommand(func(Command) error { return nil }, Every(100*time.Millisecond)))
	until(func() bool { return server.stateOf(left) == "done" })
	mop.Close()
}

func TestOnCommandDoesNotSayDoneWhenTheWorkFailedAndCarriesOn(t *testing.T) {
	var mu sync.Mutex
	var problems, done []string
	thing := must(Connect(server.info.Address, server.info.Token, WithOnProblem(func(err error) { mu.Lock(); problems = append(problems, err.Error()); mu.Unlock() })))
	bad := server.order(t, map[string]any{"name": "go_jam"})
	worse := server.order(t, map[string]any{"name": "go_break"})
	good := server.order(t, map[string]any{"name": "go_ok"})
	must(thing.OnCommand(func(command Command) error {
		if command.Name == "go_jam" {
			return errors.New("stuck")
		}
		if command.Name == "go_break" {
			panic("snapped")
		}
		mu.Lock()
		done = append(done, command.Name)
		mu.Unlock()
		return nil
	}, Every(100*time.Millisecond)))
	until(func() bool { return server.stateOf(good) == "done" })
	time.Sleep(400 * time.Millisecond)
	thing.Close()
	if server.stateOf(bad) != "sent" || server.stateOf(worse) != "sent" || server.stateOf(good) != "done" {
		t.Fatalf("%s %s %s", server.stateOf(bad), server.stateOf(worse), server.stateOf(good))
	}
	if !reflect.DeepEqual(problems, []string{`The command "go_jam" was not done: stuck`, `The command "go_break" was not done: snapped`}) || !reflect.DeepEqual(done, []string{"go_ok"}) {
		t.Fatalf("problems %v, done %v", problems, done)
	}
}

func TestOnCommandStopsAskingWhenTheTokenIsWrongAndNeedsTheThingsOwn(t *testing.T) {
	var mu sync.Mutex
	var statuses []int
	wrong := must(Connect(server.info.Address, "bst_not-a-real-token", WithOnProblem(func(err error) {
		var said *ProblemError
		errors.As(err, &said)
		mu.Lock()
		statuses = append(statuses, said.Status)
		mu.Unlock()
	})))
	must(wrong.OnCommand(func(Command) error { return nil }, Every(100*time.Millisecond)))
	time.Sleep(800 * time.Millisecond)
	wrong.Close()
	if !reflect.DeepEqual(statuses, []int{401}) {
		t.Fatalf("told %v", statuses)
	}
	asThing := must(Connect(server.info.Address, server.info.Reader, WithThing("x")))
	defer asThing.Close()
	if _, err := asThing.OnCommand(func(Command) error { return nil }); err == nil || !strings.Contains(err.Error(), "Thing's own token") {
		t.Fatalf("with a key: %v", err)
	}
}

func TestOnCommandHoldsAConnectionAndGetsACommandOnceAfterACut(t *testing.T) {
	seen := &got{}
	thing := must(Connect(server.info.Address, server.info.Token, WithRetry(100*time.Millisecond)))
	defer thing.Close()
	// Asking every five seconds could not do this: the connection is held.
	listening := must(thing.OnCommand(seen.take, Every(5*time.Second)))
	time.Sleep(800 * time.Millisecond)
	start := len(seen.list())
	for _, name := range []string{"go_held_1", "go_held_2"} {
		began := time.Now()
		made := server.order(t, map[string]any{"name": name})
		until(func() bool { return seen.has(func(c Command) bool { return c.ID == made }) })
		seen.mu.Lock()
		took := seen.when[len(seen.when)-1].Sub(began)
		seen.mu.Unlock()
		if took > 300*time.Millisecond {
			t.Fatalf("%s took %v: it was asked for, not handed over", name, took)
		}
		if !until(func() bool { return server.stateOf(made) == "done" }) {
			t.Fatalf("%s is %s", name, server.stateOf(made))
		}
	}
	// The network goes, the held connection with it. A command sent meanwhile arrives after it is back, once.
	server.control(t, "cut")
	time.Sleep(300 * time.Millisecond)
	server.control(t, "restore")
	during := server.order(t, map[string]any{"name": "go_during"})
	if !until(func() bool { return server.stateOf(during) == "done" }) {
		t.Fatalf("go_during is %s", server.stateOf(during))
	}
	time.Sleep(500 * time.Millisecond)
	var names []string
	for _, command := range seen.list()[start:] {
		names = append(names, command.Name)
	}
	if !reflect.DeepEqual(names, []string{"go_held_1", "go_held_2", "go_during"}) {
		t.Fatalf("did %v", names)
	}
	// It comes back by itself and holds again.
	if !until(func() bool { return listening.held.isReady() }) {
		t.Fatal("the connection did not come back")
	}
	// Stopped (it says goodbye first): the next one waits, and is not handed to a connection that is going.
	listening.Stop()
	late := server.order(t, map[string]any{"name": "go_late"})
	time.Sleep(400 * time.Millisecond)
	if server.stateOf(late) != "waiting" || len(seen.list()) != start+3 {
		t.Fatalf("go_late is %s", server.stateOf(late))
	}
	must(thing.OnCommand(seen.take, Every(100*time.Millisecond), WithoutHold()))
	if !until(func() bool { return server.stateOf(late) == "done" }) {
		t.Fatalf("go_late is %s", server.stateOf(late))
	}
}

func TestStopOrCloseFromInsideTheHandlerDoesNotWaitForItself(t *testing.T) {
	thing := must(Connect(server.info.Address, server.info.Token))
	made := server.order(t, map[string]any{"name": "go_off"})
	ended := make(chan time.Duration, 1)
	must(thing.OnCommand(func(command Command) error {
		if command.ID == made {
			began := time.Now()
			thing.Close()
			ended <- time.Since(began)
		}
		return nil
	}, Every(100*time.Millisecond)))
	select {
	case took := <-ended:
		if took > 2*time.Second {
			t.Fatalf("Close took %v", took)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the command never came")
	}
	// It was done, so the Space is told, also though the client closed meanwhile.
	if !until(func() bool { return server.stateOf(made) == "done" }) {
		t.Fatalf("go_off is %s", server.stateOf(made))
	}
}

// ---------- With a server of our own making ----------

type page struct {
	status int
	rows   []map[string]any
}

// commanded is a tiny HTTP server that hands out commands from a script and remembers what it was
// asked and told.
type commanded struct {
	*httptest.Server
	mu      sync.Mutex
	pages   []page
	acks    map[string][]int
	asked   []seen
	acked   []string
	delay   time.Duration
	address string
}

func newCommanded() *commanded {
	c := &commanded{acks: map[string][]int{}}
	c.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		c.mu.Lock()
		if r.Method == http.MethodGet {
			c.asked = append(c.asked, seen{auth: r.Header.Get("Authorization"), path: r.URL.Path, body: r.URL.RawQuery, at: time.Now()})
			next := page{200, nil}
			if len(c.pages) > 0 {
				next, c.pages = c.pages[0], c.pages[1:]
			}
			delay := c.delay
			c.mu.Unlock()
			time.Sleep(delay)
			if next.rows == nil {
				next.rows = []map[string]any{}
			}
			w.WriteHeader(next.status)
			json.NewEncoder(w).Encode(map[string]any{"data": next.rows, "nextCursor": nil})
			return
		}
		parts := strings.Split(r.URL.Path, "/")
		command := parts[len(parts)-2]
		c.acked = append(c.acked, command)
		status := 200
		if script := c.acks[command]; len(script) > 0 {
			status, c.acks[command] = script[0], script[1:]
		}
		c.mu.Unlock()
		w.WriteHeader(status)
		w.Write([]byte("{}"))
	}))
	c.address = c.URL + "/v1/spaces/abcdefghij"
	return c
}

func (c *commanded) questions() []seen {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]seen(nil), c.asked...)
}

func (c *commanded) answers() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.acked...)
}

func TestOnCommandAsksLessOftenWhileTheNetworkIsAwayAndAnswersAgain(t *testing.T) {
	fake := newCommanded()
	defer fake.Close()
	var problems []error
	thing := must(Connect(fake.address, "bst_x", WithRetry(100*time.Millisecond), WithMaxRetry(400*time.Millisecond), WithTimeout(2*time.Second), WithOnProblem(func(err error) { problems = append(problems, err) })))
	seen := &got{}
	// The first answer to "done" is lost: it is said again. Gone (404) and too late (409) are not said again.
	fake.acks = map[string][]int{"c1": {503, 200}, "c2": {404}, "c3": {409}}
	fake.pages = []page{
		{200, []map[string]any{{"id": "c1", "name": "a", "value": 1}, {"id": "c2", "name": "b", "value": nil}}},
		{503, nil},
		{503, nil},
		{200, []map[string]any{{"id": "c2", "name": "b", "value": nil}, {"id": "c3", "name": "c", "value": "x"}}},
	}
	must(thing.OnCommand(seen.take, Every(100*time.Millisecond), WithoutHold()))
	until(func() bool { return len(fake.questions()) >= 6 })
	thing.Close()
	// Handed out twice by the API, done once here.
	if all := seen.list(); !reflect.DeepEqual(all, []Command{{"c1", "a", 1.0}, {"c2", "b", nil}, {"c3", "c", "x"}}) {
		t.Fatalf("did %v", all)
	}
	if told := fake.answers(); !reflect.DeepEqual(told, []string{"c1", "c2", "c1", "c3"}) || len(problems) != 0 {
		t.Fatalf("told %v, problems %v", told, problems)
	}
	asked := fake.questions()
	if asked[0].body != "" || asked[1].body != "after=c2" || asked[0].auth != "Bearer bst_x" || asked[0].path != "/v1/spaces/abcdefghij/commands" {
		t.Fatalf("asked %+v", asked[:2])
	}
	gap := func(at int) time.Duration { return asked[at+1].at.Sub(asked[at].at) }
	// After the two refusals it waits longer (0.2, then 0.4 seconds), and goes back to 0.1 when it works again.
	if gap(1) < 180*time.Millisecond || gap(2) < 360*time.Millisecond || gap(4) > 300*time.Millisecond {
		t.Fatalf("waited %v, %v, then %v", gap(1), gap(2), gap(4))
	}
}

func TestStopDuringAQuestionRunsWhatItTook(t *testing.T) {
	fake := newCommanded()
	defer fake.Close()
	fake.delay = 400 * time.Millisecond
	fake.pages = []page{{200, []map[string]any{{"id": "c1", "name": "a", "value": 1}}}}
	seen := &got{}
	thing := must(Connect(fake.address, "bst_x", WithTimeout(2*time.Second)))
	defer thing.Close()
	listening := must(thing.OnCommand(seen.take, Every(100*time.Millisecond), WithoutHold()))
	until(func() bool { return len(fake.questions()) == 1 })
	// The Space has handed the command over; its answer is still on its way.
	if len(seen.list()) != 0 {
		t.Fatal("it came too early")
	}
	listening.Stop()
	// Stop came back: the command was run, the Space was told, and nothing is asked any more.
	if all := seen.list(); len(all) != 1 || all[0].ID != "c1" || !reflect.DeepEqual(fake.answers(), []string{"c1"}) {
		t.Fatalf("did %v, told %v", all, fake.answers())
	}
	time.Sleep(300 * time.Millisecond)
	if asked := len(fake.questions()); asked != 1 {
		t.Fatalf("asked %d times", asked)
	}
}
