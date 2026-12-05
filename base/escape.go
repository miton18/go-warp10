package base

import (
	"net/url"
	"strings"
)

const hexDigits = "0123456789ABCDEF"

// escapeName percent-encodes a class name, label or attribute key or value for
// the GTS input format. Warp 10 splits these on ' ', ',', '=', '{' and '}' and
// URL-decodes them, so those bytes, '%', control bytes and non-ASCII bytes
// are encoded.
func escapeName(s string) string {
	return percentEncode(s, func(c byte) bool {
		return c <= ' ' || c >= 0x7f || c == '%' || c == ',' || c == '=' || c == '{' || c == '}'
	})
}

// escapeString percent-encodes a STRING value, written between single quotes.
// '%', quotes and control bytes (a newline would end the line) are encoded,
// and non-ASCII bytes too: Warp 10 decodes raw UTF-8 in a string value as
// Latin-1 ('café' comes back as 'cafÃ©'), only 'caf%C3%A9' round-trips.
func escapeString(s string) string {
	return percentEncode(s, func(c byte) bool {
		return c < ' ' || c >= 0x7f || c == '%' || c == '\''
	})
}

func percentEncode(s string, mustEncode func(byte) bool) string {
	n := 0
	for i := 0; i < len(s); i++ {
		if mustEncode(s[i]) {
			n++
		}
	}

	if n == 0 {
		return s
	}

	var b strings.Builder

	b.Grow(len(s) + 2*n)

	for i := 0; i < len(s); i++ {
		c := s[i]
		if mustEncode(c) {
			b.WriteByte('%')
			b.WriteByte(hexDigits[c>>4])
			b.WriteByte(hexDigits[c&0x0f])

			continue
		}

		b.WriteByte(c)
	}

	return b.String()
}

// unescape decodes a percent-encoded name or value as Warp 10 writes them.
// Unlike query strings, '+' stays a plus sign.
func unescape(s string) (string, error) {
	if !strings.Contains(s, "%") {
		return s, nil
	}

	return url.PathUnescape(s)
}
