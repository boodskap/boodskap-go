// SPDX-License-Identifier: Apache-2.0

package boodskap

// The held connection: a WebSocket to the Space, read by one goroutine. While it is ready a command
// arrives the moment it is sent. While it is away the client asks instead, so nothing depends on it.

import (
	"context"
	"encoding/json"
	"errors"
	mathrand "math/rand/v2"
	"sync"
	"time"

	"github.com/boodskap/boodskap-go/api"
)

// The server closes with 4000 + the HTTP status: these will never work, so do not come back.
func neverAgain(code int) bool { return code == 4401 || code == 4403 || code == 4404 }

// held keeps the connection, comes back by itself, and hands each command to onCommand. onChange is
// called when it becomes ready or goes away, so the client can ask at once.
type held struct {
	url       string
	headers   map[string]string
	timeout   time.Duration
	first     time.Duration
	longest   time.Duration
	onCommand func(commandRow)
	onChange  func()

	ctx      context.Context
	cancel   context.CancelFunc
	stopOnce sync.Once
	finished chan struct{}

	mu     sync.Mutex
	socket *wsConn
	ready  bool
	// Closed when the connection that is open now has gone.
	gone chan struct{}
}

func newHeld(address, token string, timeout, first, longest time.Duration, onCommand func(commandRow), onChange func()) *held {
	ctx, cancel := context.WithCancel(context.Background())
	h := &held{
		url:       address,
		headers:   map[string]string{"Authorization": "Bearer " + token, "User-Agent": api.Agent},
		timeout:   timeout,
		first:     first,
		longest:   longest,
		onCommand: onCommand,
		onChange:  onChange,
		ctx:       ctx,
		cancel:    cancel,
		finished:  make(chan struct{}),
	}
	go h.run()
	return h
}

func (h *held) isReady() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.ready
}

func (h *held) run() {
	defer close(h.finished)
	wait := h.first
	for h.ctx.Err() == nil {
		never := false
		socket, err := wsDial(h.ctx, h.url, h.headers, h.timeout)
		if err == nil {
			gone := make(chan struct{})
			h.mu.Lock()
			h.socket, h.gone = socket, gone
			h.mu.Unlock()
			for {
				text, failed := socket.read()
				if failed != nil {
					var closed *wsClosed
					never = errors.As(failed, &closed) && neverAgain(closed.Code)
					break
				}
				var said commandRow
				if json.Unmarshal([]byte(text), &said) != nil {
					continue
				}
				if said.Type == "ready" {
					h.mu.Lock()
					h.ready = true
					h.mu.Unlock()
					wait = h.first
					h.onChange()
				} else if said.Type == "command" && said.ID != "" {
					h.onCommand(said)
				} else if said.Type == "bye" {
					break
				}
			}
			h.mu.Lock()
			wasReady := h.ready
			h.ready, h.socket = false, nil
			h.mu.Unlock()
			socket.close()
			close(gone)
			if h.ctx.Err() != nil || never {
				return
			}
			if wasReady {
				h.onChange()
			}
		}
		timer := time.NewTimer(min(h.longest, time.Duration(float64(wait)*(0.75+mathrand.Float64()*0.5))))
		select {
		case <-h.ctx.Done():
		case <-timer.C:
		}
		timer.Stop()
		wait = min(h.longest, wait*2)
	}
}

// stop says goodbye and waits for the answer: the Space hands this connection nothing after that,
// and every command it did hand over has reached onCommand when this returns.
func (h *held) stop() {
	h.stopOnce.Do(func() {
		h.mu.Lock()
		socket, ready, gone := h.socket, h.ready, h.gone
		h.mu.Unlock()
		if socket != nil && ready {
			if socket.send(`{"type":"bye"}`) == nil {
				timer := time.NewTimer(2 * time.Second)
				select {
				case <-gone:
				case <-timer.C:
				}
				timer.Stop()
			}
		}
		h.cancel()
		h.mu.Lock()
		socket = h.socket
		h.mu.Unlock()
		if socket != nil {
			socket.close()
		}
	})
	select {
	case <-h.finished:
	case <-time.After(h.timeout + time.Second):
	}
}
