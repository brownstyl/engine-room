package main

import (
	"fmt"
)

type User struct {
	Name       string
	inactivity int
}

func RemoveinactiveUsers(users map[string]User) []string {
	var output []string
	for username, user := range users {

		//fmt.Println(username, user)

		if user.inactivity > 20 {
			delete(users, username)
			output = append(output, username)

		} else {
			fmt.Println("active users are...", username, user)
		}
	}
	return output
}

// func modification
func AddUser(users []string) []string {

	users = append(users, "mike")
	return users
}

func main() {

	users := []string{"John"}

	use := AddUser(users)

	fmt.Println(use)

	println()
	userss := map[string]User{
		"john": {
			Name:       "john",
			inactivity: 20,
		},
		"west": {
			Name:       "west",
			inactivity: 5,
		},
		"brown": {
			Name:       "brown",
			inactivity: 34,
		},
	}

	total_removed_users := RemoveinactiveUsers(userss)
	fmt.Println("User", total_removed_users, "Was Removed")

}
