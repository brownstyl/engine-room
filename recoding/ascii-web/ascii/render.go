package ascii

func RenderLine(input string, banner map[rune][]string) []string {
	var res []string

	for i := 0; i < 8; i++ {
		re1 := ""

		for _, ch := range input {
			re1 += banner[ch][i]
		}
		res = append(res, re1)
	}
	return res
}