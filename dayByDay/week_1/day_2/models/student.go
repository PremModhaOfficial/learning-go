// Package models
package models

import (
	"encoding/json"
	"fmt"

	"go.yaml.in/yaml/v4"
)

type (
	SubjectMarsk map[Subject]Marks
	Subject      string
	Marks        uint8
)

func NewStudent(name string, standard uint8) Student {
	return Student{
		Name:         name,
		Standard:     standard,
		SubjectMarsk: make(SubjectMarsk),
	}
}

func (s *Student) AddSubjectMarks(subject Subject, mark Marks) {
	s.SubjectMarsk[subject] = mark
}

const (
	Maths           Subject = "Math"
	ComputerScience Subject = "Computer-Science"
	Physics         Subject = "Physics"
)

type Student struct {
	Name     string
	Standard uint8

	SubjectMarsk
}

func (s *Student) GetFormatedResult() string {
	result, avg := s.CalculateResult()

	return fmt.Sprintf(`

Student: %v
Marks:   %v
Result:  %v
Marks:   %v`, s.Name, s.GetMarksAsJSON(), result, avg)
}

func (s *Student) AsYAML() string {
	yml, _ := yaml.Marshal(s)

	return string(yml)
}

func (s *Student) AsJSON() string {
	js, _ := json.Marshal(s)

	return string(js)
}

func (s *Student) GetMarksAsJSON() string {
	js, _ := json.MarshalIndent(s.SubjectMarsk, "         ", "  ")

	JSONMarks := string(js)

	return JSONMarks
}

func (s *Student) CalculateResult() (result string, avg Marks) {
	if len(s.SubjectMarsk) == 0 {
		return "FAILED", 0
	}

	for _, subs := range s.SubjectMarsk {
		avg += subs
	}

	avg = (avg / Marks(len(s.SubjectMarsk)))

	if avg >= 35 {
		result = "PASSED"
	} else {
		result = "FAILED"
	}

	return
}
