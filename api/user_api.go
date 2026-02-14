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

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

func User_Create(_ context.Context, ctx *app.RequestContext) {
	var user *model.User
	user = &model.User{}
	err := ctx.Bind(user)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("10101", err), "null"))
		return
	}
	resp := sv.User_Create(user)
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("注册成功")), map[string]string{
		"id":               utils.Uint64ToString(user.UserID),
		"username":         user.Username,
		"role":             user.Role,
		"department":       user.Department,
		"department_label": utils.Enum(user.Department),
	}))
}
func User_Login(_ context.Context, ctx *app.RequestContext) {
	var login model.Login
	err := ctx.Bind(&login)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("10201", err), "null"))
		return
	}
	AT, RT, logger, resp := sv.User_Login(&login)
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	user := map[string]interface{}{
		"id":               logger.UserID,
		"nickname":         logger.Nickname,
		"role":             logger.Role,
		"department":       logger.Department,
		"department_label": utils.Enum(logger.Department),
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("登录成功")), map[string]interface{}{
		"access_token":  AT,
		"refresh_token": RT,
		"user":          user,
	}))
}
func Token_Refresh(_ context.Context, ctx *app.RequestContext) {
	var rt model.RT_Req
	err := ctx.Bind(&rt)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("10301", err), "null"))
		return
	}
	AT, resp := sv.Token_Refresh(rt.RT)
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("刷新成功")), map[string]string{
		"access_token":  AT,
		"refresh_Token": rt.RT,
	}))
}
func UserInfo_Get(_ context.Context, ctx *app.RequestContext) {
	AT := ctx.GetHeader("Authorization")
	if string(AT) == "" {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("15400", errors.New("AT为空值")), "null"))
		return
	}
	user, resp := sv.User_Get(string(AT))
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("success")), map[string]interface{}{
		"id":               user.UserID,
		"username":         user.Username,
		"nickname":         user.Nickname,
		"department":       user.Department,
		"department_label": utils.Enum(user.Department),
	}))
}
func User_Delete(_ context.Context, ctx *app.RequestContext) {
	AT := ctx.GetHeader("Authorization")
	if string(AT) == "" {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("15500", errors.New("AT为空值")), "null"))
		return
	}
	var password model.Password_Req
	err := ctx.Bind(&password)
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.FinalError_Make(utils.Error_Make("10501", err), "null"))
		return
	}
	resp := sv.User_Delete(string(AT), password.Password)
	if resp.Message != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.FinalError_Make(resp, "null"))
		return
	}
	ctx.JSON(consts.StatusOK, utils.FinalError_Make(utils.Error_Make("0", errors.New("账号已注销")), "null"))
}
