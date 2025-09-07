package main

import (
	"bufio"
	"log"
	"os"
)

func main() {
	logFile, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Ошибка открытия или создания файла", err)
	}
	defer logFile.Close()
	log.SetOutput(logFile)
	log.SetFlags(log.LstdFlags)
	scanner := bufio.NewScanner(os.Stdin)
	log.Println("Работает, введите exit для выхода")
	for {
		if !scanner.Scan() {
			break
		}
		text := scanner.Text()
		if text == "exit" {
			log.Println("Завершено")
			break
		}
		log.Println(text)
	}
	if err := scanner.Err(); err != nil {
		log.Println("Ошибка", err)
	}
}
