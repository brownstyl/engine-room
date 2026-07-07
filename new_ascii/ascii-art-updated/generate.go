// Write a function that produces the full program output for a given input and banner

// This is the core orchestration function. Given a raw input string (which may contain literal \n sequences) and a banner map, return the complete ASCII art output as a single string, exactly as it should be printed to stdout. This means combining SplitInput, RenderLine, and correct newline handling all in one place.
// func GenerateArt(input string, banner map[rune][]string) string
// examples
// GenerateArt("", banner)
// →
// "" (empty string, no output)
// GenerateArt("\n", banner)
// →
// "\n" (one blank line)
// GenerateArt("Hi", banner)
// →
// 8 lines of art, each ending with \n
// GenerateArt("A\nB", banner)
// →
// 8 lines for A + 8 lines for B, with no extra blank between
// GenerateArt("A\n\nB", banner)
// →
// 8 lines for A + 1 blank line + 8 lines for B
// An empty segment (from a \n\n) must produce exactly one blank line — not 8 blank lines. An empty overall input produces no output at all. This distinction is the most commonly failed case.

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
// ├── generate.go // Generate()
// │
// ├── banner_test.go // tests for LoadBanner()
// ├── render_test.go // tests for RenderLine()
// ├── validate_test.go // tests for ValidateInput()
// ├── split_test.go // tests for SplitInput() ← your test file here
// ├── generate_test.go // tests for Generate()
// │
// ├── standard.txt
// ├── shadow.txt
// └── thinkertoy.txt

package main

import "strings"

func GenerateArt(input string, banner map[rune][]string) string {
	if input == "" {
		return ""
	}

	if strings.ReplaceAll(input, "\\n", "") == "" {
		return strings.Repeat("\n", len(input)/2)
	}

	line := SplitInput(input)

	var res []string
	for i, ch := range line {

		if ch == "" {
			if i == len(line)-1 {
				res = append(res, RenderLine("", banner)...)

			} else {
				res = append(res, "")

			}
			continue
		}
		if _, err := ValidateInput(ch); err != nil {
			return err.Error()
		}

		display := RenderLine(ch, banner)
		res = append(res, display...)
	}

	return strings.Join(res, "\n") + "\n"
}
