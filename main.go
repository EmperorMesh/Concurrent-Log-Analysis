package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
)

func main() {
	
	logFile := "C:\\Users\\USER\\Documents\\go\\log.txt"
	keywords := []string{"info", "error", "debug"}
	keywordCounts := make(chan map[string]int, len(keywords))

	var wg sync.WaitGroup

	file, err := os.Open(logFile)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineChan := make(chan string)

	go func() {
		for scanner.Scan() {
			lineChan <- scanner.Text()
		}
		close(lineChan)
	}()

	
	numWorkers := 5
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(lineChan, keywords, keywordCounts, &wg)
	}

	go func() {
		wg.Wait()
		close(keywordCounts)
	}()

	counts := make(map[string]int)
	for count := range keywordCounts {
		for keyword, freq := range count {
			counts[keyword] += freq
		}
	}

	
	sortedCounts := make([][2]string, 0)
	for keyword, freq := range counts {
		sortedCounts = append(sortedCounts, [2]string{keyword, fmt.Sprintf("%d", freq)})
	}
	sort.Slice(sortedCounts, func(i, j int) bool {
		return sortedCounts[i][1] > sortedCounts[j][1]
	})

	
	fmt.Println("Keyword Frequency:")
	for _, count := range sortedCounts {
		fmt.Printf("%s: %s\n", count[0], count[1])
	}
}

func worker(lineChan <-chan string, keywords []string, keywordCounts chan<- map[string]int, wg *sync.WaitGroup) {
	defer wg.Done()
	counts := make(map[string]int)
	for line := range lineChan {
		for _, keyword := range keywords {
			if strings.Contains(strings.ToLower(line), keyword) {
				counts[keyword]++
			}
		}
	}
	keywordCounts <- counts
}