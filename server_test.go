// SPDX-License-Identifier: Apache-2.0

package boodskap

// Starts the API of this repository in one process on a real port (apps/simulator/dist/sdk-server.js)
// for every test here. Build it first: pnpm --filter @boodskap/simulator... build

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type testServer struct {
	process *exec.Cmd
	stdin   io.WriteCloser
	info    struct {
		API     string `json:"api"`
		Address string `json:"address"`
		Thing   string `json:"thing"`
		Token   string `json:"token"`
		Reader  string `json:"reader"`
		Quota   struct {
			Address string  `json:"address"`
			Thing   string  `json:"thing"`
			Token   string  `json:"token"`
			Limit   float64 `json:"limit"`
			Meter   string  `json:"meter"`
		} `json:"quota"`
	}
}

var server *testServer

func TestMain(m *testing.M) {
	started, err := startServer()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	server = started
	code := m.Run()
	server.close()
	os.Exit(code)
}

func repoRoot() string {
	root, _ := filepath.Abs(filepath.Join("..", ".."))
	return root
}

func startServer() (*testServer, error) {
	program := filepath.Join(repoRoot(), "apps", "simulator", "dist", "sdk-server.js")
	if _, err := os.Stat(program); err != nil {
		return nil, fmt.Errorf("build the test server first: pnpm --filter @boodskap/simulator... build")
	}
	s := &testServer{process: exec.Command("node", program)}
	s.process.Dir = repoRoot()
	s.process.Stderr = os.Stderr
	stdin, err := s.process.StdinPipe()
	if err != nil {
		return nil, err
	}
	s.stdin = stdin
	stdout, err := s.process.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := s.process.Start(); err != nil {
		return nil, err
	}
	line, _ := bufio.NewReaderSize(stdout, 1<<16).ReadString('\n')
	if !strings.HasPrefix(line, "READY ") {
		s.close()
		return nil, fmt.Errorf("the test server did not start (are the data services up? \"pnpm data:up\"): %s", line)
	}
	go io.Copy(io.Discard, stdout)
	return s, json.Unmarshal([]byte(strings.TrimPrefix(line, "READY ")), &s.info)
}

func (s *testServer) close() {
	s.stdin.Close()
	ended := make(chan struct{})
	go func() { s.process.Wait(); close(ended) }()
	select {
	case <-ended:
	case <-time.After(20 * time.Second):
		s.process.Process.Kill()
	}
}

type stats struct {
	Cut      bool           `json:"cut"`
	Dropped  int            `json:"dropped"`
	Requests map[string]int `json:"requests"`
}

// control is what a real network would do: "cut", "restore", and "stats" to count requests.
func (s *testServer) control(t *testing.T, what string) stats {
	t.Helper()
	answer, err := http.Get(s.info.API + "/__test/" + what)
	if err != nil {
		t.Fatal(err)
	}
	defer answer.Body.Close()
	var said stats
	if err := json.NewDecoder(answer.Body).Decode(&said); err != nil {
		t.Fatal(err)
	}
	return said
}

// asPerson asks as the person who owns the Space, and reads the answer's JSON into `into`.
func (s *testServer) asPerson(method, address string, body any, into any) (int, error) {
	var sending io.Reader
	if body != nil {
		encoded, _ := json.Marshal(body)
		sending = bytes.NewReader(encoded)
	}
	request, _ := http.NewRequest(method, address, sending)
	request.Header.Set("Authorization", "Bearer "+s.info.Reader)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	answer, err := http.DefaultClient.Do(request)
	if err != nil {
		return 0, err
	}
	defer answer.Body.Close()
	read, _ := io.ReadAll(answer.Body)
	if into != nil && answer.StatusCode < 300 {
		return answer.StatusCode, json.Unmarshal(read, into)
	}
	return answer.StatusCode, nil
}

// values is what the Thing's page would show: the values of one Signal, oldest first. It waits until
// `count` are there.
func (s *testServer) values(signal string, count int) []any {
	address := fmt.Sprintf("%s/things/%s/signals/%s/values?limit=5000", s.info.Address, s.info.Thing, signal)
	var found []any
	for try := 0; try < 300; try++ {
		var page struct {
			Data []struct {
				Value any `json:"value"`
			} `json:"data"`
		}
		found = nil
		if _, err := s.asPerson("GET", address, nil, &page); err == nil {
			for _, row := range page.Data {
				found = append(found, row.Value)
			}
		}
		if len(found) >= count {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	return found
}

// order asks the Thing to do something, as a Board's button would. It returns the command's id.
func (s *testServer) order(t *testing.T, body map[string]any) string {
	t.Helper()
	var made struct {
		ID string `json:"id"`
	}
	status, err := s.asPerson("POST", fmt.Sprintf("%s/things/%s/commands", s.info.Address, s.info.Thing), body, &made)
	if err != nil || made.ID == "" {
		t.Fatalf("the command was not taken: %d %v", status, err)
	}
	return made.ID
}

func (s *testServer) stateOf(command string) string {
	var said struct {
		State string `json:"state"`
	}
	s.asPerson("GET", fmt.Sprintf("%s/things/%s/commands/%s", s.info.Address, s.info.Thing, command), nil, &said)
	return said.State
}

// until waits up to ten seconds for done to be true.
func until(done func() bool) bool {
	end := time.Now().Add(10 * time.Second)
	for time.Now().Before(end) {
		if done() {
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return done()
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
