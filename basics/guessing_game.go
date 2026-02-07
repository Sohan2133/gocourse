// Guessing game in Go
package basics

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	source := rand.NewSource(time.Now().Unix())
	random := rand.New(source)
	target := random.Intn(100) + 1
	fmt.Println("Welcome to the Guessing Game!")
	fmt.Println("I have selected a number between 1 and 100")
	var guess int
	for {
		fmt.Println("Please input your guess:")
		fmt.Scanln(&guess)
		if guess == target {
			fmt.Println("Congratulations! You have successfully guessed the number!")
			break
		} else if guess > target {
			fmt.Println("Your guess is too high, please try again")

		} else {
			fmt.Println("Your guess is too low, please try again")

		}
	}

}
