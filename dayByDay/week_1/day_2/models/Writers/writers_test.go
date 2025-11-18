package Writers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"studentStruct/models"
)

func TestYAMLFileWriter_Write(t *testing.T) {
	// Create a temporary directory for the test
	tempDir, err := os.MkdirTemp("", "test-yaml-writer")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	writer := NewYamlFileWriter(tempDir)
	student := models.NewStudent("Test", 10)
	student.AddSubjectMarks(models.Maths, 80)

	writer.Write(&student)

	// Check if the file was created
	filePath := filepath.Join(tempDir, student.Name+".yaml")
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Fatalf("Expected file to be created at %s, but it was not", filePath)
	}

	// Read the content of the created file
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	expected := student.AsYAML()
	if strings.TrimSpace(string(content)) != strings.TrimSpace(expected) {
		t.Errorf("Expected output:\n%s\nGot:\n%s", expected, string(content))
	}
}

func TestJSONFileWriter_Write(t *testing.T) {
	// Create a temporary directory for the test
	tempDir, err := os.MkdirTemp("", "test-json-writer")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	writer := NewJSONFileWriter(tempDir)
	student := models.NewStudent("Test", 10)
	student.AddSubjectMarks(models.Maths, 80)

	writer.Write(&student)

	// Check if the file was created
	filePath := filepath.Join(tempDir, student.Name+".json")
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Fatalf("Expected file to be created at %s, but it was not", filePath)
	}

	// Read the content of the created file
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	expected := student.AsJSON()
	if strings.TrimSpace(string(content)) != strings.TrimSpace(expected) {
		t.Errorf("Expected output:\n%s\nGot:\n%s", expected, string(content))
	}
}
