package main

import (
	"fmt"
	"sync"
)

// bulkString encodes s as a RESP bulk string: $<len>\r\n<data>\r\n
func bulkString(s string) string {
	return fmt.Sprintf("$%d\r\n%s\r\n", len(s), s)
}

// handler takes a parsed command (name first, then its arguments)
// and returns the RESP-encoded reply.
type handler func(args []string) string

// cmdEcho replies with its argument as a bulk string.
func cmdEcho(args []string) string {
	if len(args) < 2 {
		return "-ERR wrong number of arguments for 'echo' command\r\n"
	}
	return bulkString(args[1])
}

// cmdPing replies +PONG.
func cmdPing(args []string) string {
	return "+PONG\r\n"
}

// cmdSet stores a key/value pair and replies +OK.
func cmdSet(args []string) string {
	if len(args) < 3 {
		return "-ERR wrong number of arguments for 'set' command\r\n"
	}
	db.Set(args[1], args[2])
	return "+OK\r\n"
}

// cmdGet replies with the key's value, or a RESP null ($-1) if it is missing.
func cmdGet(args []string) string {
	if len(args) < 2 {
		return "-ERR wrong number of arguments for 'get' command\r\n"
	}
	v, ok := db.Get(args[1])
	if !ok {
		return "$-1\r\n"
	}
	return bulkString(v)
}

// commands maps an upper-case command name to its handler.
var commands = map[string]handler{
	"ECHO": cmdEcho,
	"PING": cmdPing,
	"SET":  cmdSet,
	"GET":  cmdGet,
}

// ---- Store ----

// Store is an in-memory key/value store that is safe for concurrent use.
// All access goes through its methods, which hold mu.
type Store struct {
	data map[string]string
	mu   sync.RWMutex
}

// NewStore returns an empty, ready-to-use Store.
func NewStore() *Store {
	return &Store{data: map[string]string{}}
}

// db is the server's shared store, used by every client goroutine.
var db = NewStore()

// Set stores value under key. It takes the exclusive (write) lock.
func (s *Store) Set(key string, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
}

// Get returns the value for key and whether it exists.
// It takes the shared (read) lock, so many Gets can run at once.
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	return v, ok
}
