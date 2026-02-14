package routers

import (
	"homework/api"

	"github.com/cloudwego/hertz/pkg/app/server"
)

func InitHomeworkRouters(h *server.Hertz) {
	homeworkGroup := h.Group("/homework")
	homeworkGroup.POST("", api.HomeWork_Post)
	homeworkGroup.GET("", api.Homework_Get)
	homeworkGroup.GET("/:id", api.Homework_Info_Get)
	homeworkGroup.PUT("/:id", api.Homework_Update)
	homeworkGroup.DELETE("/:id", api.Homework_Delete)
}
