package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"
)

func main() {
	timeLimit := flag.Int("limit", 30, "time limit for the quiz in seconds")
	flag.Parse()

	file, err := os.Open("problems.csv")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()

	r := csv.NewReader(file)
	lines, err := r.ReadAll()
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("You have %d seconds. Press Enter to start...", *timeLimit)
	fmt.Scanln()

	var correct int
	for i, line := range lines {
		fmt.Printf("Problem #%v: %v\n", i+1, line[0])
		var answer string
		fmt.Scanln(&answer)
		if answer == line[1] {
			correct++
			fmt.Println("correct answer")
		} else {
			fmt.Println("wrong answer!!!")
		}
	}
	fmt.Printf("correct answers: %d\n", correct)
}
