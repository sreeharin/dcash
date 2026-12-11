package node

import (
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/sreeharin/dcash/internal/cache"
)

// startServer starts the cache store, and the server
func startServer(t *testing.T) (*cache.Cache, net.Addr) {
	t.Helper()

	cache := cache.New()
	defer cache.Close()

	l := Start(cache)

	t.Cleanup(func() {
		l.Close()
	})

	return cache, l.Addr()
}

func connect(t *testing.T, addr net.Addr) net.Conn {
	t.Helper()

	conn, err := net.Dial("tcp", addr.String())
	if err != nil {
		t.Fatal(err)
	}

	return conn
}

// receive is used to receive data from server
func receive(t *testing.T, conn net.Conn) ([]byte, error) {
	t.Helper()

	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		return nil, err
	}

	return buffer[:n], nil
}

// send is used to send data to server
func send(t *testing.T, conn net.Conn, data []byte) error {
	t.Helper()

	_, err := conn.Write(data)
	if err != nil {
		return err
	}

	return nil
}

func TestSETCmd(t *testing.T) {
	cache, addr := startServer(t)

	// Connect to server
	conn := connect(t, addr)

	// Send SET key value
	err := send(t, conn, []byte("SET name \"John Doe\"\n"))
	if err != nil {
		t.Fatal(err)
	}

	buffer, err := receive(t, conn)
	if err != nil {
		t.Fatal("Error while reading from server. ", err)
	}

	expectedReply := "OK\n"
	if string(buffer) != expectedReply {
		t.Errorf("Unexpected reply from server. Expected: %q, Got: %q", expectedReply, buffer)
	}

	if !cache.Exists("name") {
		t.Error("SET operation failed to store key.")
	}

	value, err := cache.Get("name")
	if err != nil {
		t.Fatal("Failed to retrieve saved value.", err)
	}
	if string(value) != "John Doe" {
		t.Errorf("Unexpected saved value. Expected: %q, Got: %q", "John Doe", value)
	}
}

func TestSETWithTTL(t *testing.T) {
	cache, addr := startServer(t)
	conn := connect(t, addr)

	if err := send(t, conn, []byte("SET user:1001 \"Anjooran\" EX 1\n")); err != nil {
		t.Fatal(err)
	}

	buffer, err := receive(t, conn)
	if err != nil {
		t.Fatal("Error while reading from server.", err)
	}
	if string(buffer) != "OK\n" {
		t.Errorf("Unexpected reply from server. Expected: %q, Got: %q", "OK\n", buffer)
	}

	if !cache.Exists("user:1001") {
		t.Error("SET operation failed to retain key.")
	}

	time.Sleep(1 * time.Second)
	if cache.Exists("user:1001") {
		t.Error("SET operation failed to expire key after T + 1 sec.")
	}
}

func TestGetCmd(t *testing.T) {
	cache, addr := startServer(t)

	KEY := "location"
	VAL := "Vice city"

	cache.Set(KEY, []byte(VAL), 0)

	conn := connect(t, addr)

	// send GET cmd
	_, err := fmt.Fprintf(conn, "GET %s\n", KEY)
	if err != nil {
		t.Error("Failed to send GET cmd to server. ", err)
	}

	buffer, err := receive(t, conn)
	if err != nil {
		t.Error("Failed to get reply from server. ", err)
	}

	if string(buffer) != VAL+"\n" {
		t.Errorf("Unexpected reply from server. Expected: %q, Got: %q", VAL+"\n", string(buffer))
	}
}

func TestDeleteCmd(t *testing.T) {
	cache, addr := startServer(t)

	KEY := "location"
	VAL := "Vice city"

	cache.Set(KEY, []byte(VAL), 0)

	conn := connect(t, addr)

	_, err := fmt.Fprintf(conn, "DEL %s\n", KEY)
	if err != nil {
		t.Fatal(err)
	}

	_, err = receive(t, conn)
	if err != nil {
		t.Fatal("Error while receiving data. ", err.Error())
	}

	if cache.Exists(KEY) {
		t.Error("Deletion failed, key still exists.")
	}
}

func TestExistsCmd(t *testing.T) {
	cache, addr := startServer(t)
	cache.Set("user:100", []byte("John"), 0)

	conn := connect(t, addr)

	// check for user:100
	// should return TRUE
	if err := send(t, conn, []byte("EXISTS user:100\n")); err != nil {
		t.Fatal(err)
	}

	buffer, err := receive(t, conn)
	if err != nil {
		t.Fatal("Error while receiving data from server.", err)
	}

	expected := "TRUE\n"
	if string(buffer) != expected {
		t.Errorf("Unexpected value for 'EXISTS user:100'. Expected: %q, Got: %q", expected, string(buffer))
	}

	// check for user:200
	// should return FALSE

	if err := send(t, conn, []byte("EXISTS user:200\n")); err != nil {
		t.Fatal(err)
	}

	buffer, err = receive(t, conn)
	if err != nil {
		t.Fatal("Error while receiving data from server. ", err)
	}

	expected = "FALSE\n"
	if string(buffer) != expected {
		t.Errorf("Unexpected value for 'EXISTS user:200'. Expected: %q, Got: %q", expected, string(buffer))
	}
}
