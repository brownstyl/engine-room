package main

func StackAll(block [][]string) []string {
	res := []string{}

	for _, ch := range block {
		res = StackTwo(res, ch)
	}
	return res
}
