package mistral

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/fredrir/dot-docs/internal/core"
)

type Error struct {
	StatusCode int
	Code string
	Type string
	Message string
	RetryAfter time.Duration
}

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

func (e *Error) Unwrap() error {
	if e.StatusCode == http.StatusUnauthorized {
		return core.ErrInvalidAPIKey
	}
	return nil
}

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
