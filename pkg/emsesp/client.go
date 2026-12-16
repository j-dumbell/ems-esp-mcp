// Package emsesp is a read-only client for the EMS-ESP HTTP API.
//
// See https://emsesp.org/Commands#http.
package emsesp

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Device names used in API paths.
const (
	DeviceSystem            = "system"
	DeviceBoiler            = "boiler"
	DeviceThermostat        = "thermostat"
	DeviceMixer             = "mixer"
	DeviceHeatPump          = "heatpump"
	DeviceSolar             = "solar"
	DeviceGateway           = "gateway"
	DeviceSwitch            = "switch"
	DeviceController        = "controller"
	DevicePump              = "pump"
	DeviceGeneric           = "generic"
	DeviceHeatSource        = "heatsource"
	DeviceVentilation       = "ventilation"
	DeviceTemperatureSensor = "temperaturesensor"
	DeviceAnalogSensor      = "analogsensor"
	DeviceCustom            = "custom"
)

const (
	defaultTimeout   = 10 * time.Second
	maxResponseBytes = 4 << 20
)

// Client is an EMS-ESP API client. It is safe for concurrent use.
type Client struct {
	baseURL    *url.URL
	httpClient *http.Client
	token      string
	username   string
	password   string
}

// Option configures a [Client].
type Option func(*Client)

// WithHTTPClient sets the HTTP client. The default has a 10 second timeout.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// WithToken sets an API key, sent as a bearer token.
// Firmware 3.10.0 and later require one for all requests.
func WithToken(token string) Option {
	return func(c *Client) { c.token = token }
}

// WithBasicAuth sets basic auth credentials. It is ignored if [WithToken] is set.
func WithBasicAuth(username, password string) Option {
	return func(c *Client) { c.username, c.password = username, password }
}

// Errors returned by [NewClient].
var (
	ErrInvalidBaseURL = errors.New("emsesp: invalid base URL")
	ErrInvalidScheme  = errors.New("emsesp: URL scheme must be http or https")
	ErrMissingHost    = errors.New("emsesp: base URL has no host")
)

// NewClient returns a client for the gateway at baseURL, such as
// "http://ems-esp.local". The URL must use the http or https scheme.
func NewClient(baseURL string, opts ...Option) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidBaseURL, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("%w, got %q", ErrInvalidScheme, u.Scheme)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("%w: %q", ErrMissingHost, baseURL)
	}
	u.Path = strings.TrimSuffix(u.Path, "/")

	c := &Client{baseURL: u, httpClient: &http.Client{Timeout: defaultTimeout}}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// APIError is returned when the gateway responds with a non-2xx status.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("emsesp: HTTP %d: %s", e.StatusCode, e.Message)
}

// get performs GET /api/<segments...> and returns the response body.
// Segments are split on "/" and each part is path-escaped.
func (c *Client) get(ctx context.Context, segments ...string) ([]byte, error) {
	var parts []string
	for _, s := range segments {
		for p := range strings.SplitSeq(s, "/") {
			if p != "" {
				parts = append(parts, url.PathEscape(p))
			}
		}
	}
	endpoint := c.baseURL.String() + "/api/" + strings.Join(parts, "/")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("emsesp: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	switch {
	case c.token != "":
		req.Header.Set("Authorization", "Bearer "+c.token)
	case c.username != "" || c.password != "":
		req.SetBasicAuth(c.username, c.password)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("emsesp: %w", err) // err names the method and URL
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("emsesp: read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, newAPIError(resp.StatusCode, body)
	}
	return body, nil
}

// newAPIError builds an APIError from the gateway's {"message": ...} body,
// falling back to the raw body or the status text.
func newAPIError(status int, body []byte) *APIError {
	var m struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &m) == nil && m.Message != "" {
		return &APIError{StatusCode: status, Message: m.Message}
	}
	msg := strings.TrimSpace(string(body))
	if msg == "" || msg == "{}" {
		msg = http.StatusText(status)
	}
	return &APIError{StatusCode: status, Message: msg}
}

// getJSON performs a GET and decodes the JSON response into out.
func (c *Client) getJSON(ctx context.Context, out any, segments ...string) error {
	body, err := c.get(ctx, segments...)
	if err != nil {
		return err
	}
	// Be lenient with firmware output.
	err = json.Unmarshal(body, out,
		jsontext.AllowDuplicateNames(true),
		jsontext.AllowInvalidUTF8(true))
	if err != nil {
		return fmt.Errorf("emsesp: decode response: %w", err)
	}
	return nil
}
