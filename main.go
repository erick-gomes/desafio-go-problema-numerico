package main

import "fmt"

func main() {
	for i := 1; i <= 100; i++ {
		if i%3 == 0 {
			fmt.Println("Esse é um múltiplo de 3:", i)
		}
	}
}
