package printers

import (
	"encoding/json"
	"fmt"
	"log"
	"studentStruct/models"
)

type ConsoleJSONPrinter int

func (p *ConsoleJSONPrinter) PrintStudent(s *models.Student) {
	str, err := json.MarshalIndent(s, " ", " ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(str))
}
