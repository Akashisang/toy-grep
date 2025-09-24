package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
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
	// line := []byte("I see 1 cat")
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
	if utf8.RuneCountInString(pattern) == 0 {
		return true, nil
	}

	if strings.HasPrefix(pattern, "[") && strings.HasSuffix(pattern, "]") {
		pattern = pattern[1 : len(pattern)-1]

		if strings.HasPrefix(pattern, "^") {
			pattern = pattern[1:]
			return matchNegativeCharGroup(line, pattern)
		} else {
			return matchCharGroup(line, pattern)
		}
	}

	if strings.HasPrefix(pattern, "^") {
		if strings.HasSuffix(pattern, "$") {
			return matchStartEndLine(line, pattern[1:len(pattern)-1])
		}
		return matchStartLine(line, pattern[1:])
	}

	if strings.HasSuffix(pattern, "$") {
		return matchEndLine(line, pattern[:len(pattern)-1])
	}

	// Check if the pattern contains capturing groups or backreferences
	hasCapturingGroups := strings.Contains(pattern, "(") || strings.Contains(pattern, "\\")

	if hasCapturingGroups {
		// For patterns with capturing groups, try to match from each position
		for i := 0; i <= len(line); i++ {
			if ok, _ := matchCharLine(line[i:], pattern); ok {
				return true, nil
			}
		}
	} else {
		// For simple patterns, try to match from each position
		for i := 0; i < len(line); i++ {
			if ok, _ := matchCharLine(line[i:], pattern); ok {
				return true, nil
			}
		}
	}

	return false, nil
}
