package main

import (
	"fmt"
)

func matchCharClass(line []byte, pattern string, isBegin bool, isEnd bool) (bool, error) {
	if len(pattern) == 0 {
		return true, nil
	}

	type matcher func([]byte) (bool, error)
	handlers := map[string]matcher{
		"d": func(b []byte) (bool, error) {
			return b[0] >= '0' && b[0] <= '9', nil
		},
		"w": func(b []byte) (bool, error) {
			return (b[0] >= 'a' && b[0] <= 'z') ||
				(b[0] >= 'A' && b[0] <= 'Z') ||
				(b[0] >= '0' && b[0] <= '9') ||
				(b[0] == '_'), nil
		},
	}

	targetLength := 0
	for i := 0; i < len(pattern); i++ {
		if pattern[i] == '\\' {
			if i+1 >= len(pattern) {
				return false, fmt.Errorf("invalid escape sequence")
			}
			i++
		}
		targetLength++
	}

	for i := 0; i <= len(line)-targetLength; i++ {
		ptr := 0
		typ := 0

		if isEnd {
			i = len(line) - targetLength
		}

		for j := 0; j < targetLength; j++ {
			if pattern[ptr] == '\\' {
				ptr++
				typ = 1
			}
			if typ == 0 {
				if line[i+j] != pattern[ptr] {
					break
				}
			} else {
				if fn, ok := handlers[string(pattern[ptr])]; ok {
					okMatch, err := fn(line[i+j : i+j+1])
					if err != nil {
						return false, err
					}
					if !okMatch {
						break
					}
				} else {
					return false, fmt.Errorf("unknown escape: \\%c", pattern[ptr])
				}

				typ = 0
			}
			ptr++
			if j+1 == targetLength {
				return true, nil
			}
		}

		if isBegin {
			break
		}
	}

	return false, nil
}
