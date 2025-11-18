package printers

import (
	"fmt"
	"studentStruct/models"
)

type ConsolePrinter int

func (p *ConsolePrinter) PrintStudent(s *models.Student) {
	fmt.Println(s.GetFormatedResult())
}
