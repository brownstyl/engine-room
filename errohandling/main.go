package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// variable declaration
var (
	ErrNotFound   = errors.New("file not found")
	ErrPermission = errors.New("permission denied")
	ErrTimeout    = errors.New("operation timed out")
)

//using struct

type myerror struct {
	code    int
	message string
}

// using struct
func (e myerror) Error() string {
	return fmt.Sprintf("code %v: %s", e.code, e.message)
}

// error.IS
func errors_is() error {
	_, err := os.ReadFile("example.txt")
	if err != nil {
		return fmt.Errorf("cannot access file: as file is missing %w", err)
	}

	return nil
}

func divide(a, b float64) (float64, error) {

	if b == 0 {
		//this create an error,you want to use on your own, storing that error on every err, you are using.
		return 0, errors.New("cannot divide by zero, try a number greater than 0")
	}
	return a / b, nil
}

func Findiduser(id int) (string, error) {
	if id <= 0 {
		return "", errors.New("id cannot be negative")
	}

	id = 42
	err := fmt.Errorf("user %d not found", id)
	fmt.Println(err) // user 42 not found

	return "ALICE", nil // nil = success
}

func getFile(name string) ([]byte, error) {
	if name == "" {
		return nil, ErrNotFound
	}
	if name == "secrete.txt" {
		return nil, ErrPermission
	}
	return []byte(name), nil

}

//wrapping an error

func Wrappingerror(path string) error {
	_, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("not available: %w", err)
	}
	return err
}

//panic and recover

func dividebyzero(a, b int) (result int, err5 error) {
	defer func() {
		if r := recover(); r != nil {
			err5 = fmt.Errorf("cannot divide by zero %v", err5)
		}

	}()

	return a / b, nil
}

//collecting multiple errors

func VlidateForm(name, email string, age int) error {
	var errs []error

	if name == "" {
		errs = append(errs, errors.New("name cannot be empty"))
	}
	if !strings.Contains(email, "@") {
		errs = append(errs, errors.New("email you provided is invalid"))
	}
	if age < 0 {
		errs = append(errs, errors.New("age must be non-negative"))
	}
	return errors.Join(errs...)
}

func main() {
	//collevting multiple err
	err6 := VlidateForm("gabby", "brown@gmail.com", 51)
	if err6 != nil {
		fmt.Println(err6)
	}
	//fmt.Println(err6)

	result, err5 := dividebyzero(10, 0)
	if err5 != nil {
		fmt.Println(err5)
	}
	println(result)

	err4 := errors_is()
	if errors.Is(err4, os.ErrNotExist) {
		fmt.Println("error was found: the file is missing.")
	}

	//wrapped error
	err3 := Wrappingerror("standard.txt")
	unwrap := errors.Unwrap(err3)
	//unwrapping it
	fmt.Println(unwrap)

	//using struct
	var err error = myerror{code: 404, message: "not found"}
	fmt.Println(err)

	//targeting errors and handling them explicitly.
	data, err := getFile("secrete.txt")
	switch err {
	case ErrPermission:
		fmt.Println("ACCESS DENIED")
	case ErrNotFound:
		fmt.Println("cannot read file as the system can't find it.")
	default:
		fmt.Println(data)
	}

	//fmt.errorf styled error
	filename := "jason.txt"
	_, err1 := os.ReadFile(filename)
	if err1 != nil {

		err1 = fmt.Errorf("failed to read %s: %v", filename, err1)
		fmt.Println(err1)

	}

	//finding user

	name, err := Findiduser(1)

	if err != nil { // nil means everything is fine
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Println(name) // Found: Alice

	//division, handling error
	_, err = divide(50, 0)
	if err != nil {
		fmt.Println("Error:", err)

	}
	//fmt.Println(data)

	//reading from a file.
	read, err := os.ReadFile("helo.go")
	if err != ErrNotFound {
		fmt.Println(ErrNotFound)
		return
	}
	fmt.Println(read)

}
