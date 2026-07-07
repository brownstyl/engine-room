package ascii

import (
	"strings"
)


func SplitInput(input string)[]string {
	if strings.Contains(input, "\n") {
		return strings.Split(input, "\n")
	}
	return strings.Split(input, "\\n")
}