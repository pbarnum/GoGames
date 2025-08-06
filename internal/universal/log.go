package universal

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Log struct {
	buf    *bytes.Buffer
	output io.Writer
}

func NewLog() *Log {
	return &Log{
		buf:    bytes.NewBuffer(nil),
		output: bufio.NewWriter(os.Stdout),
	}
}

func (l *Log) Print(s string) {
	l.output.Write([]byte(s))
}

func (l *Log) Write(s fmt.Stringer) {
	l.buf.WriteString(s.String())
}

func (l *Log) WriteString(s string) {
	l.buf.WriteString(s)
}

func (l *Log) Flush() {
	l.output.Write(l.buf.Bytes())
}

func (l *Log) Reset() {
	l.output.Write([]byte(carriageReturn() + moveCursorUp(l.countLines()) + clearBelow()))
	l.buf.Reset()
}

func (l *Log) countLines() int {
	return strings.Count(l.buf.String(), "\n")
}

// moveCursorUp moves the terminal's cursor up
func moveCursorUp(c int) string {
	return "\033[" + strconv.Itoa(c) + "A"
}

// clearBelow clears the terminal from the cursor's position and below
func clearBelow() string {
	return "\033[J"
}

// carriageReturn sets the cursor to the beginning of the row
func carriageReturn() string {
	return "\r"
}

type color string

func (c color) String() string {
	return string(c)
}

const (
	reset  color = "\u001b[0m"
	red    color = "\u001b[31;1m"
	green  color = "\u001b[32;1m"
	yellow color = "\u001b[33;1m"
	pink   color = "\u001b[35;1m"
	blue   color = "\u001b[36;1m"
)

func setColor(s string, c color) string {
	return c.String() + s + reset.String()
}
