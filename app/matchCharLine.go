package main

import (
	"fmt"
	"strings"
)

func matchCharLine(line []byte, pattern string) (bool, error) {
	return matchCharLineMap(line, pattern, make(map[int]string))
}

func matchCharLineMap(line []byte, pattern string, capture map[int]string) (bool, error) {
	if len(pattern) == 0 {
		return true, nil
	}

	if strings.HasPrefix(pattern, "[") {
		closeBracket := strings.Index(pattern, "]")
		if closeBracket == -1 {
			return false, fmt.Errorf("Invalid character class")
		}

		charClass := pattern[1:closeBracket]
		remainingPattern := pattern[closeBracket+1:]

		isNegative := strings.HasPrefix(charClass, "^")
		if isNegative {
			charClass = charClass[1:]
		}

		var matchCharClass func(byte) bool
		if isNegative {
			matchCharClass = func(b byte) bool {
				for _, c := range charClass {
					if b == byte(c) {
						return false
					}
				}
				return true
			}
		} else {
			matchCharClass = func(b byte) bool {
				for _, c := range charClass {
					if b == byte(c) {
						return true
					}
				}
				return false
			}
		}

		if strings.HasPrefix(remainingPattern, "+") {
			remainingPattern = remainingPattern[1:]
			if len(line) == 0 {
				return false, nil
			}

			i := 0
			for i < len(line) && matchCharClass(line[i]) {
				i++
			}

			if i == 0 {
				return false, nil
			}

			for j := 1; j <= i; j++ {
				if ok, _ := matchCharLineMap(line[j:], remainingPattern, capture); ok {
					return true, nil
				}
			}
			return false, nil
		} else if strings.HasPrefix(remainingPattern, "*") {
			remainingPattern = remainingPattern[1:]

			i := 0
			for i < len(line) && matchCharClass(line[i]) {
				i++
			}

			for j := 0; j <= i; j++ {
				if ok, _ := matchCharLineMap(line[j:], remainingPattern, capture); ok {
					return true, nil
				}
			}
			return false, nil
		} else {
			if len(line) == 0 || !matchCharClass(line[0]) {
				return false, nil
			}
			return matchCharLineMap(line[1:], remainingPattern, capture)
		}
	}

	if strings.HasPrefix(pattern, "(") {
		lPos := 0
		rPos := findRPpos(pattern)
		if rPos == -1 {
			return false, fmt.Errorf("Invalid Structure")
		}

		splitPos := findSplitPos(pattern)
		if splitPos == -1 {
			captureSection := pattern[lPos+1 : rPos]

			for i := 0; i <= len(line); i++ {
				if ok, _ := matchStartEndLineMap(line[:i], captureSection, capture); ok {
					newCapture := make(map[int]string)
					for k, v := range capture {
						newCapture[k] = v
					}
					newCapture[len(newCapture)+1] = string(line[:i])

					if i == len(line) {
						if rPos+1 == len(pattern) {
							for k, v := range newCapture {
								capture[k] = v
							}
							return true, nil
						}
						return false, nil
					}

					if ok, _ := matchStartEndLineMap(line[i:], pattern[rPos+1:], newCapture); ok {
						for k, v := range newCapture {
							capture[k] = v
						}
						return true, nil
					}
				}
			}
			return false, nil
		} else {
			leftBranch := pattern[lPos+1 : splitPos]
			rightBranch := pattern[splitPos+1 : rPos]
			remainingPattern := pattern[rPos+1:]

			for i := 0; i <= len(line); i++ {
				if ok, _ := matchStartEndLineMap(line[:i], leftBranch, capture); ok {
					newCapture := make(map[int]string)
					for k, v := range capture {
						newCapture[k] = v
					}
					newCapture[len(newCapture)+1] = string(line[:i])

					if i == len(line) {
						if len(remainingPattern) == 0 {
							for k, v := range newCapture {
								capture[k] = v
							}
							return true, nil
						}
						continue
					}

					if ok, _ := matchStartEndLineMap(line[i:], remainingPattern, newCapture); ok {
						for k, v := range newCapture {
							capture[k] = v
						}
						return true, nil
					}
				}
			}

			for i := 0; i <= len(line); i++ {
				if ok, _ := matchStartEndLineMap(line[:i], rightBranch, capture); ok {
					newCapture := make(map[int]string)
					for k, v := range capture {
						newCapture[k] = v
					}
					newCapture[len(newCapture)+1] = string(line[:i])

					if i == len(line) {
						if len(remainingPattern) == 0 {
							for k, v := range newCapture {
								capture[k] = v
							}
							return true, nil
						}
						continue
					}

					if ok, _ := matchStartEndLineMap(line[i:], remainingPattern, newCapture); ok {
						for k, v := range newCapture {
							capture[k] = v
						}
						return true, nil
					}
				}
			}

			return false, nil
		}
	}

	if strings.HasPrefix(pattern, "\\") && len(pattern) >= 2 && (pattern[1] >= '1' && pattern[1] <= '9') {
		if capturedText, ok := capture[int(pattern[1]-'0')]; ok {
			if len(line) >= len(capturedText) && string(line[:len(capturedText)]) == capturedText {
				return matchCharLineMap(line[len(capturedText):], pattern[2:], capture)
			}
			return false, nil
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

	if strings.HasPrefix(pattern, ".") {
		matchChar = func(b byte) bool {
			return true
		}
		pattern = pattern[1:]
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
				ok, _ = matchCharLineMap(line[i+1:], pattern, capture)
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

		ok, _ = matchCharLineMap(line, pattern, capture)

		if ok {
			return true, nil
		}

		for i := 0; i < len(line); i++ {
			if matchChar(line[i]) {
				ok, _ = matchCharLineMap(line[i+1:], pattern, capture)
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

		ok, _ = matchCharLineMap(line, pattern, capture)

		if ok {
			return true, nil
		} else if len(line) == 0 {
			return false, nil
		}

		if matchChar(line[0]) {
			ok, _ = matchCharLineMap(line[1:], pattern, capture)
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
		ok, _ := matchCharLineMap(line[1:], pattern, capture)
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
