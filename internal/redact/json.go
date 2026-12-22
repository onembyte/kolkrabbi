package redact

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"
)

// ErrInvalidJSON is returned when input to ScrubJSON is not a valid JSON object.
var ErrInvalidJSON = errors.New("redact: invalid JSON object")

// ScrubJSON decodes and scrubs every string token inside a JSON object payload,
// replacing matching secrets with process-salted sentinels while preserving
// untouched outer bytes, whitespace, formatting, and non-string types exactly.
// It fails closed on empty, malformed, or non-object JSON.
func ScrubJSON(data []byte) ([]byte, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '{' || trimmed[len(trimmed)-1] != '}' || !json.Valid(trimmed) {
		return nil, ErrInvalidJSON
	}

	var out bytes.Buffer
	last := 0
	for i := 0; i < len(data); i++ {
		if data[i] != '"' {
			continue
		}
		start := i
		plain := true
		for i++; i < len(data) && data[i] != '"'; i++ {
			if data[i] == '\\' {
				plain = false
				i++ // whatever is escaped does not end the string
			}
		}
		if i >= len(data) {
			return nil, ErrInvalidJSON
		}
		// Without an escape the string is its own value, except that
		// encoding/json repairs UTF-8 as it decodes.
		var decoded string
		if value := data[start+1 : i]; plain && utf8.Valid(value) {
			decoded = string(value)
		} else {
			var err error
			if decoded, err = decodeJSONString(data[start : i+1]); err != nil {
				return nil, err
			}
		}
		scrubbed := Scrub(decoded)
		if scrubbed == decoded {
			continue
		}
		replacement, err := json.Marshal(scrubbed)
		if err != nil {
			return nil, fmt.Errorf("redact: marshal scrubbed string: %w", err)
		}
		if out.Cap() == 0 {
			out.Grow(len(data))
		}
		out.Write(data[last:start])
		out.Write(replacement)
		last = i + 1
	}

	if out.Cap() == 0 {
		return bytes.Clone(data), nil
	}
	out.Write(data[last:])
	result := out.Bytes()
	if !json.Valid(result) {
		return nil, ErrInvalidJSON
	}
	return result, nil
}

func decodeJSONString(token []byte) (string, error) {
	var decoded string
	if err := json.Unmarshal(token, &decoded); err != nil {
		return "", fmt.Errorf("redact: unmarshal JSON string: %w", err)
	}
	return decoded, nil
}
