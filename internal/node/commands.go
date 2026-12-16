package node

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"strconv"
	"time"

	"github.com/sreeharin/dcash/internal/cache"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// handleConn is used to handle the commands send by the client
func handleConn(s *server, conn net.Conn) {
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

		if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
			return
		}

		buffer = bytes.TrimRight(buffer, "\r\n")

		command, input, found := bytes.Cut(buffer, []byte(" "))
		if !found {
			log.Print("Invalid command format.")
			return
		}

		output, err := s.executeCommand(string(command), input)
		if err != nil {
			output := []byte(commandErrorPrefix(string(command)) + err.Error() + "\n")
			if _, werr := conn.Write(output); werr != nil {
				return
			}
			return
		}
		response := make([]byte, len(output)+1)
		copy(response, output)
		response[len(output)] = '\n'
		if _, werr := conn.Write(response); werr != nil {
			return
		}
	}
}

func (s *server) Execute(_ context.Context, request *CommandRequest) (*CommandResponse, error) {
	if request == nil {
		return nil, errors.New("nil command request")
	}

	output, err := executeLocalCommand(s.cache, request.Command, request.Input)
	response := &CommandResponse{Output: output}
	if err != nil {
		response.Error = err.Error()
	}
	return response, nil
}

func (s *server) executeCommand(command string, input []byte) ([]byte, error) {
	if s.hashRing == nil {
		return executeLocalCommand(s.cache, command, input)
	}

	key, routeable := commandKey(command, input)
	if !routeable {
		return executeLocalCommand(s.cache, command, input)
	}

	owner := s.hashRing.Get(key)
	if owner == "" || owner == s.address {
		return executeLocalCommand(s.cache, command, input)
	}

	client, err := s.peerClient(owner)
	if err != nil {
		return nil, fmt.Errorf("could not connect to node %q: %w", owner, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 900*time.Millisecond)
	defer cancel()

	response, err := client.Execute(ctx, &CommandRequest{Command: command, Input: input})
	if err != nil {
		return nil, fmt.Errorf("could not execute command on node %q: %w", owner, err)
	}
	if response == nil {
		return nil, errors.New("node returned an empty response")
	}
	if response.Error != "" {
		return nil, errors.New(response.Error)
	}
	return response.Output, nil
}

func (s *server) peerClient(address string) (CommandServiceClient, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.peerClients == nil {
		s.peerClients = make(map[string]*grpc.ClientConn)
	}
	if conn := s.peerClients[address]; conn != nil {
		return NewCommandServiceClient(conn), nil
	}

	target := address
	if _, _, err := net.SplitHostPort(address); err != nil {
		target = net.JoinHostPort(address, "6369")
	}
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	s.peerClients[address] = conn
	return NewCommandServiceClient(conn), nil
}

func commandKey(command string, input []byte) (string, bool) {
	switch command {
	case "SET":
		key, _, found := bytes.Cut(input, []byte(" "))
		return string(key), found
	case "GET", "DEL", "EXISTS":
		return string(input), true
	default:
		return "", false
	}
}

func executeLocalCommand(c *cache.Cache, command string, input []byte) ([]byte, error) {
	switch command {
	case "SET":
		if err := handleSET(c, input); err != nil {
			return nil, err
		}
		return []byte("OK"), nil
	case "GET":
		return handleGET(c, input)
	case "DEL":
		if err := handleDELETE(c, input); err != nil {
			return nil, err
		}
		return []byte("OK"), nil
	case "EXISTS":
		return handleEXISTS(c, input)
	default:
		log.Printf("Handling unsupported command with input: %s", string(input))
		return []byte("Error: Unsupported Command."), nil
	}
}

func commandErrorPrefix(command string) string {
	switch command {
	case "SET":
		return "Error while storing data. "
	case "GET":
		return "Error while retrieving data. "
	case "DEL":
		return "Error while deleting data. "
	case "EXISTS":
		return "Error while checking key exists. "
	default:
		return "Error: "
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
