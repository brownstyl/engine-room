package main

import "fmt"

func ValidateBanner(banner map[rune][]string) error {
	if banner == nil {
		return fmt.Errorf("banner is nil")
	}

	if len(banner) != 95 {
		return fmt.Errorf("have %c as length of banner", len(banner))
	}

	for i, ch := range banner {
		if i < 32 || i > 126 {
			return fmt.Errorf("got %c and want %c", i, i)
		}

		if len(ch) != 8 {
			return fmt.Errorf("line %c is lower at %d", i, len(ch))
		}
	}
	return nil

}
