package main

import (
	"fmt"
)

func bulkString(s string) string {
	return fmt.Sprintf("$%d\r\n%s\r\n", len(s), s)
}

type handler func(args []string) string

func echo(args []string) string {
	if len(args) < 2 {

		return "-ERR wrong number of arguments for 'echo' command\r\n"

	}
	return bulkString(args[1])
}
func ping(arg []string) string {
	return "+PONG\r\n"
}

var store = map[string]string{}

func set(args []string) string {
	if len(args) < 3 {
		return "-ERR wrong number of arguments for 'set' command\r\n"
	}
	store[args[1]] = args[2]
	return "+OK\r\n"
}
func get(args []string) string {
	if len(args) < 2 {
		return "-ERR wrong number of arguments for 'get' command\r\n"
	}
	v, ok := store[args[1]]
	if !ok {
		return "$-1\r\n"
	}
	return bulkString(v)

}

var commands = map[string]handler{
	"ECHO": echo,
	"PING": ping,
	"SET":  set,
	"GET":  get,
}
