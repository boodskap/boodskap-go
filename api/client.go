// SPDX-License-Identifier: Apache-2.0

// Package api is a client for the whole public API of a Space: what a person or an API key may call.
// Its methods (client_gen.go) are written from the API's OpenAPI document, one for each route.
//
// A Thing that only sends values wants the package above this one instead.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Agent is what this library calls itself when it asks.
const Agent = "boodskap-go/0.1.0"

// Client calls the API as one caller. Make one with New.
type Client struct {
	base  string
	token string
	// HTTP is what carries the requests. Change it for other timeouts or a proxy.
	HTTP *http.Client
}

// New makes a client for the API at address (https://<api host>, the part of a Space address before
// /v1) that calls with token: an API key, or a person's session token.
func New(address, token string) (*Client, error) {
	base := strings.TrimRight(strings.TrimSpace(address), "/")
	parsed, err := url.Parse(base)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || strings.Trim(parsed.Path, "/") != "" {
		return nil, fmt.Errorf("%q is not the API's address. It looks like https://<api host>: a Space address without /v1/spaces/<space>", address)
	}
	if token == "" {
		return nil, errors.New("a token is needed: an API key of the Space")
	}
	return &Client{base: base, token: token, HTTP: &http.Client{Timeout: 30 * time.Second}}, nil
}

// Query is what goes after the "?" of an address, by name. Empty values are left out.
type Query map[string]string

// ProblemError is what the API answers when it refuses (RFC 9457 problem details).
type ProblemError struct {
	// Status is the HTTP status. 0: the API was never asked, or did not answer.
	Status    int    `json:"-"`
	Type      string `json:"type,omitempty"`
	Title     string `json:"title,omitempty"`
	Detail    string `json:"detail,omitempty"`
	RequestID string `json:"requestId,omitempty"`
	// Meter says which limit was reached, on a 429. apiRequestsPerMinute means slow down and try
	// again; any other is a limit of the plan.
	Meter string   `json:"meter,omitempty"`
	Used  *float64 `json:"used,omitempty"`
	Limit *float64 `json:"limit,omitempty"`
}

func (e *ProblemError) Error() string {
	if e.Detail != "" {
		return e.Detail
	}
	if e.Title != "" {
		return e.Title
	}
	return fmt.Sprintf("The API answered %d.", e.Status)
}

// ReadProblem makes the error for an answer that is not a success. A body that is not a problem
// document gives an error with the status alone.
func ReadProblem(status int, contentType string, body []byte) *ProblemError {
	problem := &ProblemError{}
	if strings.Contains(strings.ToLower(contentType), "application/problem+json") {
		if json.Unmarshal(body, problem) != nil {
			problem = &ProblemError{}
		}
	}
	problem.Status = status
	return problem
}

type settings struct {
	headers map[string]string
	etag    *string
}

// Option changes one call.
type Option func(*settings)

// IdempotencyKey makes a write safe to repeat: the same key gets the first answer again.
func IdempotencyKey(key string) Option {
	return func(s *settings) { s.headers["Idempotency-Key"] = key }
}

// IfMatch makes an update or delete happen only when the version is still the one that was read.
func IfMatch(etag string) Option {
	return func(s *settings) { s.headers["If-Match"] = etag }
}

// ETag keeps the answer's version in into, to hand to IfMatch later.
func ETag(into *string) Option {
	return func(s *settings) { s.etag = into }
}

// As reads an answer into a type of your own:
//
//	thing, err := api.As[Thing](client.GetV1SpacesKeyThingsThing(ctx, space, "pump"))
func As[T any](answer any, err error) (T, error) {
	var into T
	if err != nil {
		return into, err
	}
	text, err := json.Marshal(answer)
	if err != nil {
		return into, err
	}
	return into, json.Unmarshal(text, &into)
}

func esc(part string) string { return url.PathEscape(part) }

// call is the one way a generated method asks. text is the content type a string body is sent as.
func (c *Client) call(ctx context.Context, method, path string, query Query, body any, text string, opts []Option) (any, error) {
	set := settings{headers: map[string]string{}}
	for _, opt := range opts {
		opt(&set)
	}
	address := c.base + path
	if len(query) > 0 {
		values := url.Values{}
		for name, value := range query {
			if value != "" {
				values.Set(name, value)
			}
		}
		if encoded := values.Encode(); encoded != "" {
			address += "?" + encoded
		}
	}
	var sending io.Reader
	contentType := ""
	if body != nil {
		contentType = "application/json"
		switch value := body.(type) {
		case string:
			if text != "" {
				contentType = text
			}
			sending = strings.NewReader(value)
		case []byte:
			if text != "" {
				contentType = text
			}
			sending = bytes.NewReader(value)
		default:
			encoded, err := json.Marshal(body)
			if err != nil {
				return nil, err
			}
			sending = bytes.NewReader(encoded)
		}
	}
	request, err := http.NewRequestWithContext(ctx, method, address, sending)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("User-Agent", Agent)
	request.Header.Set("Accept", "application/json")
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	for name, value := range set.headers {
		request.Header.Set(name, value)
	}
	answer, err := c.HTTP.Do(request)
	if err != nil {
		return nil, err
	}
	defer answer.Body.Close()
	read, err := io.ReadAll(answer.Body)
	if err != nil {
		return nil, err
	}
	if answer.StatusCode < 200 || answer.StatusCode >= 300 {
		return nil, ReadProblem(answer.StatusCode, answer.Header.Get("Content-Type"), read)
	}
	if set.etag != nil {
		*set.etag = answer.Header.Get("ETag")
	}
	if len(bytes.TrimSpace(read)) == 0 {
		return nil, nil
	}
	if !strings.Contains(strings.ToLower(answer.Header.Get("Content-Type")), "json") {
		return string(read), nil
	}
	var value any
	if err := json.Unmarshal(read, &value); err != nil {
		return nil, fmt.Errorf("the API's answer could not be read: %w", err)
	}
	return value, nil
}
