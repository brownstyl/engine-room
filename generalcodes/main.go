 package main

// import (
// 	"fmt"
// 	"io"
// 	"net"
// 	"os"
// 	"time"
// )

// func main() {
// 	go startserver()
// 	time.Sleep(50 * time.Millisecond)

// 	data, err := net.Dial("tcp", "localhost:8080")
// 	if err != nil {
// 		fmt.Println("an error occured", err)
// 		os.Exit(1)
// 	}
// 	defer data.Close()

// 	httprequest := "GET / HTTP/1.1\r\n" +
// 		"Host: brownstyl.com\r\n" +
// 		"Connection: Closed\r\n\r\n"

// 	_, err = data.Write([]byte(httprequest))
// 	if err != nil {
// 		fmt.Println("could'nt send request")
// 	}
// 	response, err := io.ReadAll(data)
// 	if err != nil {
// 		fmt.Println("error occured, while apttempting to read from the server", err)
// 	}
// 	fmt.Println(string(response))

// }

// func startserver() {
// 	listener, err := net.Listen("tcp", ":8080")
// 	if err != nil {
// 		fmt.Println("Oops something's wrong", err)
// 	}
// 	defer listener.Close()
// 	for {

// 		conn, err := listener.Accept()
// 		if err != nil {
// 			fmt.Println("cannot accept new clients")
// 		}



// 		httpresponse := "HTTP /1.1 200 OK\r\n" +
// 			"Content-Type: text/plain\r\n" +
// 			"Successful: we have recieved your request" +
// 			"Connection: Close\r\n\r\n"
// 	}

// }

// func startserver() {
// 	Listener, err := net.Listen("tcp", "localhost:8080")
// 	if err != nil {
// 		fmt.Println("an error occured", err)
// 	}

// 	defer Listener.Close()
// 	for {
// 		conn, err := Listener.Accept()
// 		if err != nil {
// 			fmt.Println("error occured while trying to accept connection", err)
// 		}
// 		defer conn.Close()

// 		buffer := make([]byte, 1024)

// 		network, _ := conn.Read(buffer)
// 		fmt.Println("[server] recieved your request:\n", string(buffer[:network]))

// 		// Fixed: Changed "Connnection" to "Connection"
// 		httprespose := "HTTP/1.1 200 OK\r\n" +
// 			"Content-Type: text/plain\r\n" +

// 			"Success!: connected successfully as our server has recieved your request." +
// 			"Connection: close\r\n\r\n"

// 		conn.Write([]byte(httprespose))
// 	}
// }
