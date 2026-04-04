package initialize

import (
	"jhi/src/global"
	"jhi/src/internal/logger"
)

func InitLogger() {
	global.Log = logger.NewLogger(&global.Config.Log)
}
