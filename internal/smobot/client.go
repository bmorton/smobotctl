// Package smobot is a client for the HTTP API a Smobot grill controller
// serves on the local network.
//
// The API is undocumented; this follows what the device's own web UI does.
// There is no authentication.
package smobot

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultTimeout is the per-request timeout. The device's HTTP server is slow
// and erratic: responses have been seen to take anywhere from 0.6s to 17s.
const DefaultTimeout = 30 * time.Second

// ErrUnreachable wraps transport failures (refused, timed out, no route), as
// opposed to a device that answered with something unexpected.
var ErrUnreachable = errors.New("smobot unreachable")

// HTTPError is a non-2xx response from the device.
type HTTPError struct {
	Method string
	URL    string
	Status int
	Body   string
}

func (e *HTTPError) Error() string {
	msg := fmt.Sprintf("%s %s: HTTP %d", e.Method, e.URL, e.Status)
	if e.Body != "" {
		msg += ": " + e.Body
	}
	return msg
}

// maxBody bounds how much of a response is read; real payloads are ~200 bytes.
const maxBody = 1 << 20

// Client talks to one Smobot.
type Client struct {
	host    string
	baseURL string
	http    *http.Client
	// The device copes badly with concurrent requests, so they are serialized.
	mu sync.Mutex
}

// NewClient returns a client for host, which may be an IP or hostname,
// optionally with a port or an http:// scheme. A zero timeout means
// DefaultTimeout.
func NewClient(host string, timeout time.Duration) (*Client, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return nil, errors.New("empty host")
	}
	raw := host
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid host %q", host)
	}
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	return &Client{
		host:    u.Host,
		baseURL: u.Scheme + "://" + u.Host + "/ajax/",
		http: &http.Client{
			Timeout: timeout,
			// The device mishandles reused connections: one per request.
			Transport: &http.Transport{DisableKeepAlives: true},
		},
	}, nil
}

// Host returns the host[:port] the client talks to.
func (c *Client) Host() string { return c.host }

// Status fetches and normalizes the current device status.
func (c *Client) Status(ctx context.Context) (*Status, error) {
	body, err := c.Do(ctx, http.MethodGet, "smobot", "", nil)
	if err != nil {
		return nil, err
	}
	s, err := ParseStatus(body)
	if err != nil {
		return nil, err
	}
	s.Host = c.host
	s.Timestamp = time.Now().UTC().Truncate(time.Second)
	return s, nil
}

// SetSetpoint sets the grill target temperature, in the device's configured
// unit, and returns the response body.
//
// The device answers "OK" whether or not it applied the value: it ignores
// writes while inactive and silently coerces values it does not like. Read
// the status back to learn what happened.
func (c *Client) SetSetpoint(ctx context.Context, setpoint int) (string, error) {
	// The device only understands a form-encoded body; JSON is accepted and
	// ignored.
	form := url.Values{"setpoint": {strconv.Itoa(setpoint)}}.Encode()
	body, err := c.Do(ctx, http.MethodPost, "setgrillset", "application/x-www-form-urlencoded", []byte(form))
	return strings.TrimSpace(string(body)), err
}

// Do sends a request to a path under /ajax/ and returns the response body.
// A GET that times out is retried once.
func (c *Client) Do(ctx context.Context, method, path, contentType string, body []byte) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, err := c.do(ctx, method, path, contentType, body)
	var netErr net.Error
	if method == http.MethodGet && errors.As(err, &netErr) && netErr.Timeout() && ctx.Err() == nil {
		data, err = c.do(ctx, method, path, contentType, body)
	}
	return data, err
}

func (c *Client) do(ctx context.Context, method, path, contentType string, body []byte) ([]byte, error) {
	target := c.baseURL + strings.TrimPrefix(path, "/")
	var reader io.Reader
	if body != nil {
		reader = strings.NewReader(string(body))
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "*/*")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w at %s: %w", ErrUnreachable, c.host, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, fmt.Errorf("%w at %s: %w", ErrUnreachable, c.host, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &HTTPError{Method: method, URL: target, Status: resp.StatusCode, Body: snippet(data)}
	}
	return data, nil
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 200 {
		s = s[:200] + "..."
	}
	return s
}
