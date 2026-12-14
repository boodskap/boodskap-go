// SPDX-License-Identifier: Apache-2.0

package boodskap

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---------- The README and the example ----------

// program runs a main package that uses this library the way a person would.
func program(t *testing.T, source string, env []string, args ...string) string {
	t.Helper()
	dir := t.TempDir()
	here, _ := filepath.Abs(".")
	mod := "module example\n\ngo 1.22\n\nrequire github.com/boodskap/boodskap-go v0.0.0\n\nreplace github.com/boodskap/boodskap-go => " + here + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	run := exec.Command("go", append([]string{"run", "."}, args...)...)
	run.Dir = dir
	run.Env = append(os.Environ(), env...)
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return string(out)
}

func TestReadmeExamplePutsAValueOnTheThing(t *testing.T) {
	readme := string(must(os.ReadFile("README.md")))
	example := regexp.MustCompile("```go\n(thing, _ := boodskap\\.Connect[\\s\\S]*?)```").FindStringSubmatch(readme)[1]
	if lines := strings.Split(strings.TrimSpace(example), "\n"); len(lines) != 3 {
		t.Fatalf("the example is %d lines, not three", len(lines))
	}
	example = strings.ReplaceAll(strings.ReplaceAll(example, "YOUR_SPACE_ADDRESS", server.info.Address), "YOUR_THING_TOKEN", server.info.Token)
	example = strings.ReplaceAll(example, `"temperature"`, `"go_readme"`)
	program(t, "package main\n\nimport \"github.com/boodskap/boodskap-go\"\n\nfunc main() {\n"+example+"}\n", nil)
	if got := server.values("go_readme", 1); !reflect.DeepEqual(got, []any{21.5}) {
		t.Fatalf("the Thing shows %v", got)
	}
}

func TestTheExampleRunsUnchanged(t *testing.T) {
	before := len(server.values("temperature", 0))
	source := string(must(os.ReadFile(filepath.Join("examples", "send", "main.go"))))
	out := program(t, source, []string{"BOODSKAP_SPACE=" + server.info.Address, "BOODSKAP_TOKEN=" + server.info.Token}, "--once")
	if !strings.Contains(out, "queued") {
		t.Fatalf("it said %q", out)
	}
	if got := len(server.values("temperature", before+1)); got != before+1 {
		t.Fatalf("%d values, wanted %d", got, before+1)
	}
}

// Every file a person gets: no host name, and only the six nouns for what a Space holds.
func TestNamesNoHostAndUsesTheSixNouns(t *testing.T) {
	host := regexp.MustCompile(`(?i)boodskap\.(ai|io)\b`)
	words := regexp.MustCompile(`(?i)\b(devices?|tenants?|telemetry|dashboards?)\b`)
	files := []string{filepath.Join("..", "tools", "generate-go.mjs")}
	filepath.WalkDir(".", func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && entry.Name() != "LICENSE" {
			files = append(files, path)
		}
		return nil
	})
	if len(files) < 10 {
		t.Fatalf("only %d files were looked at", len(files))
	}
	for _, file := range files {
		text := string(must(os.ReadFile(file)))
		if found := host.FindString(text); found != "" {
			t.Errorf("%s names the host %s", file, found)
		}
		// The words of this test and the routes' own names in the generated client are not ours to choose.
		if strings.HasSuffix(file, "boodskap_test.go") || strings.HasSuffix(file, "client_gen.go") {
			continue
		}
		if found := words.FindString(text); found != "" {
			t.Errorf("%s says %q", file, found)
		}
	}
	if !strings.Contains(string(must(os.ReadFile("LICENSE"))), "Apache License") || !strings.Contains(string(must(os.ReadFile("README.md"))), "Apache-2.0") {
		t.Error("the license is not said")
	}
}

// ---------- Against the API of this repository ----------

