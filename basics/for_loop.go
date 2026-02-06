package main

import "fmt"

func main() {

	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}
	//iterate over collection
	numbers := []int{1, 2, 3, 4, 5, 6}

	for index, value := range numbers {
		fmt.Printf("Index: %d, value: %d\n", index, value)
	}
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue // continue the loop but skip the rest of the line/statement
		}
		fmt.Println("Odd number:", i)

		if i == 5 {
			break // break the loop
		}

	}
	fmt.Println("Here is the code for full Pyramid ")
	rows := 6
	//outer loop
	for i := 1; i <= rows; i++ {
		//inner loop for space before star
		for j := 1; j <= rows-i; j++ {
			fmt.Print(" ")
		}
		// inner loop for star
		for k := 1; k <= 2*i-1; k++ {
			fmt.Print("*")
		}

		fmt.Println()
	}
	fmt.Println("Here is the code of Diamond Shape")
	var rows1 int
	fmt.Print("Enter the Value of rows: ")
	fmt.Scan(&rows1)
	for i := 1; i <= rows1; i++ {
		for j := 1; j <= rows1-i; j++ {
			fmt.Print(" ")
		}
		for k := 1; k <= 2*i-1; k++ {
			fmt.Print("*")
		}
		fmt.Println()
	}

	for i := rows1 - 1; i >= 1; i-- {
		for j := 1; j <= rows1-i; j++ {
			fmt.Print(" ")
		}
		for k := 1; k <= 2*i-1; k++ {
			fmt.Print("*")
		}
		fmt.Println()
	}

}
