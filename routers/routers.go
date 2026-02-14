package routers

import (
	"github.com/cloudwego/hertz/pkg/app/server"
)

func InitRouters(h *server.Hertz) {
	InitUserRouters(h)
	InitHomeworkRouters(h)
	InitSubmissionRouters(h)
}
