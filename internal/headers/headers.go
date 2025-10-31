package headers

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
)

type Headers map[string]string

var ErrorInvalidHeader = fmt.Errorf("invalid header")
var DELIM = "\r\n"

func NewHeaders() Headers {
	return Headers{}
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	idx := bytes.Index(data, []byte(DELIM))
	if idx == -1 {
		return 0, false, nil
	}
	if idx == 0 {
		return len(DELIM), true, nil
	}

	n = idx + len(DELIM)

	colIdx := bytes.Index(data, []byte(":"))
	if colIdx == -1 {
		return 0, false, ErrorInvalidHeader
	}
	if colIdx == 0 || data[colIdx-1] == ' ' {
		return 0, false, ErrorInvalidHeader
	}
	data = bytes.TrimSpace(data[:idx])
	headerParts := [][]byte{data[:colIdx], data[colIdx+1:]}

	headerParts[0] = bytes.TrimSpace(headerParts[0])
	headerParts[1] = bytes.TrimSpace(headerParts[1])

	if !isAllowed(headerParts[0]) {
		return 0, false, ErrorInvalidHeader
	}
	key := strings.ToLower(string(headerParts[0]))
	val := string(headerParts[1])
	if value, ok := h[key]; !ok {
		h[key] = val
	} else {
		h[key] = strings.Join([]string{val, value}, ",")
	}

	return n, false, nil
}

func isAllowed(b []byte) bool {
	const specials = "!#$%&'*+-.^_`|~"

	for _, r := range string(b) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune(specials, r) {
			continue
		}
		return false
	}
	return true
}
