// Write a function that validates that all characters in a string are supported

// Not all characters exist in the banner files. Only printable ASCII characters (codes 32–126) are supported. Write a function that checks whether every rune in the input string is within that range. If an unsupported character is found, return its value and an error describing the problem.
// func ValidateInput(s string) (rune, error)
// examples
// ValidateInput("Hello!")
// →
// 0, nil (all chars valid)
// ValidateInput("héllo")
// →
// 'é', error("unsupported character: é")
// ValidateInput("\x01hi")
// →
// '\x01', non-nil error
// ValidateInput("")
// →
// 0, nil
// Return on the first invalid character found  do not collect all errors. The function should work correctly for multi-byte UTF-8 runes (Go's range loop handles this automatically).
// hide hint
// Use `for _, r := range s` to iterate runes. Check `r < 32 || r > 126`. If the condition is true, return r and fmt.Errorf("unsupported character: %c", r). Return 0, nil if the loop completes.

// ascii-art/
// │
// ├── go.mod
// │
// ├── main.go
// │
// ├── banner.go // LoadBanner()
// ├── render.go // RenderLine()
// ├── validate.go // ValidateInput()
// ├── split.go // SplitInput()
// │
// ├── banner_test.go // tests for LoadBanner()
// ├── render_test.go // tests for RenderLine()
// ├── validate_test.go // tests for ValidateInput()
// ├── split_test.go // tests for SplitInput() ← your test file here
// │
// ├── standard.txt
// ├── shadow.txt
// └── thinkertoy.txt

package main

import "fmt"

func ValidateInput(s string) (rune, error) {
	if len(s) == 0 {
		return 0, nil
	}

	for _, ch := range s {
		if ch < 32 || ch > 126 {
			return ch, fmt.Errorf("character cannot exceed limited printaable characters.")
		}
	}
	return 0, nil
}
