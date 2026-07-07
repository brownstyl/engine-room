package main

// func StackTwo(top []string, bottom []string) []string {
// 	res := make([]string, len(top)+len(bottom))
// 	copy(res, top)
// 	copy(res[len(top):], bottom)

// 	return res
// }

//	func StackTwo(top []string, bottom []string) []string {
//		return append(top, bottom...)
//	}
func StackTwo(top []string, bottom []string) []string {
	// res := make([]string, len(top)+len(bottom))
	// copy(res, top)
	// copy(res[len(top):], bottom)
	// return res

	res := make([]string, len(top)+len(bottom))
	copy(res, top)
	copy(res[len(top):], bottom)

	return res
}
