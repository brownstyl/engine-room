package ascii

import (
	"strings"
)

func GenerateArt(input string, banner map[rune][]string) (string, error) {
	if input == "" {
		return "",  nil
	}

	lines := SplitInput(input)
	
	var res []string

	for _, ch := range lines {
		if ch == "" {
			res = append(res, "")
			continue
		}


		if err := ValidateInput(ch); err != nil {
			return "", err
		}
		renderer := RenderLine(ch, banner)
		res = append(res, renderer...)
	}
	return strings.Join(res, "\n")+"\n", nil
}