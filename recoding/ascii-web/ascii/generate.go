package ascii

import (
	"strings"
)

func GenerateArt(input string, banner map[rune][]string) string {
	if input == "" {
		return ""
	}

	lines := SplitInput(input)

	var res []string 

	for _, ch := range lines {

		if ch == "" {

			res = append(res, "")
			continue
		}

		display := RenderLine(ch, banner)

		res = append(res, display...)
	}
	return strings.Join(res ,"\n") + "\n"
}