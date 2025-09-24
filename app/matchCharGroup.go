package main

import "bytes"

func matchCharGroup(line []byte, pattern string) (bool, error) {
	ok := bytes.ContainsAny(line, pattern)
	return ok, nil
}
