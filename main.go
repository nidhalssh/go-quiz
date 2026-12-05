package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("problems.csv")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("These are the files %v\n", file)
	defer file.Close()

	r := csv.NewReader(file)
	lines, err := r.ReadAll()
	if err != nil {
		fmt.Println(err)
	}
	for i, line := range lines {
		fmt.Printf("Problem #%v:%v\n", i+1, line[0])
	}

}
