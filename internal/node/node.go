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
)

// Start is the entrypoint of node module.
// It runs the server
func Start(c *cache.Cache) net.Listener {
	l, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				// TODO: fix logging
				// log.Print(err)
				return
			}

			go handleConn(c, conn)
		}
	}()

	return l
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
			// log.Print(err)
			return
		}

		buffer = bytes.TrimRight(buffer, "\r\n")

		command, input, found := bytes.Cut(buffer, []byte(" "))
		if !found {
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
			// TODO: log
			if _, werr := conn.Write([]byte("Error: Unsupported Command.\n")); werr != nil {
				return
			}
		}
	}
}

// handleSET handles the 'SET' command
// it adds an entry to the cache
func handleSET(c *cache.Cache, input []byte) error {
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
	// TODO: sanitize key
	key := string(input)

	return c.Get(key)
}

func handleDELETE(c *cache.Cache, input []byte) error {
	// TODO: sanitize key
	key := string(input)

	return c.Delete(key)
}

func handleEXISTS(c *cache.Cache, input []byte) ([]byte, error) {
	// TODO: sanitize input
	key := string(input)

	if c.Exists(key) {
		return []byte("TRUE"), nil
	}

	return []byte("FALSE"), nil
}
