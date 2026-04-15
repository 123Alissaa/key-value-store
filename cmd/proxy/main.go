package main

import (
	"fmt"
	"io"
	"kvstore/cluster"
	"kvstore/resp"
	"log"
	"net"
	"os"
)

func main() {
	nodeA := os.Getenv("NODE_A")
	if nodeA == "" {
		nodeA = "localhost:7001"
	}
	nodeB := os.Getenv("NODE_B")
	if nodeB == "" {
		nodeB = "localhost:7002"
	}
	nodeC := os.Getenv("NODE_C")
	if nodeC == "" {
		nodeC = "localhost:7003"
	}

	nodes := map[string]string{
		"node-A": nodeA,
		"node-B": nodeB,
		"node-C": nodeC,
	}

	log.Printf("connecting to nodes: A=%s B=%s C=%s", nodeA, nodeB, nodeC)

	c, err := cluster.New(nodes)
	if err != nil {
		log.Fatalf("failed to connect to cluster: %v", err)
	}
	defer c.Close()

	ln, err := net.Listen("tcp", ":6379")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Println("proxy listening on :6379")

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

		log.Printf("command: %v routed to: %s", args, c.DebugNode(args))

		response, err := c.Do(args)
		if err != nil {
			writer.WriteError(fmt.Sprintf("cluster error: %v", err))
			continue
		}

		fmt.Fprint(conn, response)
	}
}