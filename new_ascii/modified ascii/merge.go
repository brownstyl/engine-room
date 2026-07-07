package main

func MergeBanners(first map[rune][]string, priority map[rune][]string) map[rune][]string {
	res := make(map[rune][]string)

	for i, ch := range first {
		res[i] = ch
	}
	for c, j := range priority {
		res[c] = j
	}
	return res
}
