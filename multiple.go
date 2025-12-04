package main

import "fmt"

func multiple() {

	for number := 1; number <= 100; number++ {
		if number%3 == 0 {
			fmt.Println("Pin")
		} else if number%5 == 0 {
			fmt.Println("Pan")
		} else {
			fmt.Println(number)
		}

	}
}
