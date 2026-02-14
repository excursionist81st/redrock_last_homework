package routers

import (
	"homework/api"

	"github.com/cloudwego/hertz/pkg/app/server"
)

func InitUserRouters(h *server.Hertz) {
	userGroup := h.Group("/user")
	userGroup.POST("/register", api.User_Create)
	userGroup.POST("/login", api.User_Login)
	userGroup.POST("/refresh", api.Token_Refresh)
	userGroup.GET("/profile", api.UserInfo_Get)
	userGroup.DELETE("/account", api.User_Delete)
}
