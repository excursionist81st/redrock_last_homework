package routers

import (
	"homework/api"

	"github.com/cloudwego/hertz/pkg/app/server"
)

func InitSubmissionRouters(h *server.Hertz) {
	submissionGroup := h.Group("/submission")
	submissionGroup.POST("", api.Submission_Post)
	submissionGroup.GET("/my", api.MySubmission_List)
	submissionGroup.GET("/homework/:homework_id", api.AllSubmission_List)
	submissionGroup.PUT("/:id/review", api.Submission_Review)
	submissionGroup.PUT("/:id/excellent", api.Submission_Excellent)
	submissionGroup.GET("/excellent", api.Excellent_List)
}