func TestSendAnswersWithWhatTheAPIMadeOfIt(t *testing.T) {
	thing := must(Connect(server.info.Address, server.info.Token))
	defer thing.Close()
	accepted, err := thing.Send(map[string]any{"go_humidity": 40, "go_door": "open"}).Result()
	if err != nil || !accepted.Accepted || accepted.Thing != server.info.Thing {
		t.Fatalf("%+v %v", accepted, err)
	}
	if !reflect.DeepEqual(accepted.Signals, []Signal{{"go_door", "text"}, {"go_humidity", "number"}}) && !reflect.DeepEqual(accepted.Signals, []Signal{{"go_humidity", "number"}, {"go_door", "text"}}) {
		t.Fatalf("signals: %+v", accepted.Signals)
	}
	text, err := thing.SendNow("go_pressure=1013")
	if err != nil || !reflect.DeepEqual(text.Signals, []Signal{{"go_pressure", "number"}}) {
		t.Fatalf("%+v %v", text, err)
	}
	bare, err := thing.SendNow(7)
	if err != nil || !bare.Accepted {
		t.Fatalf("%+v %v", bare, err)
	}
	if _, err := thing.SendNow(""); err == nil || !strings.Contains(err.Error(), "nothing to send") {
		t.Fatalf("an empty message: %v", err)
	}
}

func TestNetworkCutValuesArriveAfterwardsInOrder(t *testing.T) {
	thing := must(Connect(server.info.Address, server.info.Token, WithRetry(100*time.Millisecond), WithMaxRetry(400*time.Millisecond), WithTimeout(2*time.Second)))
	defer thing.Close()
	server.control(t, "cut")
	var sent []*Sent
	for n := 1; n <= 5; n++ {
		sent = append(sent, thing.Send(map[string]any{"go_cut": n}))
	}
	time.Sleep(1500 * time.Millisecond)
	pending := thing.Pending()
	server.control(t, "restore")
	if pending != 5 {
		t.Fatalf("%d wait, not 5", pending)
	}
	for _, one := range sent {
		if _, err := one.Result(); err != nil {
			t.Fatal(err)
		}
	}
	if !thing.FlushWithin(5*time.Second) || thing.Pending() != 0 {
		t.Fatal("something still waits")
	}
	if got := server.values("go_cut", 5); !reflect.DeepEqual(got, []any{1.0, 2.0, 3.0, 4.0, 5.0}) {
		t.Fatalf("the Thing shows %v", got)
	}
}

// The acceptance test: 1,000 messages through a dropped connection, none lost, none twice, in order.
func TestAThousandMessagesThroughADroppedConnection(t *testing.T) {
	const count = 1000
	var problems []error
	var mu sync.Mutex
	thing := must(Connect(server.info.Address, server.info.Token, WithRetry(50*time.Millisecond), WithMaxRetry(300*time.Millisecond), WithTimeout(3*time.Second),
		WithOnProblem(func(err error) { mu.Lock(); problems = append(problems, err); mu.Unlock() })))
	defer thing.Close()
	sent := make([]*Sent, 0, count)
	for n := 1; n <= count; n++ {
		sent = append(sent, thing.Send(map[string]any{"go_thousand": n}))
	}
	// The connection drops twice while they go out, the first time with requests on their way.
	for _, left := range []int{800, 350} {
		for thing.Pending() > left {
			time.Sleep(2 * time.Millisecond)
		}
		before := server.control(t, "cut").Dropped
		time.Sleep(700 * time.Millisecond)
		waiting := thing.Pending()
		said := server.control(t, "restore")
		if waiting == 0 || waiting > left || said.Dropped <= before {
			t.Fatalf("%d wait after the cut at %d; tried %d times while it was away", waiting, left, said.Dropped-before)
		}
	}
	if !thing.FlushWithin(120 * time.Second) {
		t.Fatalf("%d still wait", thing.Pending())
	}
	for n, one := range sent {
		if accepted, err := one.Result(); err != nil || !accepted.Accepted {
			t.Fatalf("message %d: %v", n+1, err)
		}
	}
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	got := server.values("go_thousand", count)
	// Anything sent twice would come a moment later.
	time.Sleep(time.Second)
	if again := server.values("go_thousand", count); len(again) != count || len(got) != count {
		t.Fatalf("%d values, then %d: wanted %d", len(got), len(again), count)
	}
	for at, value := range got {
		if value != float64(at+1) {
			t.Fatalf("value %d is %v", at+1, value)
		}
	}
}

