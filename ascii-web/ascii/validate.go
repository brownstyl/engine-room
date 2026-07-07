package ascii

import (
	"fmt"
)

func ValidateInput(input string) error {
	if input == "" {
		return nil
	}

	for i, ch := range input {
		if ch < 32 || ch > 126 {
			return fmt.Errorf("Cannot render %q (ASCII %d) on line %v", ch, ch, i)
		}
	}
	return nil

}