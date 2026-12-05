package base

import (
	"errors"
	"io"
	"net/http"
	"strings"
)

// maxErrorBody bounds how much of an error response body ends up in an error.
const maxErrorBody = 4096

const redacted = "<redacted>"

// responseError builds the error returned for a non-200 response: Warp 10's
// error header when set, else the start of the body. The client's tokens are
// removed, since a server or proxy may echo them back and errors usually end
// up in logs.
func (c *Client) responseError(res *http.Response) error {
	msg := res.Header.Get(HeaderErrorMessage)
	if msg == "" {
		body, _ := io.ReadAll(io.LimitReader(res.Body, maxErrorBody))
		msg = strings.TrimSpace(string(body))
	}

	if msg == "" {
		msg = "received status code '" + res.Status + "'"
	}

	return errors.New(c.scrub(msg))
}

// scrub replaces the client's tokens in s.
func (c *Client) scrub(s string) string {
	for _, token := range []string{c.ReadToken, c.WriteToken} {
		if token != "" {
			s = strings.ReplaceAll(s, token, redacted)
		}
	}

	return s
}