func TestOverTheLimitNamesTheMeterAndDoesNotLoop(t *testing.T) {
	quota := server.info.Quota
	key := quota.Address[strings.LastIndex(quota.Address, "/")+1:]
	var problems []error
	var mu sync.Mutex
	thing := must(Connect(quota.Address, quota.Token, WithRetry(50*time.Millisecond), WithOnProblem(func(err error) { mu.Lock(); problems = append(problems, err); mu.Unlock() })))
	defer thing.Close()
	// Whatever another test already used of this Space's limit, the rest is accepted and then it stops.
	before := server.control(t, "stats").Requests[key]
	var sent []*Sent
	for n := 0; n < int(quota.Limit)+3; n++ {
		sent = append(sent, thing.Send(map[string]any{"n": n}))
	}
	if !thing.FlushWithin(20 * time.Second) {
		t.Fatal("it kept trying")
	}
	accepted, refused := 0, 0
	for _, one := range sent {
		_, err := one.Result()
		if err == nil {
			accepted++
			continue
		}
		refused++
		var limit *LimitError
		var said *ProblemError
		if !errors.As(err, &limit) || limit.Meter != quota.Meter || limit.Limit != quota.Limit || !errors.As(err, &said) || said.Status != 429 {
			t.Fatalf("refused with %#v", err)
		}
		if limit.Meter != "messagesPerMonth" || limit.Error() == "" {
			t.Fatalf("the meter is %q", limit.Meter)
		}
	}
	if accepted != max(0, int(quota.Limit)-before) || refused != len(sent)-accepted || len(problems) != refused {
		t.Fatalf("%d accepted, %d refused, %d problems", accepted, refused, len(problems))
	}
	// Every accepted one, and one refusal: the messages behind the refused one were not even tried.
	asked := server.control(t, "stats").Requests[key]
	if asked != before+accepted+1 {
		t.Fatalf("the API was asked %d times, wanted %d", asked-before, accepted+1)
	}
	time.Sleep(time.Second)
	if now := server.control(t, "stats").Requests[key]; now != asked {
		t.Fatalf("it asked %d more times by itself", now-asked)
	}
	var limit *LimitError
	if _, err := thing.SendNow(map[string]any{"n": 99}); !errors.As(err, &limit) {
		t.Fatalf("one more: %v", err)
	}
}

func TestAWrongTokenIsRefusedOnce(t *testing.T) {
	key := server.info.Address[strings.LastIndex(server.info.Address, "/")+1:]
	thing := must(Connect(server.info.Address, "bst_wrong", WithRetry(50*time.Millisecond)))
	defer thing.Close()
	before := server.control(t, "stats").Requests[key]
	_, err := thing.SendNow(map[string]any{"a": 1})
	var said *ProblemError
	var limit *LimitError
	if !errors.As(err, &said) || said.Status != 401 || errors.As(err, &limit) {
		t.Fatalf("refused with %#v", err)
	}
	time.Sleep(500 * time.Millisecond)
	if asked := server.control(t, "stats").Requests[key] - before; asked != 1 {
		t.Fatalf("asked %d times", asked)
	}
}

// ---------- With a server of our own making ----------

type seen struct {
	key, auth, body, path, agent string
	at                           time.Time
}

type answer struct {
	status  int
	headers map[string]string
	text    string
}

// scripted is a tiny HTTP server that answers from a script and remembers what it was asked.
type scripted struct {
	*httptest.Server
	mu      sync.Mutex
	answers []answer
	seen    []seen
	address string
}

func newScripted(answers ...answer) *scripted {
	s := &scripted{answers: answers}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := make([]byte, r.ContentLength)
		r.Body.Read(body)
		s.mu.Lock()
		s.seen = append(s.seen, seen{r.Header.Get("Idempotency-Key"), r.Header.Get("Authorization"), string(body), r.URL.RequestURI(), r.Header.Get("User-Agent"), time.Now()})
		next := answer{202, nil, `{"accepted": true}`}
		if len(s.answers) > 0 {
			next, s.answers = s.answers[0], s.answers[1:]
		}
		s.mu.Unlock()
		for name, value := range next.headers {
			w.Header().Set(name, value)
		}
		w.WriteHeader(next.status)
		w.Write([]byte(next.text))
	}))
	s.address = s.URL + "/v1/spaces/abcdefghij"
	return s
}

func (s *scripted) asked() []seen {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]seen(nil), s.seen...)
}

