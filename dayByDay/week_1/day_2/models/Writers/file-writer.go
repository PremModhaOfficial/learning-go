package Writers

import "studentStruct/models"

const perm = 0o777

// FileWriter auto infer names based on the student Name
type FileWriter interface {
	Write(s *models.Student)
}
