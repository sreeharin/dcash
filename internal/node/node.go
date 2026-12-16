package node

import (
	"bufio"
	"bytes"
	"errors"
	"log"
	"net"
	"strconv"
	"time"

	"github.com/sreeharin/dcash/internal/cache"
	"github.com/sreeharin/dcash/internal/consistenthash"
)

type server struct {
	cache    *cache.Cache
	hashRing *consistenthash.HashRing
}

// Start is the entrypoint of node module.
// It runs the server
func Start(c *cache.Cache, hashRing *consistenthash.HashRing) {
	s := &server{cache: c, hashRing: hashRing}
	s.start()
}

func (s *server) start() {
	l, err := net.Listen("tcp", "0.0.0.0:6368")
	if err != nil {
		log.Fatal(err)
	}

	for {
		defer l.Close()
		for {
			conn, err := l.Accept()
			if err != nil {
				// TODO: fix logging
				log.Print("Error accepting connection: ", err)
				return
			}

			go handleConn(s.cache, conn)
		}
	}
}

// handleConn is used to handle the commands send by the client
func handleConn(c *cache.Cache, conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	for {
		if err := conn.SetDeadline(time.Now().Add(1 * time.Second)); err != nil {
			// TODO: log
			return
		}

		buffer, err := reader.ReadBytes('\n')
		if err != nil {
			log.Print("Error reading from connection: ", err)
			return
		}

		buffer = bytes.TrimRight(buffer, "\r\n")

		command, input, found := bytes.Cut(buffer, []byte(" "))
		if !found {
			log.Print("Invalid command format.")
			return
		}

		switch string(command) {
		case "SET":
			if err := handleSET(c, input); err != nil {
				if _, werr := conn.Write([]byte("Error while storing data. " + err.Error() + "\n")); werr != nil {
					return
				}
				return
			}
			if _, werr := conn.Write([]byte("OK\n")); werr != nil {
				return
			}
		case "GET":
			val, err := handleGET(c, input)
			if err != nil {
				if _, werr := conn.Write([]byte("Error while retrieving data. " + err.Error() + "\n")); werr != nil {
					return
				}
				return
			}

			out := make([]byte, len(val)+1)
			copy(out, val)
			out[len(val)] = '\n'

			if _, werr := conn.Write(out); werr != nil {
				return
			}
		case "DEL":
			if err := handleDELETE(c, input); err != nil {
				if _, werr := conn.Write([]byte("Error while deleting data. " + err.Error() + "\n")); werr != nil {
					return
				}
				return
			}
			if _, werr := conn.Write([]byte("OK\n")); werr != nil {
				return
			}
		case "EXISTS":
			val, err := handleEXISTS(c, input)
			if err != nil {
				if _, werr := conn.Write([]byte("Error while checking key exists. " + err.Error() + "\n")); werr != nil {
					return
				}
				return
			}

			out := make([]byte, len(val)+1)
			copy(out, val)
			out[len(val)] = '\n'

			if _, werr := conn.Write(out); werr != nil {
				return
			}
		default:
			log.Printf("Handling unsupported command with input: %s", string(input))
			if _, werr := conn.Write([]byte("Error: Unsupported Command.\n")); werr != nil {
				return
			}
		}
	}
}

// handleSET handles the 'SET' command
// it adds an entry to the cache
func handleSET(c *cache.Cache, input []byte) error {
	log.Printf("Handling SET command with input: %s", string(input))
	key, value, exists := bytes.Cut(input, []byte(" "))

	if !exists {
		return errors.New("Corrupted data sent by client.")
	}

	expiresAt := int64(0)
	value, ttl, hasTTL := bytes.Cut(value, []byte(" EX "))
	if hasTTL {
		seconds, err := strconv.ParseInt(string(ttl), 10, 64)
		if err != nil || seconds < 0 {
			return errors.New("Corrupted data sent by client.")
		}
		if seconds > 0 {
			expiresAt = time.Now().UnixNano() + (seconds * time.Second.Nanoseconds())
		}
	}
	value = bytes.TrimSpace(value)
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		value = value[1 : len(value)-1]
	}

	c.Set(string(key), value, expiresAt)

	return nil
}

func handleGET(c *cache.Cache, input []byte) ([]byte, error) {
	log.Printf("Handling GET command with input: %s", string(input))
	// TODO: sanitize, validate key
	key := string(input)

	return c.Get(key)
}

func handleDELETE(c *cache.Cache, input []byte) error {
	log.Printf("Handling DELETE command with input: %s", string(input))
	// TODO: sanitize, validate key
	key := string(input)

	return c.Delete(key)
}

func handleEXISTS(c *cache.Cache, input []byte) ([]byte, error) {
	log.Printf("Handling EXISTS command with input: %s", string(input))
	// TODO: sanitize, validate input
	key := string(input)

	if c.Exists(key) {
		return []byte("TRUE"), nil
	}

	return []byte("FALSE"), nil
}
