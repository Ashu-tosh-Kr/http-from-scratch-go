package main

import (
	"bytes"
	"fmt"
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
		ch := getLinesChannel(conn)
		for itm := range ch {
			fmt.Println(itm)
		}
	}
}
