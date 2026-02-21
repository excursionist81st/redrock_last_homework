package sv

import (
	"errors"
	"homework/dao"
	"homework/model"
	"homework/utils"
	"homework/utils/middleware_token"
)

func Homework_Post(AT string, HW *model.Homework) (resp model.Response) {
	var err error
	atoken, err := middleware_token.AT_Verify(AT)
	if err != nil {
		return utils.Error_Make("23100", err)
	}
	utils.Global.Lock()
	defer utils.Global.Unlock()
	HW.Creator_ID = atoken.UserID
	err = dao.Homework_Create(HW)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("21100", err)
		}
		return utils.Error_Make("20102", err)
	}
	return utils.Error_Make("0", nil)
}
func Homework_List(AT string, HS *model.Homework_Search) (HW *[]model.Homeworks, total int64, resp model.Response) {
	var err error
	HW = &[]model.Homeworks{}
	utils.Global.RLock()
	defer utils.Global.RUnlock()
	_, err = middleware_token.AT_Verify(AT)
	if err != nil {
		return nil, -1, utils.Error_Make("23200", err)
	}
	*HW, total, err = dao.Homework_List(HS)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return nil, -1, utils.Error_Make("21200", err)
		}
		return nil, -1, utils.Error_Make("20204", err)
	}
	for i := range *HW {
		(*HW)[i].Department_Label = utils.Enum((*HW)[i].Department)
		(*HW)[i].Submission_Count, err = dao.Submission_Count((*HW)[i].ID)
		if err != nil {
			if err == errors.New("数据库未连接") {
				return nil, -1, utils.Error_Make("21200", err)
			}
			return HW, -1, utils.Error_Make("28204", err)
		}
	}
	return HW, total, utils.Error_Make("0", nil)
}
func Homework_Get(AT string, ID uint) (HW *model.Homework_Info, Hw *model.HomeworkInfo, resp model.Response) {
	var err error
	HW = &model.Homework_Info{}
	Hw = &model.HomeworkInfo{}
	utils.Global.RLock()
	defer utils.Global.RUnlock()
	at, err := middleware_token.AT_Verify(AT)
	if err != nil {
		return nil, nil, utils.Error_Make("23300", err)
	}
	err = dao.Homework_Info_Get(ID, Hw)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return nil, nil, utils.Error_Make("21300", err)
		}
		return nil, nil, utils.Error_Make("20304", err)
	}
	(*Hw).Department_Label = utils.Enum((*Hw).Department)
	(*Hw).Submission_Count, err = dao.Submission_Count((*Hw).ID)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return nil, nil, utils.Error_Make("21300", err)
		}
		return HW, nil, utils.Error_Make("28304", err)
	}
	submission, err := dao.MySubmission(ID, at.UserID)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return nil, nil, utils.Error_Make("21300", err)
		}
		return nil, nil, utils.Error_Make("28304", err)
	}
	if at.Role == "student" {
		return nil, Hw, utils.Error_Make("0", nil)
	}
	(*HW).ID = (*Hw).ID
	(*HW).Title = (*Hw).Title
	(*HW).Department = (*Hw).Department
	(*HW).Department_Label = (*Hw).Department_Label
	(*HW).Creator = (*Hw).Creator
	(*HW).Deadline = (*Hw).Deadline
	(*HW).Allow_Late = (*Hw).Allow_Late
	(*HW).Submission_Count = ((*Hw).Submission_Count)
	(*HW).My_Submission.ID = (*submission).Student_ID
	(*HW).My_Submission.Score = (*submission).Score
	(*HW).My_Submission.Is_excellent = (*submission).Is_Excellent
	return HW, nil, utils.Error_Make("0", nil)
}
func Homework_Update(AT string, HU *model.Homework_Update) (resp model.Response) {
	utils.Global.Lock()
	defer utils.Global.Unlock()
	var err error
	at, err := middleware_token.AT_Verify(AT)
	if err != nil {
		return utils.Error_Make("23400", err)
	}
	if at.Role != "admin" {
		return utils.Error_Make("27400", errors.New("只有管理员可以修改"))
	}
	user, err := dao.GetUser_Info(at.Username)
	if err != nil {
		return utils.Error_Make("28404", err)
	}
	err = dao.Homework_Update(HU, user.Department)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("21400", err)
		}
		return utils.Error_Make("20406", err)
	}
	return utils.Error_Make("0", nil)
}
func Homework_Delete(AT string, ID uint) (resp model.Response) {
	utils.Global.Lock()
	defer utils.Global.Unlock()
	at, err := middleware_token.AT_Verify(AT)
	if err != nil {
		return utils.Error_Make("23500", err)
	}
	if at.Role != "admin" {
		return utils.Error_Make("27500", errors.New("只有管理员可以修改"))
	}
	user, err := dao.GetUser_Info(at.Username)
	if err != nil {
		return utils.Error_Make("28504", err)
	}
	err = dao.Homework_Delete(ID, user.Department)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("21500", err)
		}
		return utils.Error_Make("20505", err)
	}
	return utils.Error_Make("0", nil)
}
