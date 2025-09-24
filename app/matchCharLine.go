package main

import (
	"fmt"
	"strings"
)

func matchCharLine(line []byte, pattern string) (bool, error) {
	if len(pattern) == 0 {
		return true, nil
	}

	if strings.HasPrefix(pattern, "(") {
		lPos := 0
		rPos := findRPpos(pattern)
		if rPos == -1 {
			return false, fmt.Errorf("Invalid Structure")
		}

		splitPos := findSplitPos(pattern)
		if splitPos == -1 {
			return false, fmt.Errorf("Invalid Structure")
		}

		if ok, _ := matchCharLine(line, pattern[lPos+1:splitPos]+pattern[rPos+1:]); ok {
			return true, nil
		}

		if ok, _ := matchCharLine(line, pattern[splitPos+1:rPos]+pattern[rPos+1:]); ok {
			return true, nil
		}
		return false, nil
	}

	var matchChar func(byte) bool

	if strings.HasPrefix(pattern, "\\d") {
		matchChar = func(b byte) bool {
			return b >= '0' && b <= '9'
		}
		pattern = pattern[2:]
	}

	if strings.HasPrefix(pattern, "\\w") {
		matchChar = func(b byte) bool {
			return (b >= '0' && b <= '9') ||
				(b >= 'A' && b <= 'Z') ||
				(b >= 'a' && b <= 'z') ||
				(b == '_')
		}
		pattern = pattern[2:]
	}

	if strings.HasPrefix(pattern, "\\.") {
		matchChar = func(b byte) bool {
			return true
		}
		pattern = pattern[2:]
	}

	if matchChar == nil {
		if strings.HasPrefix(pattern, "+") ||
			strings.HasPrefix(pattern, "*") ||
			strings.HasPrefix(pattern, "?") {
			return false, fmt.Errorf("Invalid Structure")
		}

		targetChar := pattern[0]
		matchChar = func(b byte) bool {
			return b == targetChar
		}
		pattern = pattern[1:]
	}

	if strings.HasPrefix(pattern, "+") {
		pattern = pattern[1:]
		if len(line) == 0 {
			return false, nil
		}

		var ok bool

		for i := 0; i < len(line); i++ {
			if matchChar(line[i]) {
				ok, _ = matchCharLine(line[i+1:], pattern)
				if ok {
					return true, nil
				}
			} else {
				return false, nil
			}
		}
	}

	if strings.HasPrefix(pattern, "*") {
		pattern = pattern[1:]

		var ok bool

		ok, _ = matchCharLine(line, pattern)

		if ok {
			return true, nil
		}

		for i := 0; i < len(line); i++ {
			if matchChar(line[i]) {
				ok, _ = matchCharLine(line[i+1:], pattern)
				if ok {
					return true, nil
				}
			} else {
				return false, nil
			}
		}

		return false, nil
	}

	if strings.HasPrefix(pattern, "?") {
		pattern = pattern[1:]

		var ok bool

		ok, _ = matchCharLine(line, pattern)

		if ok {
			return true, nil
		} else if len(line) == 0 {
			return false, nil
		}

		if matchChar(line[0]) {
			ok, _ = matchCharLine(line[1:], pattern)
			if ok {
				return true, nil
			}
		}
		return false, nil
	}

	if len(line) == 0 {
		return false, nil
	}

	if matchChar(line[0]) {
		ok, _ := matchCharLine(line[1:], pattern)
		if ok {
			return true, nil
		}
	}
	return false, nil
}

func findRPpos(pattern string) int {
	depth := 0
	for i := 0; i < len(pattern); i++ {
		v := pattern[i]
		if v == '\\' {
			i++
			continue
		}
		if v == '(' {
			depth++
		}
		if v == ')' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func findSplitPos(pattern string) int {
	depth := 0
	for i := 0; i < len(pattern); i++ {
		v := pattern[i]
		if v == '\\' {
			i++
			continue
		}
		if v == '(' {
			depth++
		}
		if v == ')' {
			depth--
		}

		if v == '|' && depth == 1 {
			return i
		}
	}
	return -1
}
