package cluster

import (
	"fmt"
	"kvstore/ring"
	"net"
	"strings"
	"time"
)

type Cluster struct {
	ring  *ring.Ring
	nodes map[string]string
}

func New(nodes map[string]string) (*Cluster, error) {
	r := ring.New(150)
	for name := range nodes {
		r.AddNode(name)
	}
	return &Cluster{ring: r, nodes: nodes}, nil
}

func (c *Cluster) Do(args []string) (string, error) {
	var addr string
	if len(args) < 2 {
		for _, a := range c.nodes {
			addr = a
			break
		}
	} else {
		node := c.ring.GetNode(args[1])
		addr = c.nodes[node]
	}
	return c.sendTo(addr, args)
}

func (c *Cluster) sendTo(addr string, args []string) (string, error) {
	conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		return "", fmt.Errorf("connect to %s: %w", addr, err)
	}
	defer conn.Close()

	var sb strings.Builder
	fmt.Fprintf(&sb, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&sb, "$%d\r\n%s\r\n", len(arg), arg)
	}

	_, err = conn.Write([]byte(sb.String()))
	if err != nil {
		return "", err
	}

	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil {
		return "", err
	}
	return string(buf[:n]), nil
}

func (c *Cluster) Close() {}

func (c *Cluster) DebugNode(args []string) string {
	if len(args) < 2 {
		return "any"
	}
	return c.ring.GetNode(args[1])
}