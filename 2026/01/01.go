package main

import (
	"fmt"
	"sort"
	"os"
	"log"
	"bufio"
	"strconv"
)

func main(){
	fmt.Println("AOC 2026 - 01")
	
	counts := make(map[int]int)

	filePath := "01.txt"
    file, err := os.Open(filePath)
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()

    fmt.Println("Reading file line by line:")

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        line := scanner.Text()
				n, _ := strconv.Atoi(line)
				counts[n]++ // add one occurrence
    }

    if err := scanner.Err(); err != nil {
        log.Fatal(err)
    }

keys := make([]int, 0, len(counts))
for k := range counts {
	keys = append(keys, k)
}

sort.Slice(keys, func(i, j int) bool {
	return counts[keys[i]] < counts[keys[j]]
})

		fmt.Println(keys)
}
