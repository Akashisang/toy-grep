package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "bytes" import above (feel free to remove this!)
var _ = bytes.ContainsAny

// Usage: echo <input_text> | your_program.sh -E <pattern>
func main() {
	if len(os.Args) < 3 || os.Args[1] != "-E" {
		fmt.Fprintf(os.Stderr, "usage: mygrep -E <pattern>\n")
		os.Exit(2) // 1 means no lines were selected, >1 means error
	}

	pattern := os.Args[2]

	line, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: read input text: %v\n", err)
		os.Exit(2)
	}

	ok, err := matchLine(line, pattern)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}

	if !ok {
		os.Exit(1)
	}

	// default exit code is 0 which means success
}

func matchLine(line []byte, pattern string) (bool, error) {

	if len(pattern) >= 3 &&
		pattern[0] == '[' && pattern[len(pattern)-1] == ']' &&
		(len(pattern) == 3 || pattern[1] != '^') {
		return matchCharGroup(line, pattern)
	}

	if len(pattern) >= 4 &&
		pattern[0] == '[' && pattern[len(pattern)-1] == ']' &&
		pattern[1] == '^' {
		return matchNegativeCharGroup(line, pattern)
	}

	if pattern[0] == '(' && pattern[len(pattern)-1] == ')' && strings.Contains(pattern, "|") {
		pattern = pattern[1 : len(pattern)-1]
		for {
			idx := strings.IndexByte(pattern, '|')
			if idx < 0 {
				break
			}
			ok, err := matchLine(line, pattern[:idx])

			if err != nil {
				return false, err
			}
			if ok {
				return true, nil
			}
			pattern = pattern[idx+1:]
		}
		if len(pattern) > 0 {
			ok, err := matchLine(line, pattern)

			if err != nil {
				return false, err
			}
			if ok {
				return true, nil
			}
		}

		return false, nil
	}

	isBegin := strings.HasPrefix(pattern, "^")
	isEnd := strings.HasSuffix(pattern, "$")

	if isBegin {
		pattern = pattern[1:]
	}

	if isEnd {
		pattern = pattern[:len(pattern)-1]
	}

	return matchCharClass(line, pattern, isBegin, isEnd)
}
