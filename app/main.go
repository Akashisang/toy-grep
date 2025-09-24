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

	// 检查是否包含复杂的正则表达式特征（分组、反向引用等）
	hasComplexFeatures := strings.Contains(pattern, "(") || 
		strings.Contains(pattern, "\\1") || strings.Contains(pattern, "\\2") || 
		strings.Contains(pattern, "\\3") || strings.Contains(pattern, "\\4") ||
		strings.Contains(pattern, "\\5") || strings.Contains(pattern, "\\6") ||
		strings.Contains(pattern, "\\7") || strings.Contains(pattern, "\\8") ||
		strings.Contains(pattern, "\\9")

	if hasComplexFeatures {
		// 对于包含分组和反向引用的复杂模式，直接使用 matchCharLine
		return matchCharLine(line, pattern)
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

	for i := 0; i < len(line); i++ {
		if ok, _ := matchCharLine(line[i:], pattern); ok {
			return true, nil
		}
	}

	return false, nil
}