var asProblem = map[string]string{"Content-Type": "application/problem+json"}

func TestTriesAgainWithTheSameKeyWaitingLongerEachTime(t *testing.T) {
	fake := newScripted(answer{503, asProblem, "{}"}, answer{500, asProblem, "{}"}, answer{502, nil, "bad gateway"})
	defer fake.Close()
	thing := must(Connect(fake.address, "bst_x", WithRetry(50*time.Millisecond)))
	defer thing.Close()
	if accepted, err := thing.SendNow(map[string]any{"a": 1}); err != nil || !accepted.Accepted {
		t.Fatal(err)
	}
	asked := fake.asked()
	if len(asked) != 4 {
		t.Fatalf("asked %d times", len(asked))
	}
	for _, one := range asked {
		if one.key != asked[0].key || one.key == "" {
			t.Fatalf("the key changed: %q, %q", asked[0].key, one.key)
		}
	}
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(asked[0].key) {
		t.Fatalf("the key %q is not random", asked[0].key)
	}
	if asked[0].auth != "Bearer bst_x" || asked[0].body != `{"a":1}` || asked[0].path != "/v1/spaces/abcdefghij/messages" || !strings.HasPrefix(asked[0].agent, "boodskap-go/") {
		t.Fatalf("asked %+v", asked[0])
	}
	first, third := asked[1].at.Sub(asked[0].at), asked[3].at.Sub(asked[2].at)
	if first < 30*time.Millisecond || third <= first {
		t.Fatalf("waited %v, then %v", first, third)
	}
	// The next message has a key of its own.
	thing.SendNow(map[string]any{"a": 2})
	if again := fake.asked(); again[4].key == asked[0].key {
		t.Fatal("two messages share a key")
	}
}

func TestSlowDownWaitsAsLongAsAskedAndIsNotALimit(t *testing.T) {
	slow := `{"type":"about:blank","title":"Too many requests","status":429,"meter":"apiRequestsPerMinute","limit":60}`
	fake := newScripted(answer{429, map[string]string{"Content-Type": "application/problem+json", "Retry-After": "1"}, slow})
	defer fake.Close()
	var problems []error
	thing := must(Connect(fake.address, "bst_x", WithRetry(10*time.Millisecond), WithOnProblem(func(err error) { problems = append(problems, err) })))
	defer thing.Close()
	started := time.Now()
	if _, err := thing.SendNow(map[string]any{"a": 1}); err != nil {
		t.Fatal(err)
	}
	if asked := fake.asked(); len(asked) != 2 || time.Since(started) < 950*time.Millisecond || len(problems) != 0 {
		t.Fatalf("asked %d times in %v, problems %v", len(asked), time.Since(started), problems)
	}
}

func TestAMessageTheAPIWillNeverTakeIsNotTriedAgain(t *testing.T) {
	fake := newScripted(answer{400, asProblem, `{"type":"about:blank","title":"Empty message","status":400,"detail":"Send a value."}`})
	defer fake.Close()
	thing := must(Connect(fake.address, "bst_x", WithRetry(10*time.Millisecond), WithThing("a b")))
	defer thing.Close()
	bad, good := thing.Send(map[string]any{"a": 1}), thing.Send(map[string]any{"a": 2})
	_, err := bad.Result()
	var said *ProblemError
	if !errors.As(err, &said) || err.Error() != "Send a value." || said.Status != 400 || said.Title != "Empty message" {
		t.Fatalf("refused with %#v", err)
	}
	if _, err := good.Result(); err != nil {
		t.Fatal(err)
	}
	if asked := fake.asked(); len(asked) != 2 || asked[0].path != "/v1/spaces/abcdefghij/messages?thing=a+b" {
		t.Fatalf("asked %+v", asked)
	}
}

func TestSaysSoAtOnceWhenTheAddressOrTokenIsWrong(t *testing.T) {
	for _, address := range []string{"https://api.example", "abcdefghij", "", "ftp://api.example/v1/spaces/abcdefghij", "https://api.example/v1/spaces/abcdefghij/things"} {
		if _, err := Connect(address, "bst_x"); err == nil || !strings.Contains(err.Error(), "not a Space address") {
			t.Fatalf("%q: %v", address, err)
		}
	}
	if _, err := Connect("https://api.example/v1/spaces/abcdefghij", ""); err == nil || !strings.Contains(err.Error(), "token") {
		t.Fatalf("no token: %v", err)
	}
	must(Connect("https://api.example/v1/spaces/abcdefghij/", "bst_x")).Close()
}

