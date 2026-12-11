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

		switch strings.ToUpper(cmd[0]) {
		case "PING":
			conn.Write([]byte("+PONG\r\n"))
		case "ECHO":
			if len(cmd) < 2 {
				conn.Write([]byte("-ERR wrong number of arguments for 'echo' command\r\n"))
				continue
			}
			fmt.Fprintf(conn, "$%d\r\n%s\r\n", len(cmd[1]), cmd[1])
		default:
			conn.Write([]byte("-ERR unknown command\r\n"))
			continue
		}

	}
}

// readCommand reads one RESP array of bulk strings from r,
// e.g. "*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n" -> ["ECHO", "hey"].
func readCommand(r *bufio.Reader) ([]string, error) {
	n, err := readHeader(r)
	if err != nil {
		return nil, err
	}
	args := make([]string, 0, n)
	for i := 0; i < n; i++ {
		length, err := readHeader(r)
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

func readHeader(r *bufio.Reader) (int, error) {
	s, err := r.ReadString('\n')
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(strings.TrimSpace(s[1:]))
	if err != nil {
		return 0, err
	}
	return n, nil
}
