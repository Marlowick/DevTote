package convert

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
)

// Base64 encodes text, in the URL-safe alphabet when asked for it, which is
// what a token in a URL or a JWT uses.
func Base64(text string, urlSafe bool) string {
	if urlSafe {
		return base64.URLEncoding.EncodeToString([]byte(text))
	}
	return base64.StdEncoding.EncodeToString([]byte(text))
}

// FromBase64 decodes text, which may be written in either alphabet, and with
// or without its padding: a value copied out of a URL often has none.
func FromBase64(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", nil
	}
	// Padding is optional, in either alphabet.
	text = strings.TrimRight(text, "=")
	enc := base64.RawStdEncoding
	if strings.ContainsAny(text, "-_") {
		enc = base64.RawURLEncoding
	}
	out, err := enc.DecodeString(text)
	if err != nil {
		return "", fmt.Errorf("not base64: %w", err)
	}
	return string(out), nil
}

// URLEncode escapes text so that it can be a query value, and URLDecode
// reads it back.
func URLEncode(text string) string { return url.QueryEscape(text) }

// URLDecode reads a value that was escaped for a URL.
func URLDecode(text string) (string, error) {
	out, err := url.QueryUnescape(text)
	if err != nil {
		return "", fmt.Errorf("not a URL-encoded value: %w", err)
	}
	return out, nil
}
