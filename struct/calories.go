package main 

import (
	"fmt"

)

type Exercise struct{
	Name string
	CaloriesBurned float64
}

type Workstation struct{
	exercise []Exercise
}

func (w *Workstation) TotalCalories() float64 {
	var result float64 = 0.0

	for _, calories := range w.exercise {
		result += calories.CaloriesBurned
	}
	return result
}

func main() {
	exercises := []Exercise{Exercise{
		Name:"Running", 
		CaloriesBurned:300.5,
		},{

		Name:"pushups", 
		CaloriesBurned:50.0,
		},{

		Name:"cycling", 
		CaloriesBurned:200.25,
		},

	}

	station := Workstation{
		exercise: exercises,
	}
	total := station.TotalCalories() 
	fmt.Println(total)

}