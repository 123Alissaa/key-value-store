package aof

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

// AOF is a write-ahead log. Every write command gets appended here.
// On startup, we replay it to restore state.
type AOF struct {
	mu   sync.Mutex
	file *os.File
}

// New opens (or creates) the AOF file for appending.
func New(path string) (*AOF, error) {
	// os.O_APPEND means every write goes to the end of the file
	// os.O_CREATE means create it if it doesn't exist
	// 0644 means owner can read/write, others can read
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("open aof file: %w", err)
	}
	return &AOF{file: f}, nil
}

// Write appends a command to the log file.
// args is something like ["SET", "name", "alice"]
// We store it as a simple space-separated line: SET name alice
func (a *AOF) Write(args []string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	line := strings.Join(args, " ") + "\n"
	_, err := a.file.WriteString(line)
	return err
}

// Replay reads the AOF file and calls `fn` for each command line.
// fn receives the command as a slice, e.g. ["SET", "name", "alice"]
func Replay(path string, fn func(args []string) error) error {
	f, err := os.Open(path)
	if err != nil {
		// File doesn't exist yet — that's fine, nothing to replay
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		args := strings.Fields(line) // splits on whitespace
		if err := fn(args); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func (a *AOF) Close() error {
	return a.file.Close()
}