package main

func matchDigit(line []byte) (bool, error) {
	for _, r := range string(line) {
		if r >= '0' && r <= '9' {
			return true, nil
		}
	}
	return false, nil
}
