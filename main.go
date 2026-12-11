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
	for {
		conn, err := l.Accept()
		if err != nil {
			log.Fatal(err)
		}

		go handle(conn)

	}

}

func handle(conn net.Conn) {
	defer conn.Close()
	buff := make([]byte, 1024)
	for {
		b, err := conn.Read(buff)
		if err != nil {
			log.Println(err)
			break
		}
		fmt.Printf("%q\n", buff[:b])
		conn.Write([]byte("+PONG\r\n"))
	}

}
