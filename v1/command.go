// Copyright (c) Amesio <support@amesio.com>

package amesio

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

var pathParamRe = regexp.MustCompile(`\{([a-zA-Z0-9]+)\}`)

// CommandResult holds the result of an API command execution.
type CommandResult struct {
	// Success indicates whether the response status code is 2xx.
	Success bool

	// StatusCode is the HTTP status code.
	StatusCode int

	// Headers contains the response headers.
	Headers map[string]string

	// Body contains the decoded JSON response body.
	Body interface{}
}

// Command encapsulates an API request with typed input and HTTP transport logic.
type Command struct {
	Path    string
	Method  string
	Headers map[string]string
	Params  map[string]string
	Query   map[string]string
	Body    interface{}
}

// compilePath replaces path parameter placeholders with actual values.
func (c *Command) compilePath() string {
	if c.Params == nil {
		return c.Path
	}

	return pathParamRe.ReplaceAllStringFunc(c.Path, func(match string) string {
		key := match[1 : len(match)-1]
		if val, ok := c.Params[key]; ok {
			// A value is one path segment: `/`, `?` or `#` in it would otherwise
			// change the route, start the query or cut the URL short.
			return url.PathEscape(val)
		}
		return match
	})
}

// needsIdempotencyKey reports whether a retry could apply the command twice and
// the caller has not already named the logical call with an Idempotency-Key.
func (c *Command) needsIdempotencyKey() bool {
	method := strings.ToUpper(c.Method)
	if method != http.MethodPost && method != http.MethodPatch {
		return false
	}

	for k := range c.Headers {
		if strings.EqualFold(k, "Idempotency-Key") {
			return false
		}
	}

	return true
}

// Send executes the command against the API and returns the result.
func (c *Command) Send(endpoint string, defaultHeaders map[string]string, httpClient *http.Client) (*CommandResult, error) {
	compiledPath := c.compilePath()
	fullURL := strings.TrimRight(endpoint, "/") + compiledPath

	if c.Query != nil {
		params := url.Values{}
		for k, v := range c.Query {
			params.Set(k, v)
		}
		fullURL += "?" + params.Encode()
	}

	var bodyReader io.Reader
	if c.Body != nil {
		switch b := c.Body.(type) {
		case []byte:
			bodyReader = bytes.NewReader(b)
		default:
			bodyBytes, err := json.Marshal(c.Body)
			if err != nil {
				return nil, err
			}
			bodyReader = bytes.NewReader(bodyBytes)
		}
	}

	req, err := http.NewRequest(strings.ToUpper(c.Method), fullURL, bodyReader)
	if err != nil {
		return nil, err
	}

	for k, v := range defaultHeaders {
		req.Header.Set(k, v)
	}
	for k, v := range c.Headers {
		req.Header.Set(k, v)
	}

	if c.Body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var decoded interface{}
	if len(respBody) > 0 {
		_ = json.Unmarshal(respBody, &decoded)
	}

	respHeaders := make(map[string]string)
	for k := range resp.Header {
		respHeaders[k] = resp.Header.Get(k)
	}

	success := resp.StatusCode >= 200 && resp.StatusCode < 300

	return &CommandResult{
		Success:    success,
		StatusCode: resp.StatusCode,
		Headers:    respHeaders,
		Body:       decoded,
	}, nil
}
