package main

import "fmt"

func opredelenie(names []string) map[string]int {
	schet := make(map[string]int)
	for _, v := range names {
		schet[v]++
	}
	return schet
}

func main() {
	people := map[string]int{
		"Alex":  18,
		"Oleg":  20,
		"Anton": 54,
	}
	fmt.Println(people)

	slice := []string{"Alex", "Oleg", "Mike", "Oleg", "Ivan", "Alex", "Donald", "Alex"}
	fmt.Println(opredelenie(slice))
}
