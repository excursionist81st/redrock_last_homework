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

func HomeWork_Post(_ context.Context, ctx *app.RequestContext) {
	var homework model.Homework
	err := ctx.Bind(&homework)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("20101", err), "null"))
		return
	}
	at := ctx.GetHeader("Authorization")
	if string(at) == "" {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("25100", errors.New("AT为空值")), "null"))
		return
	}
	resp := sv.Homework_Post(string(at), &homework)
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("发布成功")), map[string]interface{}{
		"id":               homework.ID,
		"title":            homework.Title,
		"department":       homework.Department,
		"department_label": utils.Enum(homework.Department),
		"deadline":         homework.Deadline,
		"allow_late":       homework.Allow_Late,
	}))
}
func Homework_Get(_ context.Context, ctx *app.RequestContext) {
	var homework model.Homework_Search
	err := ctx.Bind(&homework)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("20201", err), "null"))
		return
	}
	at := ctx.GetHeader("Authorization")
	if string(at) == "" {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("25200", errors.New("AT为空值")), "null"))
		return
	}
	homeworks, total, resp := sv.Homework_List(string(at), &homework)
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("success")), map[string]interface{}{
		"list":      *homeworks,
		"total":     total,
		"page":      homework.Page,
		"page_size": homework.Page_Size,
	}))
}
func Homework_Info_Get(_ context.Context, ctx *app.RequestContext) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("26300", err), "null"))
		return
	}
	var homework *model.Homework_Info
	homework = &model.Homework_Info{}
	var hw *model.HomeworkInfo
	hw = &model.HomeworkInfo{}
	err = ctx.Bind(homework)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("20301", err), "null"))
		return
	}
	at := ctx.GetHeader("Authorization")
	if string(at) == "" {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("25300", errors.New("AT为空值")), "null"))
		return
	}
	homework, hw, resp := sv.Homework_Get(string(at), uint(id))
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	if homework != nil {
		ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("success")), &homework))
	} else {
		ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("success")), &hw))
	}
}
func Homework_Update(_ context.Context, ctx *app.RequestContext) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("26400", err), "null"))
		return
	}
	var homework *model.Homework_Update
	homework = &model.Homework_Update{}
	(*homework).ID = uint(id)
	err = ctx.Bind(homework)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("20401", err), "null"))
		return
	}
	at := ctx.GetHeader("Authorization")
	if string(at) == "" {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("25400", errors.New("AT为空值")), "null"))
		return
	}
	resp := sv.Homework_Update(string(at), homework)
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("success")), map[string]interface{}{
		"id":       homework.ID,
		"title":    homework.Title,
		"deadline": homework.Deadline,
	}))
}
func Homework_Delete(_ context.Context, ctx *app.RequestContext) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("26500", err), "null"))
		return
	}
	at := ctx.GetHeader("Authorization")
	if string(at) == "" {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("25500", errors.New("AT为空值")), "null"))
		return
	}
	resp := sv.Homework_Delete(string(at), uint(id))
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("success")), "null"))
}
