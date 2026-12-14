// SPDX-License-Identifier: Apache-2.0

package boodskap

// A small WebSocket client (RFC 6455) from the standard library alone: only what a Thing's held
// connection speaks, which is text frames of JSON, pings and a close.

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// Without a word for this long (the server pings every 30 seconds) the connection is taken for dead.
const wsQuiet = 75 * time.Second

// One message may be this large. What a Space sends a Thing is far smaller.
const wsLargest = 4 << 20

const (
	wsContinue = 0
	wsText     = 1
	wsBinary   = 2
	wsClose    = 8
	wsPing     = 9
	wsPong     = 10
)

// The authorities a wss:// server's certificate is checked against. nil: the system's own.
var wsRoots *x509.CertPool

var errNotTaken = errors.New("the connection was not taken")

// wsClosed is how a read ends when the other side said goodbye. Code is its reason (1005: none given).
type wsClosed struct{ Code int }

func (e *wsClosed) Error() string { return fmt.Sprintf("closed %d", e.Code) }

// wsConn is one WebSocket. read is for one goroutine; send and close may be called from any.
type wsConn struct {
	conn   net.Conn
	reader *bufio.Reader
	quiet  time.Duration
	write  sync.Mutex
	once   sync.Once
}

// wsDial opens ws:// or wss:// and does the opening handshake. timeout covers all of it.
func wsDial(ctx context.Context, address string, headers map[string]string, timeout time.Duration) (*wsConn, error) {
	parsed, err := url.Parse(address)
	if err != nil {
		return nil, err
	}
	secure := parsed.Scheme == "wss"
	if !secure && parsed.Scheme != "ws" {
		return nil, fmt.Errorf("%q is not a WebSocket address", parsed.Scheme)
	}
	port := parsed.Port()
	if port == "" {
		port = "80"
		if secure {
			port = "443"
		}
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	raw, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(parsed.Hostname(), port))
	if err != nil {
		return nil, err
	}
	// A stop while the handshake is on its way ends it at once.
	defer context.AfterFunc(ctx, func() { raw.Close() })()
	conn := raw
	if secure {
		secured := tls.Client(raw, &tls.Config{ServerName: parsed.Hostname(), MinVersion: tls.VersionTLS12, RootCAs: wsRoots})
		if err := secured.HandshakeContext(ctx); err != nil {
			raw.Close()
			return nil, err
		}
		conn = secured
	}
	conn.SetDeadline(time.Now().Add(timeout))
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		conn.Close()
		return nil, err
	}
	key := base64.StdEncoding.EncodeToString(nonce)
	path := parsed.EscapedPath()
	if path == "" {
		path = "/"
	}
	if parsed.RawQuery != "" {
		path += "?" + parsed.RawQuery
	}
	var asked strings.Builder
	fmt.Fprintf(&asked, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n", path, parsed.Host, key)
	for name, value := range headers {
		if strings.ContainsAny(name+value, "\r\n") {
			conn.Close()
			return nil, errNotTaken
		}
		fmt.Fprintf(&asked, "%s: %s\r\n", name, value)
	}
	asked.WriteString("\r\n")
	if _, err := io.WriteString(conn, asked.String()); err != nil {
		conn.Close()
		return nil, err
	}
	reader := bufio.NewReaderSize(conn, 4096)
	answer, err := http.ReadResponse(reader, &http.Request{Method: http.MethodGet})
	if err != nil {
		conn.Close()
		return nil, err
	}
	accept := sha1.Sum([]byte(key + wsGUID))
	if answer.StatusCode != http.StatusSwitchingProtocols ||
		!strings.EqualFold(answer.Header.Get("Upgrade"), "websocket") ||
		answer.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(accept[:]) {
		conn.Close()
		return nil, errNotTaken
	}
	if ctx.Err() != nil {
		conn.Close()
		return nil, ctx.Err()
	}
	conn.SetDeadline(time.Time{})
	return &wsConn{conn: conn, reader: reader, quiet: wsQuiet}, nil
}

// frame writes one whole frame, masked as a client's must be.
func (w *wsConn) frame(opcode byte, payload []byte) error {
	head := make([]byte, 0, 14+len(payload))
	head = append(head, 0x80|opcode)
	switch size := len(payload); {
	case size < 126:
		head = append(head, 0x80|byte(size))
	case size < 65536:
		head = append(head, 0x80|126)
		head = binary.BigEndian.AppendUint16(head, uint16(size))
	default:
		head = append(head, 0x80|127)
		head = binary.BigEndian.AppendUint64(head, uint64(size))
	}
	var mask [4]byte
	if _, err := rand.Read(mask[:]); err != nil {
		return err
	}
	head = append(head, mask[:]...)
	start := len(head)
	head = append(head, payload...)
	for at := start; at < len(head); at++ {
		head[at] ^= mask[(at-start)%4]
	}
	w.write.Lock()
	defer w.write.Unlock()
	w.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err := w.conn.Write(head)
	return err
}

// send writes one text message.
func (w *wsConn) send(text string) error { return w.frame(wsText, []byte(text)) }

// read gives the next text message. It answers pings by itself. *wsClosed: the other side closed.
func (w *wsConn) read() (string, error) {
	var whole []byte
	for {
		w.conn.SetReadDeadline(time.Now().Add(w.quiet))
		var head [2]byte
		if _, err := io.ReadFull(w.reader, head[:]); err != nil {
			return "", err
		}
		opcode, size := head[0]&0x0F, uint64(head[1]&0x7F)
		switch size {
		case 126:
			var more [2]byte
			if _, err := io.ReadFull(w.reader, more[:]); err != nil {
				return "", err
			}
			size = uint64(binary.BigEndian.Uint16(more[:]))
		case 127:
			var more [8]byte
			if _, err := io.ReadFull(w.reader, more[:]); err != nil {
				return "", err
			}
			size = binary.BigEndian.Uint64(more[:])
		}
		if size > wsLargest || uint64(len(whole))+size > wsLargest || (opcode >= wsClose && size > 125) {
			return "", errors.New("a message was too large")
		}
		var mask [4]byte
		masked := head[1]&0x80 != 0
		if masked {
			if _, err := io.ReadFull(w.reader, mask[:]); err != nil {
				return "", err
			}
		}
		payload := make([]byte, size)
		if _, err := io.ReadFull(w.reader, payload); err != nil {
			return "", err
		}
		if masked {
			for at := range payload {
				payload[at] ^= mask[at%4]
			}
		}
		switch opcode {
		case wsClose:
			code := 1005
			if len(payload) >= 2 {
				code = int(binary.BigEndian.Uint16(payload))
			}
			return "", &wsClosed{Code: code}
		case wsPing:
			if err := w.frame(wsPong, payload); err != nil {
				return "", err
			}
		case wsContinue, wsText, wsBinary:
			whole = append(whole, payload...)
			if head[0]&0x80 != 0 {
				return strings.ToValidUTF8(string(whole), "�"), nil
			}
		}
	}
}

// close says goodbye (when it still can) and lets the connection go. Safe to call more than once.
func (w *wsConn) close() {
	w.once.Do(func() {
		w.frame(wsClose, []byte{0x03, 0xE8}) // 1000: a normal end
		w.conn.Close()
	})
}
