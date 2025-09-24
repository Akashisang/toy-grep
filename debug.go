package main

import (
	"fmt"
)

func debugMain() {
	line := []byte("simple")
	pattern := "simple"
	
	fmt.Printf("Testing line: %q\n", string(line))
	fmt.Printf("Testing pattern: %q\n", pattern)
	
	result, err := matchLine(line, pattern)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	fmt.Printf("Result: %t\n", result)
	
	// Test with anchors
	pattern = "^simple$"
	fmt.Printf("Testing pattern with anchors: %q\n", pattern)
	
	result, err = matchLine(line, pattern)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	fmt.Printf("Result with anchors: %t\n", result)
}
