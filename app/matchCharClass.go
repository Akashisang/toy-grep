package main

import (
	"fmt"
)

type token struct {
	isEsc bool
	ch    byte
	min   int
	max   int
}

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
		".": func(b []byte) (bool, error) {
			return true, nil
		},
	}

	var toks []token

	for i := 0; i < len(pattern); i++ {
		var chip token
		c := pattern[i]
		if c == '\\' {
			i++
			if i >= len(pattern) {
				return false, fmt.Errorf("Invalid pattern")
			}
			chip.isEsc = true
			chip.ch = pattern[i]
		} else if c == '.' {
			chip.isEsc = true
			chip.ch = c
		} else {
			chip.isEsc = false
			chip.ch = c
		}
		chip.min = 1
		chip.max = 1
		if i+1 < len(pattern) && (pattern[i+1] == '+' || pattern[i+1] == '*' || pattern[i+1] == '?') {
			switch pattern[i+1] {
			case '+':
				chip.min = 1
				chip.max = -1
			case '*':
				chip.min = 0
				chip.max = -1
			case '?':
				chip.min = 0
				chip.max = 1
			}
			i++
		}
		toks = append(toks, chip)
	}

	matchOne := func(t token, b byte) (bool, error) {
		if t.isEsc {
			if fn, ok := handlers[string(t.ch)]; ok {
				return fn([]byte{b})
			}
			return false, fmt.Errorf("Unknown type")
		}
		return b == t.ch, nil
	}

	minTotal := 0
	for _, t := range toks {
		minTotal += t.min
	}

	if isBegin && isEnd && len(line) != minTotal {
		return false, nil
	}
	if len(line) < minTotal {
		return false, nil
	}

	var matchAt func(pos, idx int) (bool, error)
	matchAt = func(pos, idx int) (bool, error) {
		if idx == len(toks) {
			if isEnd {
				return pos == len(line), nil
			}
			return true, nil
		}
		t := toks[idx]
		remaining := len(line) - pos
		upper := t.max

		if upper == -1 || upper > remaining {
			upper = remaining
		}

		minRemain := 0
		for i := idx + 1; i < len(toks); i++ {
			minRemain += toks[i].min
		}

		for i := upper; i >= t.min; i-- {
			if len(line)-(pos+i) < minRemain {
				continue
			}
			okAll := true

			for j := 0; j < i; j++ {
				ok, err := matchOne(t, line[pos+j])
				if err != nil {
					return false, err
				}
				if !ok {
					okAll = false
					break
				}
			}

			if !okAll {
				continue
			}

			ok, err := matchAt(pos+i, idx+1)

			if err != nil {
				return false, err
			}

			if ok {
				return true, nil
			}
		}
		return false, nil
	}

	LeftP := 0
	RightP := len(line) - minTotal

	if isBegin {
		RightP = 0
	}

	if isEnd {
		LeftP = max(0, len(line)-minTotal)
		RightP = LeftP
	}

	for i := LeftP; i <= RightP; i++ {
		ok, err := matchAt(i, 0)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}

	return false, nil
}
