package main

import "fmt"

func greet(name string) string {
	return "Hello," + name + "."
}

func isAdult(age int) bool {
	if age >= 20 {
		return true
	}
	return false
}

func main() {
	for {
		fmt.Println("1. Say hello")
		fmt.Println("2. Show age")
		fmt.Println("3. Play game")
		fmt.Println("4. Exit")
		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			{
				var name string
				fmt.Println("Enter your name:")
				fmt.Scanln(&name)

				message := greet(name)
				fmt.Println(message)
			}
		case 2:
			{
				var age int
				fmt.Println("Enter your age:")
				fmt.Scanln(&age)

				if isAdult(age) {
					fmt.Println("You are an adult.")
				} else {
					fmt.Println("You are a minor.")
				}
			}
		case 3:
			{
				var guess int
				answer := 7

				for {
					fmt.Scanln(&guess)
					if guess < answer {
						fmt.Println("Too low!")
					} else if guess > answer {
						fmt.Println("Too high!")
					} else {
						fmt.Println("Correct!")
						break
					}
				}
			}
		default:
			return
		}
	}
}
