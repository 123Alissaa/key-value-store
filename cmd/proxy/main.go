package main

import (
	"fmt"
	"io"
	"kvstore/cluster"
	"kvstore/resp"
	"log"
	"net"
)

func main() {
	// Connect to all three nodes
	nodes := map[string]string{
		"node-A": "localhost:7001",
		"node-B": "localhost:7002",
		"node-C": "localhost:7003",
	}

	c, err := cluster.New(nodes)
	if err != nil {
		log.Fatalf("failed to connect to cluster: %v", err)
	}
	defer c.Close()

	// Listen for clients on 6379
	ln, err := net.Listen("tcp", ":6379")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Println("proxy listening on :6379")
	log.Println("nodes: A=:7001, B=:7002, C=:7003")

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleClient(conn, c)
	}
}

func handleClient(conn net.Conn, c *cluster.Cluster) {
	defer conn.Close()
	reader := resp.NewReader(conn)
	writer := resp.NewWriter(conn)

	for {
		args, err := reader.ReadCommand()
		if err != nil {
			if err != io.EOF {
				log.Printf("read error: %v", err)
			}
			return
		}
		if len(args) == 0 {
			continue
		}

		log.Printf("command: %v -> node: %s", args, c.DebugNode(args))
		// Route to correct node and get response
		response, err := c.Do(args)
		if err != nil {
			writer.WriteError(fmt.Sprintf("cluster error: %v", err))
			continue
		}

		log.Printf("response: %q", response)
		fmt.Fprintf(conn, response)

	}
}