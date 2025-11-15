package main

import (
	"fmt"
	"net"

	"github.com/myselfBZ/tcp-http/internal/request"
)

func main() {
	ln, err := net.Listen("tcp", ":42069")

	if err != nil {
		panic(err)
	}

	fmt.Println("Listener started...")
	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("error accepting connection")
			continue
		}

		r, err := request.RequestFromReader(conn)
		if err != nil {
			panic(err)
		}

		fmt.Printf("Request line:\n")
		fmt.Printf(" -Method: %s\n", r.RequestLine.Method)
		fmt.Printf(" -Target: %s\n", r.RequestLine.RequestTarget)
		fmt.Printf(" -Version: %s\n", r.RequestLine.HttpVersion)
		fmt.Printf("Headers:\n")

		for k, v := range r.Headers {
			fmt.Printf(" -%s: %s\n", k, v)
		}

		fmt.Printf("Body:\n")
		fmt.Println("   ", string(r.Body))
	}
}
