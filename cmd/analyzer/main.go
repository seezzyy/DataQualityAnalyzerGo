package main

import (
	"fmt"
	"os"

	"data-quality-analyzer-go/internal/analyzer"
)

func main() {
	file, err := os.Open("testdata/sample.csv")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()

	records, err := analyzer.ReadCSV(file)
	if err != nil {
		fmt.Println(err)
		return
	}

	result := analyzer.Analyze(records)
	fmt.Printf("%+v\n", result)
}
