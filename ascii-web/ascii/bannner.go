package ascii

import (
	"os"
	"strings"
	"fmt"
)

func LoadBanner(banner string) (map[rune][]string, error) {
	filename := "banners/" +banner

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("Errorr occured while reading file", err)
		
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) != 855 {
		return nil, fmt.Errorf("Lines Cannot Be More Or Less than %q", len(lines))
	}

	ban := map[rune][]string{}
	for ch := rune(32); ch <= 126; ch++ {
		start := int(ch-32) *9+1
		end :=  start +8

		ban[ch] = lines[start:end]
	}
	return ban, nil
}