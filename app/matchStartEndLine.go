package main

func matchStartEndLine(line []byte, pattern string) (bool, error) {
	capture := make(map[int]string)
	groupCounter := 0
	return matchCharLineMap(line, pattern, capture, false, &groupCounter)
}
