package main

import (
	"fmt"
	"log"
	"net"
)

func main() {
	l, err := net.Listen("tcp", ":6379")

	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
	conn, err := l.Accept()
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	buff := make([]byte, 1024)
	b, err := conn.Read(buff)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(buff[:b])
	conn.Write([]byte("+PONG\r\n"))

}
