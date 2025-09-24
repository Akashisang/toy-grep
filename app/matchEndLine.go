package main

import (
	"fmt"
	"slices"
)

func matchEndLine(line []byte, pattern string) (bool, error) {
	PSlice := []byte(pattern)

	for i := 0; i < len(PSlice); i++ {
		if PSlice[i] == '(' {
			PSlice[i] = ')'
		}
		if PSlice[i] == ')' {
			PSlice[i] = '('
		}

		if PSlice[i] == '+' ||
			PSlice[i] == '*' ||
			PSlice[i] == '?' {
			if i == 0 {
				return false, fmt.Errorf("Invalid Structure")
			} else {
				if i >= 2 && PSlice[i-2] == '\\' {
					PSlice = InsertFromTo(PSlice, i, i-2)
				} else {
					PSlice = SwapFromTo(PSlice, i-1, i)
				}
			}
		}
	}

	for i := 0; i < len(PSlice); i++ {
		if PSlice[i] == '\\' {
			if i == len(PSlice)-1 {
				return false, fmt.Errorf("Invalid Structure")
			} else {
				PSlice = SwapFromTo(PSlice, i+1, i)
			}
		}
	}

	slices.Reverse(PSlice)
	slices.Reverse(line)
	pattern = string(PSlice)

	return matchStartLine(line, pattern)
}

func InsertFromTo(Slice []byte, from int, to int) []byte {
	if from > to {
		from, to = to, from
	}

	result := make([]byte, 0, len(Slice))
	result = append(result, Slice[:from]...)
	result = append(result, Slice[to])
	result = append(result, Slice[from:to]...)
	result = append(result, Slice[to+1:]...)
	return result
}

func SwapFromTo(Slice []byte, from int, to int) []byte {
	Slice[from], Slice[to] = Slice[to], Slice[from]
	return Slice
}
