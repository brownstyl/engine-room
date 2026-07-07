package main

import (
	"fmt"
	"net"
)

func main() {
	conn, err := net.Dial("started tcp", ":8080")
	if err != nil {
		fmt.Println(err)
	}
	defer conn.Close()
	

	httpresponse := "GET /"

	_, err = conn.Write([]byte(httpresponse))
	if err != nil {
		fmt.Println("error", err)
	}

}

