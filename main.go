package main

import (
	"bufio"
	"log"
	"net"
	"strings"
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
			log.Fatal(err) // TODO: log and continue; one failed accept shouldn't stop the server.
		}
		go handle(conn)
	}
}

// handle serves a single client connection until it disconnects.
func handle(conn net.Conn) {
	defer conn.Close()

	// One reader per connection so buffered bytes persist across commands.
	r := bufio.NewReader(conn)
	for {
		cmd, err := readCommand(r)
		if err != nil {
			log.Println(err)
			break
		}
		if len(cmd) == 0 {
			continue
		}

		h, ok := commands[strings.ToUpper(cmd[0])]
		// Bad commands get a RESP error reply; the connection stays open.
		if !ok {
			conn.Write([]byte("-ERR unknown command\r\n"))
			continue
		}
		conn.Write([]byte(h(cmd)))
	}
}
