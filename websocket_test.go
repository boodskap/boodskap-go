// SPDX-License-Identifier: Apache-2.0

package boodskap

import (
	"bufio"
	"context"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// peer is the server's end of one WebSocket in these tests: it writes frames as a server does
// (not masked) and reads what the client wrote, saying whether each frame was masked.
type peer struct {
	conn   net.Conn
	reader *bufio.Reader
	asked  *http.Request
}

func (p *peer) write(first byte, payload []byte) {
	head := []byte{first}
	switch size := len(payload); {
	case size < 126:
		head = append(head, byte(size))
	case size < 65536:
		head = binary.BigEndian.AppendUint16(append(head, 126), uint16(size))
	default:
		head = binary.BigEndian.AppendUint64(append(head, 127), uint64(size))
	}
	p.conn.Write(append(head, payload...))
}

func (p *peer) read() (opcode byte, payload []byte, masked bool, err error) {
	var head [2]byte
	if _, err = io.ReadFull(p.reader, head[:]); err != nil {
		return
	}
	size := uint64(head[1] & 0x7F)
	if size == 126 {
		var more [2]byte
		io.ReadFull(p.reader, more[:])
		size = uint64(binary.BigEndian.Uint16(more[:]))
	} else if size == 127 {
		var more [8]byte
		io.ReadFull(p.reader, more[:])
		size = binary.BigEndian.Uint64(more[:])
	}
	masked = head[1]&0x80 != 0
	var mask [4]byte
	if masked {
		io.ReadFull(p.reader, mask[:])
	}
	payload = make([]byte, size)
	_, err = io.ReadFull(p.reader, payload)
	for at := range payload {
		payload[at] ^= mask[at%4]
	}
	return head[0] & 0x0F, payload, masked, err
}

// wsServer answers the opening handshake and hands the connection to serve. accept changes the
// Sec-WebSocket-Accept it answers with, to play a server that is not one.
func wsServer(secure bool, accept func(string) string, serve func(*peer)) *httptest.Server {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/no" {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		conn, buffered, _ := w.(http.Hijacker).Hijack()
		defer conn.Close()
		sum := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + wsGUID))
		said := base64.StdEncoding.EncodeToString(sum[:])
		if accept != nil {
			said = accept(said)
		}
		io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: "+said+"\r\n\r\n")
		serve(&peer{conn, buffered.Reader, r})
	})
	if secure {
		return httptest.NewTLSServer(handler)
	}
	return httptest.NewServer(handler)
}

func wsAddress(server *httptest.Server, path string) string {
	return "ws" + strings.TrimPrefix(server.URL, "http") + path
}

