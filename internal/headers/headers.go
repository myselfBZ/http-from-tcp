package headers

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)


var ErrMalformedHeaders = errors.New("Malformed headers: ")

var (
	Sep = []byte("\r\n")
	HeaderEnd = []byte("\r\n\r\n")
	WhiteSpace = []byte(" ")

)

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

func (h Headers) isASCII(b rune) bool {
    return 32 < b && b < 127
}

func (h Headers) isToken(str string) bool {
    for _, s := range str {
        if !h.isASCII(s) {
            return false
        }
    }
    return true
}

func (h Headers) parseHeader(b []byte) (string, string, error) {
	parts := bytes.SplitN(b, []byte(":"), 2)
	if len(parts) != 2 {
		return "", "", errors.Join(
			ErrMalformedHeaders,
			fmt.Errorf("No colon in %s", string(b)),
		)
	}

	name := bytes.TrimPrefix(parts[0], []byte(" "))
	value := bytes.TrimSpace(parts[1])
	if bytes.HasSuffix(name, []byte(" ")) {
		return "", "", errors.Join(
			ErrMalformedHeaders,
			fmt.Errorf("No spaces allowed between field-name and colo: %s", string(name)),
		)
	}

	if !h.isToken(string(name)) || !h.isToken(string(value)) {
		return "", "", errors.Join(
			ErrMalformedHeaders,
			fmt.Errorf("Non-ASCII characters aren't allowed: %s:%s", string(name), string(value)),
		)
	}

	return string(name), string(value), nil
}

func (h Headers) Set(key, val string) {
	existingValue := h.Get(key)

	if existingValue != "" {
		val = existingValue+","+val
	}

	h[strings.ToLower(key)] = val
}

func (h Headers) Get(key string) string {
	return h[strings.ToLower(key)]
}

func (h Headers) Parse(data []byte) (int,  bool, error) {
	read := 0
	done := false
	for {
		idx := bytes.Index(data[read:], Sep)

		if idx < 0 {
			break
		}

		if idx == 0 {
			done = true
			read += len(Sep)
			break
		}

		headerBytes := data[read:read+idx]
		key, val, err := h.parseHeader(headerBytes)

		if err != nil {
			return 0, false, err
		}
		h.Set(key, val)

		read += idx + len(Sep)
	}

	return read, done, nil
}
