package main

func matchWordChar(line []byte) (bool, error) {
	for _, r := range string(line) {
		if (r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') ||
			r == '_' {
			return true, nil
		}
	}
	return false, nil
}
