package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// Ensures gofmt doesn't remove the "bytes" import above (feel free to remove this!)
var _ = bytes.ContainsAny

// Usage: echo <input_text> | your_program.sh -E <pattern>
func main() {
	if len(os.Args) < 3 || (os.Args[1] != "-E" && os.Args[2] != "-E") {
		fmt.Fprintf(os.Stderr, "usage: mygrep -E <pattern>\n")
		os.Exit(2) // 1 means no lines were selected, >1 means error
	}

	if len(os.Args) > 3 && os.Args[1] == "-r" && os.Args[2] == "-E" {
		pattern := os.Args[3]
		foundAll := false

		rootDir := os.Args[4]

		err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}

			f, err := os.Open(path)
			if err != nil {
				return err
			}

			defer f.Close()
			scanner := bufio.NewScanner(f)

			for scanner.Scan() {
				lineBytes := []byte(scanner.Text())

				ok, err := matchLine(lineBytes, pattern)

				if err != nil {
					return err
				}

				if ok {
					foundAll = true
					fmt.Printf("%s:%s\n", path, scanner.Text())
				}
			}

			if err := scanner.Err(); err != nil {
				return err
			}
			return nil
		})

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}

		if foundAll {
			os.Exit(0)
		}

		os.Exit(1)
	}

	if len(os.Args) > 3 && os.Args[3] == "debug" {
		line := []byte("simple")
		pattern := "simple"

		fmt.Printf("Testing line: %q\n", string(line))
		fmt.Printf("Testing pattern: %q\n", pattern)

		result, err := matchLine(line, pattern)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}
		fmt.Printf("Result: %t\n", result)

		// Test with anchors
		pattern = "^simple$"
		fmt.Printf("Testing pattern with anchors: %q\n", pattern)

		result, err = matchLine(line, pattern)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}
		fmt.Printf("Result with anchors: %t\n", result)

		// Test nested groups case
		line2 := []byte("apple pie apple pie")
		pattern2 := "^((\\w+) (\\w+)) \\2 \\3$"
		fmt.Printf("\nTesting nested groups:\n")
		fmt.Printf("Line: %q\n", string(line2))
		fmt.Printf("Pattern: %q\n", pattern2)

		result2, err2 := matchLine(line2, pattern2)
		if err2 != nil {
			fmt.Printf("Error: %v\n", err2)
		}
		fmt.Printf("Result: %t\n", result2)

		// Test original problem
		line3 := []byte("apple pie is made of apple and pie. love apple pie")
		pattern3 := "^((\\w+) (\\w+)) is made of \\2 and \\3. love \\1$"
		fmt.Printf("\nTesting original problem:\n")
		fmt.Printf("Line: %q\n", string(line3))
		fmt.Printf("Pattern: %q\n", pattern3)

		result3, err3 := matchLine(line3, pattern3)
		if err3 != nil {
			fmt.Printf("Error: %v\n", err3)
		}
		fmt.Printf("Result: %t\n", result3)

		os.Exit(0)
	} else if len(os.Args) > 3 {
		pattern := os.Args[2]
		foundAll := false
		for i := 3; i < len(os.Args); i++ {
			filename := os.Args[i]

			f, err := os.Open(filename)

			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			defer f.Close()

			scanner := bufio.NewScanner(f)

			for scanner.Scan() {
				lineBytes := []byte(scanner.Text())
				ok, err := matchLine(lineBytes, pattern)
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				if ok {
					foundAll = true
					if len(os.Args) > 4 {
						fmt.Print(filename + ":")
					}

					fmt.Println(scanner.Text())
				}

			}

			if err := scanner.Err(); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}

		}
		if foundAll {
			os.Exit(0)
		}

		os.Exit(1)
	}

	pattern := os.Args[2]
	line, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: read input text: %v\n", err)
		os.Exit(2)
	}

	if len(line) >= 3 && line[0] == 0xEF && line[1] == 0xBB && line[2] == 0xBF {
		line = line[3:]
	}

	for len(line) > 0 && (line[len(line)-1] == '\n' || line[len(line)-1] == '\r') {
		line = line[:len(line)-1]
	}

	ok, err := matchLine(line, pattern)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}

	if !ok {
		os.Exit(1)
	}

	// default exit code is 0 which means success
}

func matchLine(line []byte, pattern string) (bool, error) {
	if utf8.RuneCountInString(pattern) == 0 {
		return true, nil
	}

	if strings.HasPrefix(pattern, "[") && strings.HasSuffix(pattern, "]") {
		pattern = pattern[1 : len(pattern)-1]

		if strings.HasPrefix(pattern, "^") {
			pattern = pattern[1:]
			return matchNegativeCharGroup(line, pattern)
		} else {
			return matchCharGroup(line, pattern)
		}
	}

	if strings.HasPrefix(pattern, "^") {
		if strings.HasSuffix(pattern, "$") {
			return matchStartEndLine(line, pattern[1:len(pattern)-1])
		}
		return matchStartLine(line, pattern[1:])
	}

	if strings.HasSuffix(pattern, "$") {
		return matchEndLine(line, pattern[:len(pattern)-1])
	}

	for i := 0; i < len(line); i++ {
		if ok, _ := matchCharLine(line[i:], pattern); ok {
			return true, nil
		}
	}

	return false, nil
}
