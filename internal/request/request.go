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

func parseRequestLine(requestUnparsed string) (*RequestLine, error) {

	reqLine := strings.Split(requestUnparsed, DELIM)[0]
	reqLineItems := strings.Split(reqLine, " ")

	if len(reqLineItems) != 3 {
		return nil, MALFORMED_REQ
	}
	return &RequestLine{Method: reqLineItems[0], RequestTarget: reqLineItems[1], HttpVersion: reqLineItems[2]}, nil

}

func RequestFromReader(r io.Reader) (*Request, error) {
	reqUnparsed, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	reqLine, err := parseRequestLine(string(reqUnparsed))
	if err != nil {
		return nil, err
	}
	req := Request{
		RequestLine: *reqLine,
	}
	return &req, nil

}
