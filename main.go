package main

import "fmt"

func add(a, b int) int {
	return a + b
}

func delenit(a, b int) (int, int) {
	return a / b, a % b
}

func active(a, b int, oper func(int, int) int) int {
	return oper(a, b)
}

func main() {
	fmt.Println(add(10, 20))
	fmt.Println(delenit(50, 4))
	fmt.Println(active(10, 2, add))
}
