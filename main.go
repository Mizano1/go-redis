package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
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
		fmt.Println(cmd)
		// TODO: dispatch on cmd[0].
		conn.Write([]byte("+PONG\r\n"))
	}
}

// readCommand reads one RESP array of bulk strings from r,
// e.g. "*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n" -> ["ECHO", "hey"].
func readCommand(r *bufio.Reader) ([]string, error) {
	s, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	idx, err := strconv.Atoi(strings.TrimSpace(s[1:]))
	if err != nil {
		return nil, err
	}

	args := make([]string, 0, idx)
	for i := 0; i < idx; i++ {
		long, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		length, err := strconv.Atoi(strings.TrimSpace(long[1:]))
		if err != nil {
			return nil, err
		}

		// Read by length, not by line: bulk strings may contain \r\n.
		buff := make([]byte, length)
		_, err = io.ReadFull(r, buff)
		if err != nil {
			return nil, err
		}
		args = append(args, string(buff))

		// Discard the CRLF that terminates the bulk string.
		_, err = r.ReadString('\n')
		if err != nil {
			return nil, err
		}
	}
	return args, nil
}
