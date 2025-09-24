package main

import "bytes"

func matchNegativeCharGroup(line []byte, pattern string) (bool, error) {
	chars := pattern
	for _, r := range string(line) {
		if !bytes.ContainsRune([]byte(chars), r) {
			return true, nil
		}
	}
	return false, nil
}
