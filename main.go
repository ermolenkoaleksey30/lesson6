package main

import "fmt"

func ydvoit(numbers ...int) []int {
	newslice := make([]int, len(numbers))

	for i, v := range numbers {
		newslice[i] = v * 2
	}

	return newslice
}

func main() {
	arr := [5]int{1, 2, 3, 4, 5}
	slice := []int{1, 2, 3, 4, 5}

	slice1 := []int{1, 2, 3, 4, 5}
	slice2 := []int{6, 7, 8, 9, 10}

	slice1 = append(slice1, slice2...)

	fmt.Println(arr)
	fmt.Println(ydvoit(slice...))
	fmt.Println(slice1)
}
