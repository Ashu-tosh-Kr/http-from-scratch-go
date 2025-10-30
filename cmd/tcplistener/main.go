package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
)

func getLinesChannel(file io.ReadCloser) <-chan string {

	c := make(chan string)
	go func() {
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
		close(c)
		file.Close()
	}()
	return c
}

func main() {
	file, err := os.Open("message.txt")
	if err != nil {
		log.Fatal(err.Error())
	}

	for {

		ch := getLinesChannel(file)
		for itm := range ch {
			fmt.Print(itm)
		}
	}
}
