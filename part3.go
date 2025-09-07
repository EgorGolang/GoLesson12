package main

import (
	"encoding/json"
	"fmt"
	"github.com/xuri/excelize/v2"
	"log"
	"os"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	data, err := os.ReadFile("users.json")
	if err != nil {
		log.Fatalf("Ошибка чтения файла: %v", err)
	}

	var users []User
	if err := json.Unmarshal(data, &users); err != nil {
		log.Fatalf("Ошибка парсинга JSON: %v", err)
	}

	f := excelize.NewFile()
	sheet := "Sheet1"
	f.SetCellValue(sheet, "A1", "Name")
	f.SetCellValue(sheet, "B1", "Age")
	for i, user := range users {
		row := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), user.Name)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), user.Age)
	}

	if err := f.SaveAs("report.xlsx"); err != nil {
		log.Fatalf("Ошибка сохранения Excel-файла: %v", err)
	}

	fmt.Println("Данные успешно записаны в report.xlsx")
}
