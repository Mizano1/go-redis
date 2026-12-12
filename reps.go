package main

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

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
	if len(s) < 2 || (s[0] != '$' && s[0] != '*') {
		return 0, errors.New("Invalid RESP header")
	}
	n, err := strconv.Atoi(strings.TrimSpace(s[1:]))
	if err != nil {
		return 0, err
	}
	if n < 0 || n > 512*1024*1024 {
		return 0, errors.New("Invalid Length value")
	}
	return n, nil
}
