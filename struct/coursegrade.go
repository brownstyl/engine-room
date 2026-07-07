package main

import (
	"fmt"
)

type Course struct{
	Name string
	Grade float64
}

type ReportCard struct{
	Classes []Course
}

func (r *ReportCard) CalculateTotal() float64 {
	var res float64 = 0.0

	for _, class := range r.Classes {
		res += class.Grade
	}
	cal := float64(len(r.Classes))

	return res / cal
}

func main() {
	courses := []Course{Course{Name:"gabby", Grade:3.5,}}

	Report := ReportCard{
		Classes: courses,
	}
	 total := Report.CalculateTotal()

	fmt.Println(total)

}