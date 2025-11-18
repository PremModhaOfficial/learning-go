package main

import (
	"math/rand"

	"studentStruct/models/Writers"
	"studentStruct/models/printers"

	"studentStruct/models"
)

func main() {
	stds := make([]models.Student, 0)

	stds = append(stds, models.NewStudent("Prem", 11))
	stds = append(stds, models.NewStudent("1", 2))

	for i := range stds {
		randomMarks(&stds[i])
	}

	printer := printers.ConsoleJSONPrinter(0)
	writer := Writers.NewJSONFileWriter("./out/")

	for _, s := range stds {
		printer.PrintStudent(&s)
		writer.Write(&s)
	}
}

func randomMarks(s *models.Student) {
	subs := []models.Subject{
		models.Maths, models.Physics, models.ComputerScience,
	}

	for _, sub := range subs {
		s.SubjectMarsk[sub] = models.Marks(rand.Int()) % 100
	}
}
