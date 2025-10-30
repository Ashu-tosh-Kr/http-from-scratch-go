package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

func main() {
	file, err := os.Open("message.txt")
	if err != nil {
		log.Fatal(err.Error())
	}
	defer file.Close()
	data := make([]byte, 8)
	acc := ""
	for {
		n, err := file.Read(data)
		if err != nil {
			break
		}
		data = data[:n]
		idx := bytes.IndexByte(data, byte('\n'))
		if idx != -1 {
			acc = acc + string(data[:idx])
			fmt.Println(acc)

			acc = string(data[idx+1:])

		} else {
			acc = acc + string(data)
		}
	}
	fmt.Println(acc)
}
