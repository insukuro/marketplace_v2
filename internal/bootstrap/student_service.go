package bootstrap

import (
	"context"

	"github.com/Domenick1991/marketplace_v2/config"
	"github.com/Domenick1991/marketplace_v2/internal/services/studentsService"
	"github.com/Domenick1991/marketplace_v2/internal/storage/pgstorage"
)

func InitStudentService(storage *pgstorage.PGstorage, cfg *config.Config) *studentsService.StudentService {

	return studentsService.NewStudentService(context.Background(), storage, cfg.StudentServiceSettings.MinNameLen, cfg.StudentServiceSettings.MaxNameLen)
}
