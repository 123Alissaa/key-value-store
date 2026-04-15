package main

import (
	"fmt"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// sendCommand opens a fresh connection, sends one command, reads response.
func sendCommand(addr string, args []string) error {
	conn, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()

	var sb strings.Builder
	fmt.Fprintf(&sb, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&sb, "$%d\r\n%s\r\n", len(arg), arg)
	}

	if _, err := conn.Write([]byte(sb.String())); err != nil {
		return err
	}

	buf := make([]byte, 256)
	_, err = conn.Read(buf)
	return err
}

// benchmark runs `numOps` operations across `concurrency` goroutines
// against `addr` and returns ops/sec.
func benchmark(name, addr string, concurrency, numOps int, args []string) {
	var (
		ops    atomic.Int64
		errors atomic.Int64
		wg     sync.WaitGroup
	)

	opsPerWorker := numOps / concurrency
	start := time.Now()

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for j := 0; j < opsPerWorker; j++ {
				// Use unique keys to avoid cache effects
				key := fmt.Sprintf("bench:key:%d:%d", workerID, j)
				cmdArgs := append([]string{args[0]}, key)
				if len(args) > 1 {
					cmdArgs = append(cmdArgs, args[1])
				}
				if err := sendCommand(addr, cmdArgs); err != nil {
					errors.Add(1)
					continue
				}
				ops.Add(1)
			}
		}(i)
	}

	wg.Wait()
	elapsed := time.Since(start)
	opsPerSec := float64(ops.Load()) / elapsed.Seconds()

	fmt.Printf("%-35s %8.0f ops/sec  (%d ops, %d errors, %.2fs)\n",
		name, opsPerSec, ops.Load(), errors.Load(), elapsed.Seconds())
}

func main() {
	const (
		concurrency = 20
		numOps      = 5000
	)

	fmt.Println("warming up...")
	// Warm up connections
	for i := 0; i < 10; i++ {
		sendCommand("localhost:6379", []string{"SET", "warmup", "1"})
	}

	fmt.Println("\n--- SET benchmarks ---")
	fmt.Printf("%-35s %8s\n", "configuration", "throughput")
	fmt.Println(strings.Repeat("-", 55))

	// 1-node: talk directly to one node, no proxy, no replication
	benchmark("1-node direct (SET)",
		"localhost:7001", concurrency, numOps,
		[]string{"SET", "value"})

	// 3-node via proxy: consistent hashing distributes load
	benchmark("3-node via proxy (SET)",
		"localhost:6379", concurrency, numOps,
		[]string{"SET", "value"})

	// 3-node with replication: each write fans out to replica
	benchmark("3-node + replication (SET)",
		"localhost:6379", concurrency, numOps,
		[]string{"SET", "value"})

	fmt.Println("\n--- GET benchmarks ---")
	fmt.Printf("%-35s %8s\n", "configuration", "throughput")
	fmt.Println(strings.Repeat("-", 55))

	// Seed some keys first
	for i := 0; i < 100; i++ {
		sendCommand("localhost:6379",
			[]string{"SET", fmt.Sprintf("readkey:%d", i), "somevalue"})
	}

	benchmark("1-node direct (GET)",
		"localhost:7001", concurrency, numOps,
		[]string{"GET"})

	benchmark("3-node via proxy (GET)",
		"localhost:6379", concurrency, numOps,
		[]string{"GET"})

	// Read from replicas directly — horizontal read scaling
	benchmark("replica read node-C (GET)",
		"localhost:7006", concurrency, numOps,
		[]string{"GET"})

	fmt.Println("\n--- Summary table (copy this into your README) ---")
	fmt.Println(`
| Configuration          | ops/sec  | notes                        |
|------------------------|----------|------------------------------|
| 1-node (SET)           | ~XXXX    | baseline, no distribution    |
| 3-node via proxy (SET) | ~XXXX    | consistent hashing overhead  |
| 3-node + replica (SET) | ~XXXX    | async replication, no wait   |
| 1-node (GET)           | ~XXXX    | baseline reads               |
| 3-node via proxy (GET) | ~XXXX    | load spread across nodes     |
| replica reads (GET)    | ~XXXX    | horizontal read scaling      |
`)
	fmt.Println("Fill in the XXXX values from the benchmark output above.")
}