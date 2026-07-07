package main

import (
	"strings"
)

func PadArtRows(rows []string, width int) []string {
	if width <= 0 {
		return rows
	}
	res := make([]string, len(rows))
	for i, v := range rows {
		padding := width - len(v)
		if padding > 0 {
			res[i] = v + strings.Repeat(" ", padding)
		} else {
			res[i] = v
		}
	}
	return res
}
func art(rows []string, width int) []string {
	if width <= 0 {
		return rows
	}
	res := make([]string, len(rows))
	for i, ch := range rows {
		pad := width - len(rows)
		if pad > 0 {
			res[i] = ch + strings.Repeat(" ", pad)
		}else {
			res[i] = ch
		}
	}

	return res
}