package main

import "fmt"

func main() {
	fmt.Println(UsedFunction())
}

func UsedFunction() string {
	return "hello from go_test"
}

func UnusedExportedFunction() string {
	return "this is never called anywhere"
}

func UnusedExportedFunction2() string {
	return "this is never called anywhere 2"
}

func AnotherUnusedFunction(x int) int {
	return x * 2
}

type UnusedExportedStruct struct {
	Name  string
	Value int
}

type UsedStruct struct {
	Message string
}
