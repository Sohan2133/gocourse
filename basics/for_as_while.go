package basics

import "fmt"

func main() {

	i := 1
	for i <= 5 {
		fmt.Println("Iteration number:", i)
		i++
	}
	// for as while loop with break statment
	sum := 0
	for {
		sum += 10
		fmt.Println("summation is :", sum)
		if sum >= 50 {
			break
		}
	}

	num := 1
	for num <= 10 {
		if num%2 == 0 {
			num++
			continue
		}
		fmt.Println("Odd number is", num)
		num++
	}

}
