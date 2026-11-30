package mistral

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/fredrir/mistral-cli/internal/core"
)

// Error is an error response returned by the Mistral API. Every non-2xx
// response becomes an *Error; a 401 additionally unwraps to
// core.ErrInvalidAPIKey.
type Error struct {
	// StatusCode is the HTTP status code of the response.
	StatusCode int
	// Code is the API error code. Numeric codes are stringified.
	Code string
	// Type is the API error type, for example "invalid_request_error".
	Type string
	// Message is the human readable API message. For 422 responses it is built
	// from the validation details.
	Message string
	// RetryAfter is the delay requested by the Retry-After header, or zero when
	// the API sent none.
	RetryAfter time.Duration
}

// Error implements error.
func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString("mistral api: ")
	b.WriteString(strconv.Itoa(e.StatusCode))
	if text := http.StatusText(e.StatusCode); text != "" {
		b.WriteByte(' ')
		b.WriteString(text)
	}
	b.WriteString(": ")
	if e.Message != "" {
		b.WriteString(e.Message)
	} else {
		b.WriteString("request failed")
	}

	var hints []string
	if e.Type != "" {
		hints = append(hints, "type "+e.Type)
	}
	if e.Code != "" {
		hints = append(hints, "code "+e.Code)
	}
	if e.StatusCode == http.StatusUnauthorized {
		hints = append(hints, core.ErrInvalidAPIKey.Error())
	}
	switch {
	case e.RetryAfter > 0:
		hints = append(hints, "retry after "+e.RetryAfter.String())
	case e.StatusCode == http.StatusTooManyRequests:
		hints = append(hints, "retry later")
	}
	if len(hints) > 0 {
		b.WriteString(" (")
		b.WriteString(strings.Join(hints, ", "))
		b.WriteByte(')')
	}
	return b.String()
}

// Unwrap exposes the sentinel errors callers can test with errors.Is.
func (e *Error) Unwrap() error {
	if e.StatusCode == http.StatusUnauthorized {
		return core.ErrInvalidAPIKey
	}
	return nil
}

// newAPIError decodes a non-2xx response body and headers into an Error.
func newAPIError(resp *http.Response, body []byte) *Error {
	apiErr := &Error{StatusCode: resp.StatusCode}

	var payload struct {
		Message string          `json:"message"`
		Type    string          `json:"type"`
		Code    json.RawMessage `json:"code"`
		Detail  json.RawMessage `json:"detail"`
	}
	if json.Unmarshal(body, &payload) == nil {
		apiErr.Type = payload.Type
		apiErr.Code = scalarText(payload.Code)
		apiErr.Message = strings.TrimSpace(payload.Message)
		if detail := detailMessage(payload.Detail); detail != "" {
			switch {
			case apiErr.Message == "":
				apiErr.Message = detail
			case !strings.Contains(apiErr.Message, detail):
				apiErr.Message += ": " + detail
			}
		}
	}
	if apiErr.Message == "" && apiErr.Type == "" && apiErr.Code == "" {
		apiErr.Message = bodySnippet(body)
	}
	apiErr.RetryAfter = retryAfter(resp.Header)
	return apiErr
}

// scalarText renders a JSON string or number as a plain string.
func scalarText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	var number json.Number
	if json.Unmarshal(raw, &number) == nil {
		return number.String()
	}
	return ""
}

// detailMessage turns the 422 "detail" field into one readable sentence.
func detailMessage(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return strings.TrimSpace(text)
	}

	var entries []json.RawMessage
	if json.Unmarshal(raw, &entries) != nil {
		return ""
	}
	parts := make([]string, 0, len(entries))
	for _, entry := range entries {
		if msg := detailEntry(entry); msg != "" {
			parts = append(parts, msg)
		}
	}
	return strings.Join(parts, "; ")
}

// detailEntry renders one validation error as "field.path: message".
func detailEntry(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return strings.TrimSpace(text)
	}

	var entry struct {
		Loc  []json.RawMessage `json:"loc"`
		Msg  string            `json:"msg"`
		Type string            `json:"type"`
	}
	if json.Unmarshal(raw, &entry) != nil {
		return ""
	}
	msg := strings.TrimSpace(entry.Msg)
	if msg == "" {
		msg = entry.Type
	}
	if msg == "" {
		return ""
	}
	loc := make([]string, 0, len(entry.Loc))
	for _, part := range entry.Loc {
		if s := scalarText(part); s != "" {
			loc = append(loc, s)
		}
	}
	if len(loc) == 0 {
		return msg
	}
	return strings.Join(loc, ".") + ": " + msg
}

// bodySnippet keeps a short, valid UTF-8 excerpt of a non-JSON error body, for
// example an HTML page produced by a proxy.
func bodySnippet(body []byte) string {
	text := strings.TrimSpace(string(body))
	if text == "" {
		return ""
	}
	const max = 200
	if len(text) > max {
		text = strings.ToValidUTF8(text[:max], "") + "..."
	}
	return text
}

// retryAfter parses the Retry-After header in either of its forms.
func retryAfter(header http.Header) time.Duration {
	value := strings.TrimSpace(header.Get("Retry-After"))
	if value == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(value); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	if when, err := http.ParseTime(value); err == nil {
		if delay := time.Until(when); delay > 0 {
			return delay.Round(time.Second)
		}
	}
	return 0
}
