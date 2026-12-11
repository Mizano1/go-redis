package main

import (
	"fmt"
)

type handler func(args []string) string

func echo(args []string) string {
	if len(args) < 2 {

		return "-ERR wrong number of arguments for 'echo' command\r\n"

	}
	return fmt.Sprintf("$%d\r\n%s\r\n", len(args[1]), args[1])
}
func ping(arg []string) string {
	return "+PONG\r\n"
}

var commands = map[string]handler{
	"ECHO": echo,
	"PING": ping,
}
