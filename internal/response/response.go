package response

import (
	"fmt"
	"httpfromtcp/internal/headers"
	"io"
	"strconv"
)

type StatusCode int

const (
	Status200 StatusCode = 200
	Status400 StatusCode = 400
	Status500 StatusCode = 500
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	statusLine := ""
	switch statusCode {
	case Status200:
		statusLine = "HTTP/1.1 200 OK\r\n"
	case Status400:
		statusLine = "HTTP/1.1 404 Not Found\r\n"
	case Status500:
		statusLine = "HTTP/1.1 500 Internal Server Error\r\n"
	default:
		statusLine = fmt.Sprintf("HTTP/1.1 %d\r\n", statusCode)
	}
	_, err := w.Write([]byte(statusLine))
	if err != nil {
		return err
	}
	return nil
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	hdrs := headers.NewHeaders()
	hdrs["content-length"] = strconv.Itoa(contentLen)
	hdrs["connection"] = "close"
	hdrs["content-type"] = "text/plain"
	return hdrs
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {

	for k, v := range headers {
		_, err := w.Write([]byte(fmt.Sprintf("%s: %s\r\n", k, v)))
		if err != nil {
			return err
		}
	}
	w.Write([]byte("\r\n"))
	return nil
}
