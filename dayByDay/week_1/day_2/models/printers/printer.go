package printers

import "studentStruct/models"

type printer interface {
	PrintStudent(s *models.Student)
}
