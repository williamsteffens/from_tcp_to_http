package headers

import (
	"bytes"
	"fmt"
	"strings"
)

var ErrorMalformedHeader = fmt.Errorf("malformed header")

func isToken(str []byte) bool {
	for _, ch := range str {
		found := false
		if ch >= 'A' && ch <= 'Z' ||
			ch >= 'a' && ch <= 'z' ||
			ch >= '0' && ch <= '9' {
			found = true
		}

		switch ch {
		case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
			found = true
		}

		if !found {
			return false
		}
	}
	return true
}

var rn = []byte("\r\n")

func parseHeader(fieldLine []byte) (string, string, error) {
	headerParts := bytes.SplitN(fieldLine, []byte(":"), 2)
	if len(headerParts) != 2 {
		return "", "", ErrorMalformedHeader
	}

	fieldName := headerParts[0]
	fieldValue := bytes.TrimSpace(headerParts[1])

	// one space is one too many after the field name,
	// so we can just check for the presence of a space
	// at the end of the field name
	if bytes.HasSuffix(fieldName, []byte(" ")) {
		return "", "", ErrorMalformedHeader
	}

	return string(fieldName), string(fieldValue), nil
}

type Headers struct {
	headers map[string]string
}

func NewHeaders() *Headers {
	return &Headers{
		headers: map[string]string{},
	}
}

func (h *Headers) ForEach(cb func(string, string)) {
	for k, v := range h.headers {
		cb(k, v)
	}
}

func (h *Headers) Get(name string) (string, bool) {
	val, ok := h.headers[strings.ToLower(name)]
	return val, ok
}

func (h *Headers) Replace(name, value string) {
	name = strings.ToLower(name)
	h.headers[name] = value
}

func (h *Headers) Delete(name string) {
	name = strings.ToLower(name)
	delete(h.headers, name)
}

func (h *Headers) Set(name, value string) {
	name = strings.ToLower(name)
	
	if existingValue, ok := h.headers[name]; ok {
		h.headers[name] = existingValue + ", " + value
	} else {
		h.headers[name] = value
	}
}

func (h *Headers) Parse(data []byte) (int, bool, error) {
	readOffset := 0
	done := false

	for {
		idx := bytes.Index(data[readOffset:], rn)
		if idx == -1 {
			break
		}

		// EMPTY HEADER
		if idx == 0 {
			done = true
			readOffset += len(rn)
			break
		}

		fieldName, fieldValue, err := parseHeader(data[readOffset : readOffset+idx])
		if err != nil {
			return 0, false, err
		}

		if !isToken([]byte(fieldName)) {
			return 0, false, ErrorMalformedHeader
		}

		readOffset += idx + len(rn)
		h.Replace(fieldName, fieldValue)
	}

	return readOffset, done, nil
}
