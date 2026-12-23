// Copyright (c) Amesio <support@amesio.com>

// Package amesio provides an HTTP client for communicating with the Amesio API.
package amesio

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

// Version is the SDK version string.
const Version = "1.0.8"

// userAgentProduct is one "name/version" product of RFC 9110 token characters.
var userAgentProduct = regexp.MustCompile("^[!#$%&'*+.^_`|~0-9A-Za-z-]+/[!#$%&'*+.^_`|~0-9A-Za-z-]+$")

const (
	maxUserAgentProducts      = 8
	maxUserAgentProductLength = 64
)

// buildUserAgent builds the string sent as X-User-Agent, once per client:
// "[<product>/<version> ...] amesio-go/<version>".
// A product that is not a valid "name/version" token pair, or is longer than
// 64 characters, is dropped rather than failing the client, so a library that
// passes an undefined version never breaks its users' requests. At most the
// first 8 valid products are kept, in the order given.
func buildUserAgent(products []string) string {
	parts := make([]string, 0, maxUserAgentProducts+1)

	for _, product := range products {
		if len(parts) == maxUserAgentProducts {
			break
		}

		if len(product) > maxUserAgentProductLength || !userAgentProduct.MatchString(product) {
			continue
		}

		parts = append(parts, product)
	}

	parts = append(parts, "amesio-go/"+Version)

	return strings.Join(parts, " ")
}

// telemetryDisabledByEnvironment reports whether AMESIO_TELEMETRY_DISABLED is
// "1" or "true" (any case, surrounding whitespace ignored).
func telemetryDisabledByEnvironment() bool {
	flag := strings.ToLower(strings.TrimSpace(os.Getenv("AMESIO_TELEMETRY_DISABLED")))

	return flag == "1" || flag == "true"
}

// ClientOptions configures the Client.
type ClientOptions struct {
	// Endpoint is the base URL for the API.
	Endpoint string

	// APIKey is a workspace API key, sent as the X-API-Key header. Set APIKey
	// or AccessToken, not both: NewClient returns an error for both.
	APIKey string

	// AccessToken is an OAuth access token, sent as Authorization: Bearer.
	AccessToken string

	// Headers are default headers included in every request.
	Headers map[string]string

	// Timeout is the request timeout duration. Defaults to 30s.
	Timeout time.Duration

	// MaxRetries is the maximum number of retries for retryable errors. Defaults to 3.
	MaxRetries int

	// RetryBaseDelay is the base delay for exponential backoff. Defaults to 500ms.
	RetryBaseDelay time.Duration

	// HTTPClient is an optional custom HTTP client. If nil, a default client is used.
	HTTPClient *http.Client

	// UserAgentProducts are "name/version" products that name what is built on
	// the SDK, sent in front of it: []string{"my-crm-sync/2.1.0"} gives
	// "my-crm-sync/2.1.0 amesio-go/<version>". An entry that is not a valid
	// RFC 9110 token pair or is longer than 64 characters is ignored, and only
	// the first 8 valid entries are kept. An X-User-Agent in Headers still
	// replaces the whole value.
	UserAgentProducts []string

	// TelemetryDisabled sends no X-User-Agent and ignores UserAgentProducts;
	// headers in Headers still go out untouched. Setting the environment
	// variable AMESIO_TELEMETRY_DISABLED to "1" or "true" (any case) has the
	// same effect. The SDK never sets User-Agent either way: Go's HTTP client
	// sends its own default, or the one given in Headers.
	TelemetryDisabled bool
}

// Client is an HTTP client for communicating with the Amesio API.
type Client struct {
	endpoint       string
	defaultHeaders map[string]string
	httpClient     *http.Client
	maxRetries     int
	retryBaseDelay time.Duration
}

// errClientBothCredentials is returned by NewClient, before it builds
// anything, when the options set both an API key and an access token.
var errClientBothCredentials = errors.New("amesio: pass either APIKey or AccessToken to the Amesio client, not both")

// NewClient creates a new Client with the given configuration options. It
// returns an error, and no client, when opts sets both APIKey and
// AccessToken; an empty string counts as not set.
func NewClient(opts ClientOptions) (*Client, error) {
	if opts.APIKey != "" && opts.AccessToken != "" {
		return nil, errClientBothCredentials
	}

	endpoint := opts.Endpoint
	if endpoint == "" {
		endpoint = "https://api.amesio.com"
	}

	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	maxRetries := opts.MaxRetries
	if maxRetries == 0 {
		maxRetries = 3
	}

	retryBaseDelay := opts.RetryBaseDelay
	if retryBaseDelay == 0 {
		retryBaseDelay = 500 * time.Millisecond
	}

	headers := map[string]string{}

	if !opts.TelemetryDisabled && !telemetryDisabledByEnvironment() {
		headers["X-User-Agent"] = buildUserAgent(opts.UserAgentProducts)
	}

	// A caller header wins over the SDK's X-User-Agent, whatever its case:
	// Command.Send sets each one in map order, so a differently cased duplicate
	// would win at random.
	for k, v := range opts.Headers {
		for existing := range headers {
			if strings.EqualFold(existing, k) {
				delete(headers, existing)
			}
		}
		headers[k] = v
	}

	if opts.APIKey != "" {
		headers["X-API-Key"] = opts.APIKey
	}

	if opts.AccessToken != "" {
		headers["Authorization"] = "Bearer " + opts.AccessToken
	}

	httpClient := opts.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: timeout,
		}
	}

	return &Client{
		endpoint:       endpoint,
		defaultHeaders: headers,
		httpClient:     httpClient,
		maxRetries:     maxRetries,
		retryBaseDelay: retryBaseDelay,
	}, nil
}

