package main

import (
	"fmt"
	"regexp"
	"strings"
)

func Fix(str string) string {
	s := strings.Join(strings.Fields(str), " ")

	re3 := regexp.MustCompile(`\s+([.,;:?!/])`)
	s = re3.ReplaceAllString(s, `$1`)

	re4 := regexp.MustCompile(`([.,;:?!/])([^\s+.,;:?!/])`)
	s = re4.ReplaceAllString(s, `$1 $2`)

	re := regexp.MustCompile(`'\s*(.*?)\s*'`)
	s = re.ReplaceAllString(s, `'$1'`)

	re1 := regexp.MustCompile(`"\s*(.*?)\s*"`)
	s = re1.ReplaceAllString(s, `"$1"`)

	s = regexp.MustCompile(`a\s+([aeiouhAEIOUH])`).ReplaceAllString(s, `an $1`)
	s = regexp.MustCompile(`A\s+([aeiouhAEIOUH])`).ReplaceAllString(s, `An $1`)
	s = regexp.MustCompile(`an\s+([^aeiouhAEIOUH])`).ReplaceAllString(s, `a $1`)
	s = regexp.MustCompile(`An\s+([^aeiouhAEIOUH])`).ReplaceAllString(s, `A $1`)

	return s
}

// func Handle(s string) string {

// 	return s
// }

func main() {
	str := `"     '     HELLO    , WORLD '    " `
	son := `"   hello  "`
	strv := `" WAIT    .   .    .   WHAT ?   !  "`
	soo := `"     BAMM   !    !     !   "`
	fmt.Println(Fix(str))
	fmt.Println(Fix(son))
	fmt.Println(Fix(strv))
	fmt.Println(Fix((soo)))
	fmt.Println(Fix(("HELLO ,A APPLE an ball")))

}
