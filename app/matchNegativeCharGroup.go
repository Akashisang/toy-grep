package main

import "bytes"

func matchNegativeCharGroup(line []byte, pattern string) (bool, error) {
	chars := pattern[2 : len(pattern)-1]
	ok := !bytes.ContainsAny(line, chars)
	return ok, nil
}
