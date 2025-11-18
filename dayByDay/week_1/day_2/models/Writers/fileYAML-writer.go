package Writers

import (
	"log"
	"os"
	"studentStruct/models"
)

type YAMLFileWriter struct {
	Path string
}

func (w YAMLFileWriter) Write(s *models.Student) {
	os.MkdirAll(w.Path, perm)

	err := os.WriteFile(w.Path+"/"+s.Name+".yaml", []byte(s.AsYAML()), perm)
	if err != nil {
		log.Fatal(err)
	}
}

func NewYamlFileWriter(s string) YAMLFileWriter {
	return YAMLFileWriter{
		Path: s,
	}
}
