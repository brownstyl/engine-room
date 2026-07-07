// Write a function that splits an input string on literal \n sequences

// The program receives arguments like "Hello\nThere" from the command line. The \n here is a two-character sequence (backslash + n), not a real newline byte. Write a function that splits the input on "\n" and returns the resulting segments as a slice of strings.
// func SplitInput(input string) []string
// examples
// SplitInput("Hello\nThere")
// →
// ["Hello", "There"]
// SplitInput("Hello\n\nThere")
// →
// ["Hello", "", "There"]
// SplitInput("\nHello")
// →
// ["", "Hello"]
// SplitInput("Hello")
// →
// ["Hello"]
// SplitInput("")
// →
// [""]
// Do NOT use a real newline byte (\x0A) as the split delimiter. The input is always the literal two-character sequence backslash-n as typed in the shell.
// hide hint
// Use strings.Split(input, "\\n")  that's a raw backslash followed by n. In Go source, the string literal is `"\n"` but you're splitting on the two characters `\` and `n`, so write strings.Split(input, `\n`) using a raw string literal, or strings.Split(input, "\\n").

// ascii-art/
// │
// ├── go.mod
// │
// ├── main.go
// │
// ├── banner.go // LoadBanner()
// ├── render.go // RenderLine()
// ├── split.go // SplitInput()
// │
// ├── banner_test.go // tests for LoadBanner()
// ├── render_test.go // tests for RenderLine()
// ├── split_test.go // tests for SplitInput() ← your test file here
// │
// ├── standard.txt
// ├── shadow.txt
// └── thinkertoy.txt

package main

import "strings"

func SplitInput(input string) []string {
	return strings.Split(input, "\\n")
}
