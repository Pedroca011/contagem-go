package main

import "fmt"

func main() {

	fmt.Println("Number divisible by 3:")
	for number := 1; number <= 100; number++ {
		if number%3 == 0 {
			fmt.Println(number)
		}
	}

}
