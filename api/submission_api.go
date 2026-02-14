/*
错误说明：
0：成功
1----:user相关错误{
1--:create功能错误;2--:login功能错误,3--:token刷新功能错误,4---info获取功能错误,5--delete功能错误
}
2----:homework相关错误{
1--:post功能错误;2--:get功能错误;3--详细信息get功能错误;4--:update功能错误;5--:delete:功能错误
}
3----:submission相关错误{
1--:post功能错误;2--:mylist功能错误;3--:alllist功能错误;4--:review功能错误;5--:excellent更改功能错误;6--:excellent展示功能错误
}
-1---:数据库连接失败;-2---:RT检验错误;-3---:AT检验错误;-4---:AT刷新错误;-5---:AT获取错误;-6---:路径参数获取错误;-7---:权限有误;-8---:跨表相关错误
-01:结构体绑定失败;-02:数据创建失败;-03:令牌签发失败;-04:数据获取失败;-05:数据删除失败;-06:数据更新失败
*/
package api

import (
	"context"
	"errors"
	"homework/model"
	"homework/sv"
	"homework/utils"
	"strconv"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

func Submission_Post(_ context.Context, ctx *app.RequestContext) {
	var submission *model.Submission
	submission = &model.Submission{}
	err := ctx.Bind(submission)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("30101", err), "null"))
		return
	}
	at := ctx.GetHeader("Authorization")
	if string(at) == "" {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("35100", errors.New("AT为空值")), "null"))
		return
	}
	resp := sv.Submission_Post(string(at), submission)
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("提交成功")), map[string]interface{}{
		"id":           submission.Student_ID,
		"homework_id":  submission.Homework_ID,
		"is_late":      submission.Is_Late,
		"submitted_at": submission.Submitted_At,
	}))
}
func MySubmission_List(_ context.Context, ctx *app.RequestContext) {
	var submissions *model.MySubmission
	err := ctx.Bind(submissions)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("30201", err), "null"))
		return
	}
	at := ctx.GetHeader("Authorization")
	if string(at) == "" {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("35200", errors.New("AT为空值")), "null"))
		return
	}
	resp := sv.MySubmissions_List(string(at), submissions)
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("success")), submissions))
}
func AllSubmission_List(_ context.Context, ctx *app.RequestContext) {
	h_id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("36300", err), "null"))
		return
	}
	var submissions *model.Allsubmission
	submissions = &model.Allsubmission{}
	err = ctx.Bind(submissions)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("30301", err), "null"))
		return
	}
	at := ctx.GetHeader("Authorization")
	if string(at) == "" {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("35300", errors.New("AT为空值")), "null"))
		return
	}
	resp := sv.AllSubmissions_List(string(at), submissions, uint(h_id))
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("success")), submissions))
}
func Submission_Review(_ context.Context, ctx *app.RequestContext) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("36400", err), "null"))
		return
	}
	var review *model.Submission_Review
	review = &model.Submission_Review{}
	err = ctx.Bind(review)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("30401", err), "null"))
		return
	}
	review.ID = uint(id)
	at := ctx.GetHeader("Authorization")
	if string(at) == "" {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("35400", errors.New("AT为空值")), "null"))
		return
	}
	resp := sv.Submission_Review(string(at), review)
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("success")), review))
}
func Submission_Excellent(_ context.Context, ctx *app.RequestContext) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("36500", err), "null"))
		return
	}
	var excellent *model.Submission_Excellent
	excellent = &model.Submission_Excellent{}
	err = ctx.Bind(excellent)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("30501", err), "null"))
		return
	}
	excellent.ID = uint(id)
	at := ctx.GetHeader("Authorization")
	if string(at) == "" {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("35500", errors.New("AT为空值")), "null"))
		return
	}
	resp := sv.Excellent_Change(string(at), excellent)
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("标记成功")), excellent))
}
func Excellent_List(_ context.Context, ctx *app.RequestContext) {
	var excellent *model.Excellent
	err := ctx.Bind(excellent)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("30601", err), "null"))
		return
	}
	at := ctx.GetHeader("Authorization")
	if string(at) == "" {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("35600", errors.New("AT为空值")), "null"))
		return
	}
	var submissions *model.Excellent_List
	submissions, resp := sv.Excellent_List(string(at), excellent)
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("标记成功")), submissions))
}
