package main

func matchStartLine(line []byte, pattern string) (bool, error) {
	return matchCharLine(line, pattern)
}
