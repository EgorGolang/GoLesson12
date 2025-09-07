package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"unicode"
)

func main() {
	data, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Не смогли прочитать!", err)
		return
	}
	defer data.Close()
	var text strings.Builder
	scanner := bufio.NewScanner(data)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		if line != "" {
			text.WriteString(line + " ")
		}
	}

	textStr := strings.ToLower(text.String())
	kolvoslov := make(map[string]int)
	words := strings.FieldsFunc(textStr, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsPunct(r)
	})
	for _, word := range words {
		kolvoslov[word]++
	}
	outputFile, err := os.Create("output.csv")
	if err != nil {
		fmt.Println("Не смогли создать файл", err)
		return
	}
	defer outputFile.Close()
	writer := csv.NewWriter(outputFile)
	defer writer.Flush()
	for word, kolvoslov := range kolvoslov {
		err := writer.Write([]string{word, fmt.Sprintf("%d", kolvoslov)})
		if err != nil {
			fmt.Println("Не смогли записать в файл", err)
			return
		}
	}
}
