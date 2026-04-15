package resp

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Reader wraps a bufio.Reader and parses RESP messages from it.
type Reader struct {
	r *bufio.Reader
}

func NewReader(r io.Reader) *Reader {
	return &Reader{r: bufio.NewReader(r)}
}

// ReadCommand reads one full RESP array from the connection
// and returns the command parts as a string slice.
// e.g. ["SET", "name", "Alice"]
func (r *Reader) ReadCommand() ([]string, error) {
	// Every client command starts with '*' (array type)
	line, err := r.readLine()
	if err != nil {
		return nil, err
	}

	if len(line) == 0 || line[0] != '*' {
		return nil, fmt.Errorf("expected array, got: %q", line)
	}

	// Parse how many elements are in the array
	count, err := strconv.Atoi(line[1:])
	if err != nil {
		return nil, fmt.Errorf("invalid array length: %s", line[1:])
	}

	args := make([]string, 0, count)
	for i := 0; i < count; i++ {
		// Each element is a bulk string: "$N\r\nDATA\r\n"
		arg, err := r.readBulkString()
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
	}

	return args, nil
}

// readLine reads until \r\n and returns the line without the \r\n.
func (r *Reader) readLine() (string, error) {
	line, err := r.r.ReadString('\n')
	if err != nil {
		return "", err
	}
	// Trim the trailing \r\n
	return strings.TrimRight(line, "\r\n"), nil
}

// readBulkString reads "$N\r\nDATA\r\n" and returns DATA.
func (r *Reader) readBulkString() (string, error) {
	line, err := r.readLine()
	if err != nil {
		return "", err
	}

	if len(line) == 0 || line[0] != '$' {
		return "", fmt.Errorf("expected bulk string, got: %q", line)
	}

	length, err := strconv.Atoi(line[1:])
	if err != nil {
		return "", fmt.Errorf("invalid bulk string length: %s", line[1:])
	}

	// Read exactly `length` bytes + the trailing \r\n
	buf := make([]byte, length+2)
	_, err = io.ReadFull(r.r, buf)
	if err != nil {
		return "", err
	}

	// buf ends with \r\n — trim that off
	return string(buf[:length]), nil
}

// Writer writes RESP responses to the connection.
type Writer struct {
	w io.Writer
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w}
}

func (w *Writer) WriteSimpleString(s string) {
	fmt.Fprintf(w.w, "+%s\r\n", s)
}

func (w *Writer) WriteError(msg string) {
	fmt.Fprintf(w.w, "-ERR %s\r\n", msg)
}

func (w *Writer) WriteInteger(n int) {
	fmt.Fprintf(w.w, ":%d\r\n", n)
}

// WriteBulkString writes a value as a bulk string.
// If s is "", writes a nil bulk string ($-1) to signal "key not found".
func (w *Writer) WriteBulkString(s string, found bool) {
	if !found {
		fmt.Fprintf(w.w, "$-1\r\n")
		return
	}
	fmt.Fprintf(w.w, "$%d\r\n%s\r\n", len(s), s)
}