// isRetryable checks if a status code is retryable.
func (c *Client) isRetryable(statusCode int) bool {
	return statusCode == 429 || statusCode >= 500
}

// newIdempotencyKey returns a random (version 4) UUID.
func newIdempotencyKey() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// RequestOptions configures one SendWithOptions call.
type RequestOptions struct {
	// APIKey is a workspace API key for this request only, sent as the
	// X-API-Key header instead of the client's credential.
	APIKey string

	// AccessToken is an OAuth access token for this request only, sent as
	// Authorization: Bearer instead of the client's credential.
	AccessToken string
}

// errBothCredentials is returned, before any request, when one call is given
// both an API key and an access token.
var errBothCredentials = errors.New("amesio: pass either APIKey or AccessToken to SendWithOptions, not both")

// headersFor returns the client's headers for one call, on a copy, so the
// client and concurrent calls never see another call's credential. A
// credential in opts replaces every credential header the client would send,
// however it was spelled in ClientOptions.Headers.
func (c *Client) headersFor(opts RequestOptions) (map[string]string, error) {
	if opts.APIKey != "" && opts.AccessToken != "" {
		return nil, errBothCredentials
	}

	hasCredential := opts.APIKey != "" || opts.AccessToken != ""
	headers := make(map[string]string, len(c.defaultHeaders)+2)

	for k, v := range c.defaultHeaders {
		if hasCredential && (strings.EqualFold(k, "X-API-Key") || strings.EqualFold(k, "Authorization")) {
			continue
		}

		headers[k] = v
	}

	if opts.APIKey != "" {
		headers["X-API-Key"] = opts.APIKey
	}

	if opts.AccessToken != "" {
		headers["Authorization"] = "Bearer " + opts.AccessToken
	}

	return headers, nil
}

// Send executes a Command against the API with automatic retries and returns the result.
func (c *Client) Send(cmd *Command) (*CommandResult, error) {
	return c.SendWithOptions(cmd, RequestOptions{})
}

// SendWithOptions executes a Command like Send, authenticated with the
// credential in opts instead of the client's. An APIKey or AccessToken there
// is sent with this request and every retry of it; the client's X-API-Key and
// Authorization headers, from its credential or its Headers, are left out.
// Headers set on the command still win, and the client itself is unchanged.
// Giving both APIKey and AccessToken returns an error and sends nothing.
func (c *Client) SendWithOptions(cmd *Command, opts RequestOptions) (*CommandResult, error) {
	var lastResult *CommandResult
	var lastErr error

	headers, err := c.headersFor(opts)
	if err != nil {
		return nil, err
	}

	// A retried POST that reached the server the first time (a 5xx, or a network
	// error after the request was sent) would create the record twice. One key per
	// logical call, minted before the loop, lets the server recognise every attempt
	// as the same request; it rides on this call's copy of the defaults so the
	// caller's command is left as it was built.
	if cmd.needsIdempotencyKey() {
		key, err := newIdempotencyKey()
		if err != nil {
			return nil, err
		}

		headers["Idempotency-Key"] = key
	}

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		result, err := cmd.Send(c.endpoint, headers, c.httpClient)
		if err != nil {
			lastErr = err
			lastResult = nil
			// Network errors are retryable
			if attempt < c.maxRetries {
				delay := c.retryBaseDelay * time.Duration(math.Pow(2, float64(attempt)))
				time.Sleep(delay)
				continue
			}
			break
		}

		lastResult = result
		lastErr = nil

		if result.Success {
			return result, nil
		}

		if !c.isRetryable(result.StatusCode) || attempt == c.maxRetries {
			break
		}

		delay := c.retryBaseDelay * time.Duration(math.Pow(2, float64(attempt)))
		time.Sleep(delay)
	}

	if lastErr != nil {
		return nil, lastErr
	}

	return lastResult, nil
}

// SendWithError executes a Command and returns a typed error on non-2xx responses.
func (c *Client) SendWithError(cmd *Command) (*CommandResult, error) {
	result, err := c.Send(cmd)
	if err != nil {
		return nil, err
	}

	if !result.Success {
		message := ""
		if bodyMap, ok := result.Body.(map[string]interface{}); ok {
			if msg, ok := bodyMap["message"].(string); ok {
				message = msg
			}
		}
		return result, NewErrorFromStatus(result.StatusCode, message, result.Body)
	}

	return result, nil
}
