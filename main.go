package main

import (
	"context"
	"fmt"
	"kvstore/aof"
	"kvstore/server"
	"kvstore/store"
	"log"
	"os"
	"strings"
	"time"
)

func main() {
	// Read config from environment — lets us run multiple nodes
	port := os.Getenv("PORT")
	if port == "" {
		port = "6379"
	}
	aofPath := os.Getenv("AOF")
	if aofPath == "" {
		aofPath = "aof.log"
	}

	replicaAddr := os.Getenv("REPLICA")
	s := store.New()

	log.Printf("replaying AOF from %s...", aofPath)
	err := aof.Replay(aofPath, func(args []string) error {
		switch strings.ToUpper(args[0]) {
		case "SET":
			if len(args) == 5 && strings.ToUpper(args[3]) == "EX" {
				secs := 0
				fmt.Sscanf(args[4], "%d", &secs)
				s.SetEx(args[1], args[2], time.Duration(secs)*time.Second)
			} else {
				s.Set(args[1], args[2])
			}
		case "DEL":
			s.Del(args[1:]...)
		case "EXPIRE":
			secs := 0
			fmt.Sscanf(args[2], "%d", &secs)
			s.Expire(args[1], time.Duration(secs)*time.Second)
		}
		return nil
	})
	if err != nil {
		log.Fatalf("AOF replay failed: %v", err)
	}

	a, err := aof.New(aofPath)
	if err != nil {
		log.Fatalf("failed to open AOF: %v", err)
	}
	defer a.Close()

	s.StartActiveExpiry(context.Background(), 100*time.Millisecond)

	srv, err := server.New(":"+port, s, a, replicaAddr)
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}

	srv.Run()
}