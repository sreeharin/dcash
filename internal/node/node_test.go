package node

import (
	"fmt"
	"net"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/sreeharin/dcash/internal/cache"
	"github.com/sreeharin/dcash/internal/consistenthash"
	"google.golang.org/grpc"
)

// startServer starts the cache store
func startServer(t *testing.T) (*cache.Cache, net.Conn) {
	t.Helper()

	cache := cache.New()
	c1, c2 := net.Pipe()

	t.Cleanup(func() {
		cache.Close()
		c1.Close()
		c2.Close()
	})

	go handleConn(&server{cache: cache}, c1)

	return cache, c2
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
	cache, conn := startServer(t)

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
	synctest.Test(t, func(t *testing.T) {
		cache, conn := startServer(t)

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
	})

}

func TestGetCmd(t *testing.T) {
	cache, conn := startServer(t)

	KEY := "location"
	VAL := "Vice city"

	cache.Set(KEY, []byte(VAL), 0)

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
	cache, conn := startServer(t)

	KEY := "location"
	VAL := "Vice city"

	cache.Set(KEY, []byte(VAL), 0)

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
	cache, conn := startServer(t)
	cache.Set("user:100", []byte("John"), 0)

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

func TestCommandsRouteToOwner(t *testing.T) {
	localCache := cache.New()
	t.Cleanup(localCache.Close)
	ownerCache := cache.New()
	t.Cleanup(ownerCache.Close)

	ownerAddress := startPeerServer(t, ownerCache)
	ring := consistenthash.NewHashRing(10)
	ring.Add(ownerAddress)
	s := &server{
		cache:       localCache,
		hashRing:    ring,
		address:     "local-node",
		peerClients: make(map[string]*grpc.ClientConn),
	}
	conn := startConnServer(t, s)

	const key = "routed-key"
	for _, test := range []struct {
		command string
		want    string
	}{
		{command: "SET " + key + ` "some value" EX 60`, want: "OK\n"},
		{command: "GET " + key, want: "some value\n"},
		{command: "EXISTS " + key, want: "TRUE\n"},
		{command: "DEL " + key, want: "OK\n"},
		{command: "EXISTS " + key, want: "FALSE\n"},
	} {
		if err := send(t, conn, []byte(test.command+"\n")); err != nil {
			t.Fatal(err)
		}
		got, err := receive(t, conn)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != test.want {
			t.Fatalf("%s: got %q, want %q", test.command, got, test.want)
		}
	}

	if localCache.Exists(key) {
		t.Fatal("routed commands were executed in the receiving node's cache")
	}
}

func TestClusterCommandForLocalOwner(t *testing.T) {
	localCache := cache.New()
	t.Cleanup(localCache.Close)
	const localAddress = "local-node"
	ring := consistenthash.NewHashRing(10)
	ring.Add(localAddress)
	s := &server{
		cache:    localCache,
		hashRing: ring,
		address:  localAddress,
	}

	if output, err := s.executeCommand("SET", []byte("local-key local-value")); err != nil {
		t.Fatal(err)
	} else if string(output) != "OK" {
		t.Fatalf("unexpected SET response: %q", output)
	}
	if got, err := localCache.Get("local-key"); err != nil || string(got) != "local-value" {
		t.Fatalf("SET was not executed locally: value=%q, err=%v", got, err)
	}
}

func TestRemoteOwnerErrorDoesNotFallBackToLocalCache(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ownerAddress := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	localCache := cache.New()
	t.Cleanup(localCache.Close)
	localCache.Set("routed-key", []byte("local value"), 0)
	ring := consistenthash.NewHashRing(10)
	ring.Add(ownerAddress)
	s := &server{
		cache:       localCache,
		hashRing:    ring,
		address:     "local-node",
		peerClients: make(map[string]*grpc.ClientConn),
	}
	conn := startConnServer(t, s)

	if err := send(t, conn, []byte("GET routed-key\n")); err != nil {
		t.Fatal(err)
	}
	got, err := receive(t, conn)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(got), "Error while retrieving data. ") {
		t.Fatalf("expected explicit peer error, got %q", got)
	}
	if string(got) == "local value\n" {
		t.Fatal("request fell back to the receiving node's local cache")
	}
}

func startConnServer(t *testing.T, s *server) net.Conn {
	t.Helper()

	c1, c2 := net.Pipe()
	t.Cleanup(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, conn := range s.peerClients {
			conn.Close()
		}
	})
	t.Cleanup(func() {
		c1.Close()
		c2.Close()
	})
	go handleConn(s, c1)
	return c2
}

func startPeerServer(t *testing.T, c *cache.Cache) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	grpcServer := grpc.NewServer()
	RegisterCommandServiceServer(grpcServer, &server{cache: c})
	go func() {
		if err := grpcServer.Serve(listener); err != nil {
			t.Logf("peer gRPC server stopped: %v", err)
		}
	}()
	t.Cleanup(func() {
		grpcServer.Stop()
	})
	return listener.Addr().String()
}
