package server

import (
	"fmt"
	"io"
	"kvstore/aof"
	"kvstore/resp"
	"kvstore/store"
	"log"
	"net"
	"strconv"
	"strings"
	"time"
)

// Server holds the TCP listener and the shared store.
type Server struct {
	listener net.Listener
	store    *store.Store
	aof *aof.AOF
	replicaAddr string
}

// New creates a Server that will listen on the given address.
// e.g. New(":6379", store.New())
func New(addr string, s *store.Store, a *aof.AOF, replicaAddr string) (*Server, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", addr, err)
	}
	return &Server{listener: ln, store: s, aof: a, replicaAddr: replicaAddr}, nil
}

// Run accepts connections forever. Each connection gets its own goroutine.
// This is the Go way: cheap goroutines, one per connection.
func (srv *Server) Run() {
	log.Printf("listening on %s", srv.listener.Addr())
	for {
		conn, err := srv.listener.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		// Handle each client in a new goroutine so the server never blocks.
		go srv.handleConn(conn)
	}
}

// handleConn reads RESP commands from one client connection in a loop
// until the client disconnects.
func (srv *Server) handleConn(conn net.Conn) {
	defer conn.Close()

	reader := resp.NewReader(conn)
	writer := resp.NewWriter(conn)

	for {
		args, err := reader.ReadCommand()
		if err != nil {
			// io.EOF means the client closed the connection — that's normal.
			if err != io.EOF {
				log.Printf("read error: %v", err)
			}
			return
		}

		if len(args) == 0 {
			continue
		}

		// Commands are case-insensitive: GET == get == Get
		cmd := strings.ToUpper(args[0])

		switch cmd {
		case "PING":
			// PING/PONG is used by clients to check the server is alive.
			writer.WriteSimpleString("PONG")

		case "SET":
			// SET key value [EX seconds]
			if len(args) < 3 {
				writer.WriteError("wrong number of arguments for SET")
				continue
			}
			key, value := args[1], args[2]

			// Check for optional EX (expire) argument
			if len(args) == 5 && strings.ToUpper(args[3]) == "EX" {
				secs, err := strconv.Atoi(args[4])
				if err != nil {
					writer.WriteError("value is not an integer")
					continue
				}

				srv.aof.Write(args)
				srv.store.SetEx(key, value, time.Duration(secs)*time.Second)
			} else {
				srv.aof.Write(args)
				srv.store.Set(key, value)
			}
			srv.replicateTo(args)
			writer.WriteSimpleString("OK")

		case "GET":
			// GET key
			if len(args) != 2 {
				writer.WriteError("wrong number of arguments for GET")
				continue
			}
			val, ok := srv.store.Get(args[1])
			writer.WriteBulkString(val, ok)

		case "DEL":
			// DEL key [key ...]
			if len(args) < 2 {
				writer.WriteError("wrong number of arguments for DEL")
				continue
			}
			srv.aof.Write(args)
			count := srv.store.Del(args[1:]...)
			srv.replicateTo(args)
			writer.WriteInteger(count)

		case "EXPIRE":
			// EXPIRE key seconds
			if len(args) != 3 {
				writer.WriteError("wrong number of arguments for EXPIRE")
				continue
			}
			secs, err := strconv.Atoi(args[2])
			if err != nil {
				writer.WriteError("value is not an integer")
				continue
			}
			srv.aof.Write(args)
			ok := srv.store.Expire(args[1], time.Duration(secs)*time.Second)
			srv.replicateTo(args)
			if ok {
				writer.WriteInteger(1)
			} else {
				writer.WriteInteger(0)
			}

		default:
			writer.WriteError(fmt.Sprintf("unknown command '%s'", cmd))
		}
	}
}

func (srv *Server) replicateTo(args []string) {
	if srv.replicaAddr == "" {
		return 
	}

	go func() {
		conn, err := net.DialTimeout("tcp", srv.replicaAddr, time.Second)
		if err != nil {
			log.Printf("replication error — could not connect to replica %s: %v",
				srv.replicaAddr, err)
			return
		}
		defer conn.Close()

		// Build and send the RESP command
		var sb strings.Builder
		fmt.Fprintf(&sb, "*%d\r\n", len(args))
		for _, arg := range args {
			fmt.Fprintf(&sb, "$%d\r\n%s\r\n", len(arg), arg)
		}
		if _, err := conn.Write([]byte(sb.String())); err != nil {
			log.Printf("replication write error: %v", err)
		}
	}()
}