package main

import "bytes"

func matchCharGroup(line []byte, pattern string) (bool, error) {
	chars := pattern[1 : len(pattern)-1]
	ok := bytes.ContainsAny(line, chars)
	return ok, nil
}
