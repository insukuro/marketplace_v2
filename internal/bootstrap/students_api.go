package bootstrap

import (
	server "github.com/Domenick1991/marketplace_v2/internal/api/student_service_api"
	"github.com/Domenick1991/marketplace_v2/internal/services/studentsService"
)

func InitStudentServiceAPI(studentService *studentsService.StudentService) *server.StudentServiceAPI {
	return server.NewStudentServiceAPI(studentService)
}
