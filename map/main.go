package main

import (
	"fmt"
)

type Student struct {
	Name string
	Age  int
}

func mapping2() {

	students := map[string]Student{
	"john": {
		Name: "John",
		Age: 20,
	},
	"mary": {
		Name: "Mary",
		Age: 18,
	},
 	}
	fmt.Println(students["john"].Age)
}

 

func maping() {
	//short  declaraion of map.
	scores := map[string]int{
	"John": 90,
	"Mary": 85,
	"Gabriel": 100,
	}
	//accessing the data using their key representation.
	fmt.Println(scores["John"])
	fmt.Println(scores["Gabriel"])
}

func TwoValueForm() {
	scores := map[string]int{
	"John": 90,
	"Mary": 85,
}
for key,_ := range scores {
		if key == "John" {
			fmt.Println("John exists")
		}else{

		if key != "Gabriel"{
			fmt.Println("Gabriel doesn't exist.")
		}
	}
	}
}

func Validate() {
	scores := map[string]int{
	"John": 90,
	"Mary": 85,
	}

	_, ok := scores["John"]
	if !ok {
		fmt.Println("John is not available")
	}else{
		fmt.Println("John is available")

	}
	_, okey := scores["Gabriel"]
	if !okey{
		fmt.Println("Gabriel is not available")
	}else {
		fmt.Println("Gabriel is available")

	}

	}

func AddOrUpdateScore(scores map[string]int, name string, score int) {
	scores[name]= score
	
}


func main() {
	scores := map[string]int{
	"John": 90,
	"Mary": 85,
	}
	
	AddOrUpdateScore(scores, "John", 100)
	AddOrUpdateScore(scores, "Gabriel", 50)
	
	for key, value := range scores {
		fmt.Printf("%s : %v\n", key, value)
	}
	



	//maping()
	//mapping2()
	//TwoValueForm()
	//Validate()

}