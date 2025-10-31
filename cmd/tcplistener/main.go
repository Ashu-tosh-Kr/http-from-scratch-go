package main

import (
	"bytes"
	"fmt"
	"httpfromtcp/internal/request"
	"io"
	"log"
	"net"
)

func getLinesChannel(file io.ReadCloser) <-chan string {

	c := make(chan string, 1)
	go func() {
		defer close(c)
		defer file.Close()
		acc := ""
		data := make([]byte, 8)
		for {
			n, err := file.Read(data)
			if err != nil {
				break
			}
			data = data[:n]
			idx := bytes.IndexByte(data, byte('\n'))
			if idx != -1 {
				acc = acc + string(data[:idx])
				c <- acc

				acc = string(data[idx+1:])

			} else {
				acc = acc + string(data)
			}
		}
		c <- acc
	}()
	return c
}

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal(err.Error())
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		req, err := request.RequestFromReader(conn)
		if err != nil {
			fmt.Println(err.Error())
		}
		fmt.Printf("Request Line:\n - Method: %s\n - Target: %s\n - Version: %s\n", req.RequestLine.Method, req.RequestLine.RequestTarget, req.RequestLine.HttpVersion)
		fmt.Println("Headers:")
		for key, val := range req.Headers {
			fmt.Printf("- %s: %s\n", key, val)
		}
		fmt.Println("Body:")
		fmt.Println(string(req.Body))
	}
}
