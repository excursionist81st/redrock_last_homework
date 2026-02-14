package sv

import (
	"errors"
	"homework/dao"
	"homework/model"
	"homework/utils"
	"homework/utils/middleware_token"
)

func User_Create(user *model.User) (resp model.Response) {
	var err error
	err = dao.User_Create(user)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("11100", err)
		}
		return utils.Error_Make("10102", err)
	}
	return utils.Error_Make("0", err)
}
func User_Login(login *model.Login) (AT string, RT string, logger *model.User, resp model.Response) {
	var err error
	logger, err = dao.Login_Check(login)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return "", "", nil, utils.Error_Make("11200", err)
		}
		return "", "", nil, utils.Error_Make("10200", err)
	}
	AT, RT, err = middleware_token.Token_Generate(0, "user", login.Username)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return "", "", nil, utils.Error_Make("11200", err)
		}
		return "", "", nil, utils.Error_Make("10203", err)
	}
	return AT, RT, logger, utils.Error_Make("0", err)
}

func Token_Refresh(RT string) (AT string, resp model.Response) {
	var err error
	AT = utils.StripBearer(AT)
	RT = utils.StripBearer(RT)
	var (
		RToken *model.Customclaims
	)
	RToken, err = middleware_token.RT_Verify(RT)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return "", utils.Error_Make("11300", err)
		}
		return "", utils.Error_Make("12300", err)
	}
	//生成新AT
	AT, err = middleware_token.AT_Refresh(RToken)
	if err != nil {
		return "", utils.Error_Make("14300", err)
	}
	return AT, utils.Error_Make("0", nil)
}

func User_Get(AT string) (User *model.User, resp model.Response) {
	AToken, err := middleware_token.AT_Verify(AT)
	if err != nil {
		return nil, utils.Error_Make("13400", err)
	}
	User, err = dao.GetUser_Info(AToken.Username)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return nil, utils.Error_Make("11400", err)
		}
		return nil, utils.Error_Make("10404", err)
	}
	return User, utils.Error_Make("0", nil)
}

func User_Delete(AT string, Password string) (resp model.Response) {
	var err error
	_, err = middleware_token.AT_Verify(AT)
	if err != nil {
		return utils.Error_Make("13500", err)
	}
	err = dao.Delete_User(Password)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("11500", err)
		}
		return utils.Error_Make("10505", err)
	}
	return utils.Error_Make("0", nil)
}
