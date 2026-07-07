package ascii

import (
	"os"
	"fmt"
	"strings"
)

func LoadBanner(banner string) (map[rune][]string, error) {
	filename := "banners/" + banner 

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("an error occured", err)
	}

	lines := strings.Split(string(data), "\n")

	if len(lines) != 855 {
		return nil, fmt.Errorf("lines cannot be less or greater than %v", len(lines))
	}

	ban := map[rune][]string{}

	for ch := rune(32); ch <= 126; ch++ {

		start := int(ch-' ') *9+1 
		end := start+8

		ban[ch]= lines[start:end]
	}
	return ban,nil
}