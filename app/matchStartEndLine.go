package main

func matchStartEndLine(line []byte, pattern string) (bool, error) {
	return matchCharLineMap(line, pattern, make(map[int]string), false)
}
