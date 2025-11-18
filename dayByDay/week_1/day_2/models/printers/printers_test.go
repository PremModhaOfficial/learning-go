package printers

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"studentStruct/models"
)

func TestConsolePrinter_PrintStudent(t *testing.T) {
	// Redirect stdout to a buffer
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printer := ConsolePrinter(0)
	student := models.NewStudent("Test", 10)
	student.AddSubjectMarks(models.Maths, 80)
	printer.PrintStudent(&student)

	// Restore stdout
	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	io.Copy(&buf, r)

	expected := student.GetFormatedResult()
	if strings.TrimSpace(buf.String()) != strings.TrimSpace(expected) {
		t.Errorf("Expected output:\n%s\nGot:\n%s", expected, buf.String())
	}
}

func TestConsoleJSONPrinter_PrintStudent(t *testing.T) {
	// Redirect stdout to a buffer
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printer := ConsoleJSONPrinter(0)
	student := models.NewStudent("Test", 10)
	student.AddSubjectMarks(models.Maths, 80)
	printer.PrintStudent(&student)

	// Restore stdout
	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	io.Copy(&buf, r)

	var actualMap, expectedMap map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &actualMap)
	if err != nil {
		t.Fatalf("Failed to unmarshal actual JSON: %v", err)
	}
	err = json.Unmarshal([]byte(student.AsJSON()), &expectedMap)
	if err != nil {
		t.Fatalf("Failed to unmarshal expected JSON: %v", err)
	}

	if !reflect.DeepEqual(actualMap, expectedMap) {
		t.Errorf("Expected output:\n%s\nGot:\n%s", student.AsJSON(), buf.String())
	}
}
