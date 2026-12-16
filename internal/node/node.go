package node

import (
	"log"
	"net"
	"sync"

	"github.com/sreeharin/dcash/internal/cache"
	"github.com/sreeharin/dcash/internal/consistenthash"
	"google.golang.org/grpc"
)

type server struct {
	UnimplementedCommandServiceServer

	cache    *cache.Cache
	hashRing *consistenthash.HashRing
	address  string

	mu sync.Mutex
	peerClients   map[string]*grpc.ClientConn
}

// Start is the entrypoint of node module.
// It runs the server
func Start(c *cache.Cache, hashRing *consistenthash.HashRing, address string) {
	s := &server{
		cache:       c,
		hashRing:    hashRing,
		address:     address,
		peerClients: make(map[string]*grpc.ClientConn),
	}
	s.start()
}

func (s *server) start() {
	if s.hashRing != nil && s.address != "" {
		s.startGRPC()
	}

	l, err := net.Listen("tcp", "0.0.0.0:6368")
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()

	for {
		conn, err := l.Accept()
		if err != nil {
			// TODO: fix logging
			log.Print("Error accepting connection: ", err)
			return
		}

		go handleConn(s, conn)
	}
}

func (s *server) startGRPC() {
	l, err := net.Listen("tcp", "0.0.0.0:6369")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	RegisterCommandServiceServer(grpcServer, s)
	go func() {
		if err := grpcServer.Serve(l); err != nil {
			log.Print("Error serving gRPC requests: ", err)
		}
	}()
}
