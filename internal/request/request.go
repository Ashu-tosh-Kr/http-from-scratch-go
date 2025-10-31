package request

import (
	"bytes"
	"errors"
	"fmt"
	"httpfromtcp/internal/headers"
	"io"
	"strconv"
)

type parserState int

const (
	Init parserState = iota
	ParseHeaders
	ParseBody
	Done
)

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
	state       parserState
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

var DELIM = "\r\n"
var ErrorMalformedRequest = fmt.Errorf("the request is malformed")

func parseRequestLine(b []byte) (*RequestLine, int, error) {

	idx := bytes.Index(b, []byte(DELIM))
	if idx == -1 {
		return nil, 0, nil
	}
	reqLine := b[:idx]
	n := idx + len(DELIM)
	reqLineItems := bytes.Split(reqLine, []byte(" "))

	if len(reqLineItems) != 3 {
		return nil, 0, ErrorMalformedRequest
	}

	// some more validation should be done here but why bother for a pet project 😝

	return &RequestLine{Method: string(reqLineItems[0]), RequestTarget: string(reqLineItems[1]), HttpVersion: string(bytes.Split(reqLineItems[2], []byte("/"))[1])}, n, nil

}

func (r *Request) parse(data []byte) (int, error) {
	read := 0
	var er error
	switch r.state {
	case Init:
		rl, n, err := parseRequestLine(data[read:])
		if err != nil {
			return 0, err
		}
		notEnoughBytesToFormRL := n == 0
		if notEnoughBytesToFormRL {
			return 0, nil
		}
		r.RequestLine = *rl
		read += n
		r.state = ParseHeaders
		fallthrough
	case ParseHeaders:
		done := false
		for !done {
			n, dn, err := r.Headers.Parse(data[read:])
			if err != nil {
				return 0, err
			}
			read += n
			done = dn
			if done {
				if _, ok := r.Headers["content-length"]; ok {
					r.state = ParseBody
				} else {
					r.state = Done
					return read, nil
				}
			}
			if n == 0 {
				return read, nil
			}
		}
		fallthrough
	case ParseBody:
		r.Body = append(r.Body, data[read:]...)
		read += len(data[read:])
		fmt.Println(r.Headers["content-length"])
		fmt.Println(len(r.Body))
		if _, ok := r.Headers["content-length"]; ok {

			val, err := strconv.Atoi(r.Headers["content-length"])
			if err != nil {
				return read, fmt.Errorf("invalid value of content-length header")
			}
			if len(r.Body) > val {
				return read, fmt.Errorf("body is bigger than the content length specified")
			}
		}

	}
	return read, er
}

func (r *Request) done() bool {
	return r.state == Done
}

func RequestFromReader(r io.Reader) (*Request, error) {
	req := &Request{state: Init, Headers: headers.NewHeaders()}
	buf := make([]byte, 1024)
	bufLen := 0
	for !req.done() {
		n, err := r.Read(buf[bufLen:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				req.state = Done
				break
			}
			return nil, err
		}
		bufLen += n
		read, err := req.parse(buf[:bufLen])
		if err != nil {
			return nil, err
		}
		copy(buf, buf[read:bufLen])
		bufLen -= read

	}
	if _, ok := req.Headers["content-length"]; ok {

		val, err := strconv.Atoi(req.Headers["content-length"])
		if err != nil {
			return nil, fmt.Errorf("invalid value of content-length header")
		}
		if len(req.Body) < val {
			return nil, fmt.Errorf("body is smaller than the content length specified")
		}
	}

	return req, nil

}
