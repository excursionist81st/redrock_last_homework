package sv

import (
	"errors"
	"homework/dao"
	"homework/model"
	"homework/utils"
	"homework/utils/middleware_token"
	"time"
)

func Submission_Post(AT string, Submission *model.Submission) (resp model.Response) {
	utils.Glo.Lock()
	defer utils.Glo.Unlock()
	AT = utils.StripBearer(AT)
	at, err := middleware_token.AT_Verify(AT)
	if at.Role != "student" {
		return utils.Error_Make("37104", errors.New("仅学生可以提交"))
	}
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("31100", err)
		}
		return utils.Error_Make("33100", err)
	}
	user, err := dao.GetUser_Info(at.Username)
	Submission.Student_ID = at.UserID
	Submission.Submitted_At = time.Now()
	deadline, allow_late, err := dao.Homework_Exist(Submission.Homework_ID, user.Department)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("38100", err)
		}
		return utils.Error_Make("30102", err)
	}
	if !allow_late && Submission.Submitted_At.After(deadline) {
		return utils.Error_Make("30102", errors.New("作业已过期，不允许提交"))
	}
	Submission.Is_Late = Submission.Submitted_At.After(deadline)
	err = dao.Submission_Create(Submission)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("31100", err)
		}
		return utils.Error_Make("30102", err)
	}
	return utils.Error_Make("0", nil)
}
func MySubmissions_List(AT string, my *model.MySubmission) (resp model.Response) {
	utils.Glo.Lock()
	defer utils.Glo.Unlock()
	at, err := middleware_token.AT_Verify(AT)
	if at.Role != "student" {
		return utils.Error_Make("37204", errors.New("仅学生可以获取"))
	}
	if err != nil {
		return utils.Error_Make("33200", err)
	}
	my.List, err = dao.MySubmission_Return(my)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("31200", err)
		}
		return utils.Error_Make("30204", err)
	}
	for i := range *my.List {
		(*my.List)[i].Department_Label = utils.Enum((*my.List)[i].Department)
	}
	return utils.Error_Make("0", nil)
}

func AllSubmissions_List(AT string, all *model.Allsubmission, id uint) (resp model.Response) {
	utils.Glo.Lock()
	defer utils.Glo.Unlock()
	at, err := middleware_token.AT_Verify(AT)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("31300", err)
		}
		return utils.Error_Make("33300", err)
	}
	if at.Role != "admin" {
		return utils.Error_Make("37204", errors.New("仅admin可以获取"))
	}
	user, err := dao.GetUser_Info_ByID(at.UserID)
	if err != nil {
		return utils.Error_Make("33300", err)
	}
	department, err := dao.GetDepartment_ByID(id)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("31300", err)
		}
		return utils.Error_Make("33300", err)
	}
	if user.Department != department {
		return utils.Error_Make("37304", errors.New("仅同部门可获取"))
	}
	for i := range *all.List {
		(*all.List)[i].ID = id
	}
	all.List, err = dao.All_Submission(all)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("31300", err)
		}
		return utils.Error_Make("30304", err)
	}
	for i := range *all.List {
		user, err := dao.GetUser_Info_ByID((*all.List)[i].Student.Student_ID)
		if err != nil {
			if err == errors.New("数据库未连接") {
				return utils.Error_Make("38300", err)
			}
			return utils.Error_Make("38304", err)
		}
		(*all.List)[i].Student.Nickname = user.Nickname
		(*all.List)[i].Student.Department = user.Department
		(*all.List)[i].Student.Department_Label = utils.Enum((*all.List)[i].Student.Department)
	}
	return utils.Error_Make("0", nil)
}

func Submission_Review(AT string, sr *model.Submission_Review) (resp model.Response) {
	utils.Glo.Lock()
	defer utils.Glo.Unlock()
	at, err := middleware_token.AT_Verify(AT)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("31400", err)
		}
		return utils.Error_Make("33400", err)
	}
	if at.Role != "admin" {
		return utils.Error_Make("37400", errors.New("仅admin可以确定优秀"))
	}
	user, err := dao.GetUser_Info_ByID(at.UserID)
	if err != nil {
		return utils.Error_Make("33400", err)
	}
	department, err := dao.GetDepartment_ByID(sr.ID)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("31400", err)
		}
		return utils.Error_Make("33400", err)
	}
	if user.Department != department {
		return utils.Error_Make("37404", errors.New("仅同部门可批改"))
	}
	sr.Reviewed_At = time.Now()
	err = dao.Submission_Review(sr, at.UserID)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("31400", err)
		}
		return utils.Error_Make("30406", err)
	}
	return utils.Error_Make("0", nil)
}
func Excellent_Change(AT string, excellent *model.Submission_Excellent) (resp model.Response) {
	utils.Glo.Lock()
	defer utils.Glo.Unlock()
	at, err := middleware_token.AT_Verify(AT)
	if err != nil {
		return utils.Error_Make("31500", err)
	}
	if at.Role != "admin" {
		return utils.Error_Make("37500", errors.New("仅admin可以确定优秀"))
	}
	user, err := dao.GetUser_Info_ByID(at.UserID)
	if err != nil {
		return utils.Error_Make("33500", err)
	}
	department, err := dao.GetDepartment_ByID(excellent.ID)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("31500", err)
		}
		return utils.Error_Make("33500", err)
	}
	if user.Department != department {
		return utils.Error_Make("37500", errors.New("仅同部门可确定优秀"))
	}
	err = dao.Excelent_Change(excellent.ID, excellent.Is_Excellent)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return utils.Error_Make("31500", err)
		}
		return utils.Error_Make("31506", err)
	}
	return utils.Error_Make("0", nil)
}
func Excellent_List(AT string, excellent *model.Excellent) (submissions *model.Excellent_List, resp model.Response) {
	utils.Glo.RLock()
	defer utils.Glo.RUnlock()
	var err error
	_, err = middleware_token.AT_Verify(AT)
	if err != nil {
		return nil, utils.Error_Make("31600", err)
	}
	submissions = &model.Excellent_List{} //预先为其分配内存,避免对nil指针解引用造成的panic
	submissions.Page = excellent.Page
	submissions.Page_Size = excellent.Page_Size
	submissions.List, submissions.Total, err = dao.Excellent_List(excellent)
	if err != nil {
		if err == errors.New("数据库未连接") {
			return nil, utils.Error_Make("31600", err)
		}
		return nil, utils.Error_Make("30604", err)
	}
	for i := range *submissions.List {
		(*submissions.List)[i].Homework.Department_Label = utils.Enum((*submissions.List)[i].Homework.Department)
		var user *model.User
		user, err := dao.GetUser_Info_ByID((*submissions.List)[i].Student.Student_ID)
		if err != nil {
			if err == errors.New("数据库未连接") {
				return nil, utils.Error_Make("31600", err)
			}
			return nil, utils.Error_Make("38604", err)
		}
		(*submissions.List)[i].Student.Nickname = user.Nickname
	}
	return submissions, utils.Error_Make("0", nil)
}
