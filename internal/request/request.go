package request

import (
	"fmt"
	"io"
	"strings"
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

func parseRequestLine(requestUnparsed string) (*RequestLine, string, error) {

	idx := strings.Index(requestUnparsed, DELIM)
	if idx == -1 {
		return nil, "", MALFORMED_REQ
	}
	reqLine := requestUnparsed[:idx]
	rest := requestUnparsed[idx+len(DELIM):]
	reqLineItems := strings.Split(reqLine, " ")

	if len(reqLineItems) != 3 {
		return nil, "", MALFORMED_REQ
	}

	// some more validation should be done here but why bother for a pet project 😝

	return &RequestLine{Method: reqLineItems[0], RequestTarget: reqLineItems[1], HttpVersion: strings.Split(reqLineItems[2], "/")[1]}, rest, nil

}

func RequestFromReader(r io.Reader) (*Request, error) {
	reqUnparsed, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	reqLine, _, err := parseRequestLine(string(reqUnparsed))
	if err != nil {
		return nil, err
	}
	req := Request{
		RequestLine: *reqLine,
	}
	return &req, nil

}