func TestTheQueueKeepsTheNewestAndCloseRefusesTheRest(t *testing.T) {
	thing := must(Connect("http://127.0.0.1:9/v1/spaces/abcdefghij", "bst_x", WithRetry(50*time.Millisecond), WithMaxRetry(100*time.Millisecond), WithQueueSize(2), WithTimeout(time.Second)))
	var sent []*Sent
	for n := 0; n < 5; n++ {
		sent = append(sent, thing.Send(map[string]any{"n": n}))
	}
	time.Sleep(300 * time.Millisecond)
	settled := func(one *Sent) bool {
		select {
		case <-one.Done():
			return true
		default:
			return false
		}
	}
	dropped := 0
	for _, one := range sent {
		if settled(one) {
			dropped++
			if _, err := one.Result(); !strings.Contains(err.Error(), "Dropped") {
				t.Fatalf("dropped with %v", err)
			}
		}
	}
	// Two wait at most (one more may already be on its way): the oldest were dropped, the newest two stay.
	if (dropped != 2 && dropped != 3) || settled(sent[3]) || settled(sent[4]) || thing.FlushWithin(50*time.Millisecond) {
		t.Fatalf("%d were dropped", dropped)
	}
	thing.Close()
	thing.Close()
	time.Sleep(300 * time.Millisecond)
	for n, one := range sent {
		var said *ProblemError
		if !settled(one) {
			t.Fatalf("message %d still waits after Close", n)
		}
		if _, err := one.Result(); !errors.As(err, &said) {
			t.Fatalf("message %d: %v", n, err)
		}
	}
	if _, err := thing.SendNow(map[string]any{"n": 9}); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("after Close: %v", err)
	}
}

func TestWhatAnAnswerMeans(t *testing.T) {
	problem := http.Header{"Content-Type": {"application/problem+json; charset=utf-8"}}
	kind, _, err := outcome(429, problem, []byte(`{"title":"Limit","status":429,"meter":"thingsLimit","used":10,"limit":10,"detail":"All 10 Things are used."}`))
	var limit *LimitError
	if kind != outcomeLimit || !errors.As(err, &limit) || limit.Meter != "thingsLimit" || limit.Used != 10 || limit.Limit != 10 || err.Error() != "All 10 Things are used." {
		t.Fatalf("%v %#v", kind, err)
	}
	// A 429 that names no meter, a 408 and a 503 are worth another try; what the server asks is honoured.
	for status, header := range map[int]http.Header{429: {"Retry-After": {"2"}}, 408: {}, 503: problem} {
		kind, after, err := outcome(status, header, []byte(`{}`))
		if kind != outcomeRetry || err != nil || (status == 429) != (after == 2*time.Second) {
			t.Fatalf("%d: %v %v %v", status, kind, after, err)
		}
	}
	if kind, _, err := outcome(404, http.Header{}, []byte("<html>")); kind != outcomeFail || err.Error() != "The API answered 404." {
		t.Fatalf("%v %v", kind, err)
	}
	// The wait grows, is a little different each time, and never passes the longest.
	for try := 0; try < 100; try++ {
		if wait := pause(time.Second, 0, time.Minute); wait < 750*time.Millisecond || wait > 1250*time.Millisecond {
			t.Fatalf("waited %v", wait)
		}
	}
	if pause(time.Hour, 0, time.Minute) != time.Minute || pause(time.Second, 3*time.Second, time.Minute) != 3*time.Second {
		t.Fatal("the longest wait or the asked wait is not kept")
	}
	if longer(100*time.Millisecond, time.Second, time.Minute) != 2*time.Second || longer(50*time.Second, time.Second, time.Minute) != time.Minute {
		t.Fatal("asking less often is wrong")
	}
	keys := map[string]bool{}
	for n := 0; n < 1000; n++ {
		keys[newKey()] = true
	}
	if len(keys) != 1000 {
		t.Fatal("a key came twice")
	}
}
