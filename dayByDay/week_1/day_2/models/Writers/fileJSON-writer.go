package Writers

import (
	"os"
	"studentStruct/models"
)

type JSONFileWriter struct {
	Path string
}

func NewJSONFileWriter(path string) JSONFileWriter {
	return JSONFileWriter{
		Path: path,
	}
}

func (w JSONFileWriter) Write(s *models.Student) {
	os.MkdirAll(w.Path, 0o666)

	os.WriteFile(w.Path+"/"+s.Name+".json", []byte(s.AsJSON()), perm)
}
