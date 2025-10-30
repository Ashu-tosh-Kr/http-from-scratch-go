package request

import (
	"bufio"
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

func RequestFromReader(r *io.Reader) (*Request, error) {
	reader := bufio.NewReader(*r)
	requestLineUnparsed, err := reader.ReadString(byte('\n'))

	if err != nil {
		return nil, err
	}
	entities := strings.Split(requestLineUnparsed, " ")
	method := entities[1]
	reqTarget := entities[2]
	version := entities[3]
	req := Request{
		RequestLine: RequestLine{Method: method, RequestTarget: reqTarget, HttpVersion: version},
	}
	return &req, nil

}
