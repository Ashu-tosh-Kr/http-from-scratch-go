package request

import (
	"bytes"
	"fmt"
	"io"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

var DELIM = "\r\n"
var MALFORMED_REQ = fmt.Errorf("The Request is malformed")

func parseRequestLine(b []byte) (*RequestLine, int, error) {

	idx := bytes.Index(b, []byte(DELIM))
	if idx == -1 {
		return nil, 0, nil
	}
	reqLine := b[:idx]
	n := idx + len(DELIM)
	reqLineItems := bytes.Split(reqLine, []byte(" "))

	if len(reqLineItems) != 3 {
		return nil, n, MALFORMED_REQ
	}

	// some more validation should be done here but why bother for a pet project 😝

	return &RequestLine{Method: string(reqLineItems[0]), RequestTarget: string(reqLineItems[1]), HttpVersion: string(bytes.Split(reqLineItems[2], []byte("/"))[1])}, n, nil

}

func RequestFromReader(r io.Reader) (*Request, error) {
	reqUnparsed, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	reqLine, _, err := parseRequestLine(reqUnparsed)
	if err != nil {
		return nil, err
	}
	req := Request{
		RequestLine: *reqLine,
	}
	return &req, nil

}