func TestWebSocketSendsMaskedTextAndReadsEverySize(t *testing.T) {
	asked := make(chan *http.Request, 1)
	server := wsServer(false, nil, func(p *peer) {
		asked <- p.asked
		for {
			opcode, payload, masked, err := p.read()
			if err != nil || opcode == wsClose {
				return
			}
			if !masked {
				p.write(0x80|wsText, []byte("not masked"))
				continue
			}
			p.write(0x80|opcode, payload) // said back, as a server says it
		}
	})
	defer server.Close()
	socket, err := wsDial(context.Background(), wsAddress(server, "/v1/spaces/abcdefghij/socket?x=1"), map[string]string{"Authorization": "Bearer bst_x"}, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer socket.close()
	request := <-asked
	if request.Header.Get("Authorization") != "Bearer bst_x" || request.URL.RequestURI() != "/v1/spaces/abcdefghij/socket?x=1" || request.Header.Get("Sec-WebSocket-Version") != "13" {
		t.Fatalf("asked %v %v", request.URL, request.Header)
	}
	if key, _ := base64.StdEncoding.DecodeString(request.Header.Get("Sec-WebSocket-Key")); len(key) != 16 {
		t.Fatalf("the key is %d bytes", len(key))
	}
	// One byte of length, two, and eight; and letters that are more than one byte.
	for _, text := range []string{`{"type":"bye"}`, "", strings.Repeat("a", 125), strings.Repeat("b", 126), strings.Repeat("é", 40000), strings.Repeat("c", 70000)} {
		if err := socket.send(text); err != nil {
			t.Fatal(err)
		}
		back, err := socket.read()
		if err != nil || back != text {
			t.Fatalf("sent %d bytes, got %d back: %v", len(text), len(back), err)
		}
	}
}

func TestWebSocketAnswersPingsPutsPiecesTogetherAndReadsTheClose(t *testing.T) {
	ponged := make(chan string, 1)
	server := wsServer(false, nil, func(p *peer) {
		p.write(0x80|wsPing, []byte("are you there"))
		opcode, payload, masked, _ := p.read()
		if opcode == wsPong && masked {
			ponged <- string(payload)
		}
		// One message in three pieces, with a ping between them.
		p.write(wsText, []byte(`{"type":`))
		p.write(0x80|wsPing, nil)
		p.write(wsContinue, []byte(`"comm`))
		p.write(0x80|wsContinue, []byte(`and"}`))
		p.write(0x80|wsPong, []byte("unasked")) // ignored
		p.write(0x80|wsText, []byte("whole"))
		p.write(0x80|wsClose, []byte{0x11, 0x31, 'n', 'o'}) // 4401
		p.read()
		p.read()
	})
	defer server.Close()
	socket, err := wsDial(context.Background(), wsAddress(server, "/"), nil, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer socket.close()
	if text, err := socket.read(); err != nil || text != `{"type":"command"}` {
		t.Fatalf("read %q %v", text, err)
	}
	if said := <-ponged; said != "are you there" {
		t.Fatalf("answered the ping with %q", said)
	}
	if text, err := socket.read(); err != nil || text != "whole" {
		t.Fatalf("read %q %v", text, err)
	}
	_, err = socket.read()
	var closed *wsClosed
	if !errors.As(err, &closed) || closed.Code != 4401 || !neverAgain(closed.Code) || neverAgain(1006) {
		t.Fatalf("ended with %v", err)
	}
	socket.close()
	socket.close()
	if socket.send("after") == nil {
		t.Fatal("a closed connection took a message")
	}
}

func TestWebSocketCloseSaysGoodbyeAndASilentServerIsTakenForDead(t *testing.T) {
	said := make(chan []byte, 1)
	server := wsServer(false, nil, func(p *peer) {
		for {
			opcode, payload, masked, err := p.read()
			if err != nil {
				return
			}
			if opcode == wsClose && masked {
				said <- payload
				return
			}
		}
	})
	defer server.Close()
	socket, err := wsDial(context.Background(), wsAddress(server, "/"), nil, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	socket.quiet = 200 * time.Millisecond
	began := time.Now()
	if _, err := socket.read(); err == nil || time.Since(began) > 2*time.Second {
		t.Fatalf("a silent server: %v after %v", err, time.Since(began))
	}
	socket.close()
	select {
	case code := <-said:
		if len(code) != 2 || binary.BigEndian.Uint16(code) != 1000 {
			t.Fatalf("closed with %v", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no goodbye")
	}
}

func TestWebSocketIsNotTakenByAServerThatIsNotOne(t *testing.T) {
	wrong := wsServer(false, func(string) string { return "bm90IGl0" }, func(*peer) {})
	defer wrong.Close()
	if _, err := wsDial(context.Background(), wsAddress(wrong, "/"), nil, 2*time.Second); !errors.Is(err, errNotTaken) {
		t.Fatalf("a wrong accept: %v", err)
	}
	if _, err := wsDial(context.Background(), wsAddress(wrong, "/no"), nil, 2*time.Second); !errors.Is(err, errNotTaken) {
		t.Fatalf("a 403: %v", err)
	}
	if _, err := wsDial(context.Background(), "http://127.0.0.1:9/", nil, time.Second); err == nil {
		t.Fatal("http is not a WebSocket address")
	}
	if _, err := wsDial(context.Background(), "ws://127.0.0.1:9/", nil, time.Second); err == nil {
		t.Fatal("nobody listens there")
	}
	if _, err := wsDial(context.Background(), wsAddress(wrong, "/"), map[string]string{"X": "a\r\nb"}, time.Second); err == nil {
		t.Fatal("a header with a line break was sent")
	}
	// A server that takes the connection and says nothing: the handshake ends with the timeout, and at
	// once when the caller stops.
	silent, _ := net.Listen("tcp", "127.0.0.1:0")
	defer silent.Close()
	go func() {
		for {
			conn, err := silent.Accept()
			if err != nil {
				return
			}
			defer conn.Close()
		}
	}()
	began := time.Now()
	if _, err := wsDial(context.Background(), "ws://"+silent.Addr().String()+"/", nil, 300*time.Millisecond); err == nil || time.Since(began) > 2*time.Second {
		t.Fatalf("a silent handshake: %v after %v", err, time.Since(began))
	}
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(100*time.Millisecond, cancel)
	began = time.Now()
	if _, err := wsDial(ctx, "ws://"+silent.Addr().String()+"/", nil, 10*time.Second); err == nil || time.Since(began) > 2*time.Second {
		t.Fatalf("a stopped handshake: %v after %v", err, time.Since(began))
	}
}

func TestWebSocketOverTLS(t *testing.T) {
	server := wsServer(true, nil, func(p *peer) {
		_, payload, _, _ := p.read()
		p.write(0x80|wsText, append([]byte("secure "), payload...))
		p.read()
	})
	defer server.Close()
	address := "wss" + strings.TrimPrefix(server.URL, "https") + "/"
	// A certificate nobody vouches for is refused.
	if _, err := wsDial(context.Background(), address, nil, 2*time.Second); err == nil {
		t.Fatal("an unknown certificate was believed")
	}
	wsRoots = x509.NewCertPool()
	wsRoots.AddCert(server.Certificate())
	defer func() { wsRoots = nil }()
	socket, err := wsDial(context.Background(), address, nil, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer socket.close()
	socket.send("hello")
	if text, err := socket.read(); err != nil || text != "secure hello" {
		t.Fatalf("read %q %v", text, err)
	}
}

func TestWebSocketRefusesAMessageThatIsTooLarge(t *testing.T) {
	server := wsServer(false, nil, func(p *peer) {
		p.conn.Write(binary.BigEndian.AppendUint64([]byte{0x80 | wsText, 127}, 1<<40))
		p.read()
	})
	defer server.Close()
	socket, err := wsDial(context.Background(), wsAddress(server, "/"), nil, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer socket.close()
	if _, err := socket.read(); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("read: %v", err)
	}
}
