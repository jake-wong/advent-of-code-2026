package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var ids []int
	for scanner.Scan() {
		text := scanner.Text()
		id, err := strconv.Atoi(text)
		if err != nil {
			panic(err)
		}
		ids = append(ids, id)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	mostCommonProduct := MostCommonProduct(ids)
	fmt.Printf("Most common product: %d\n", mostCommonProduct)

	leastCommonProduct := LeastCommonProduct(ids)
	fmt.Printf("Least common product: %d", leastCommonProduct)
}
