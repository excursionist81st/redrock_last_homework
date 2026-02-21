package dao

import (
	"errors"
	"homework/model"

	"github.com/cloudwego/hertz/pkg/common/hlog"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var submission_db *gorm.DB

func Init_SubmissionDB() error {
	var err error
	submission_db, err = gorm.Open(mysql.Open("root:%40%40Gu20070716@tcp(127.0.0.1:3306)/homework?charset=utf8mb4&parseTime=True&loc=Local"), &gorm.Config{})
	if err != nil {
		return err
	}
	err = submission_db.AutoMigrate(&model.Submission{})
	return err
}
func Submission_Create(Submission *model.Submission) error {
	if submission_db == nil {
		return errors.New("数据库未连接")
	}
	result := submission_db.Create(Submission)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func Submission_Count(id uint) (count int64, err error) {
	if submission_db == nil {
		return -1, errors.New("数据库未连接")
	}
	result := submission_db.Model(&model.Submission{}).Where("homework_id = ?", id).Count(&count)
	if result.Error != nil {
		err = result.Error
		return -1, err
	}
	return count, nil
}
func MySubmission(h_id uint, s_id uint64) (submission *model.Submission, err error) {
	submission = &model.Submission{}
	if submission_db == nil {
		return nil, errors.New("数据库未连接")
	}
	result := submission_db.Where("student_id = ? AND homework_id=?", s_id, h_id).First(submission)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return submission, nil
}
func MySubmission_Return(my *model.MySubmission) (submissions *[]model.HK, err error) {
	if submission_db == nil {
		return nil, errors.New("数据库未连接")
	}
	result := submission_db.Offset((my.Page-1)*my.Page_Size).Limit(my.Page_Size).Where("student_id = ?", my.Student_ID).Find(&submissions).Count(&my.Total)
	if result.Error != nil {
		return nil, result.Error
	}
	return submissions, nil
}
func All_Submission(my *model.Allsubmission) (submissions *[]model.Alllist, err error) {
	if submission_db == nil {
		return nil, errors.New("数据库未连接")
	}
	result := submission_db.Offset((my.Page-1)*my.Page_Size).Limit(my.Page_Size).Where("homework_id = ?", (*my.List)[0].ID).Find(&submissions).Count(&my.Total)
	if result.Error != nil {
		return nil, result.Error
	}
	return submissions, nil
}
func Submission_Review(SR *model.Submission_Review, id uint64) error {
	if submission_db == nil {
		return errors.New("数据库未连接")
	}
	result := submission_db.Model(&model.Submission{}).Where("id = ?", SR.ID).Updates(model.Submission{
		Score:        SR.Score,
		Comment:      SR.Comment,
		Is_Excellent: SR.Is_Excellent,
		Reviewer_ID:  id,
		Reviewed_At:  SR.Reviewed_At,
	})
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func Excelent_Change(ID uint, Is_Excellent bool) error {
	if submission_db == nil {
		return errors.New("数据库未连接")
	}
	result := submission_db.Model(&model.Submission{}).Where("id = ?", ID).Update("is_excellent", Is_Excellent)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func Excellent_List(exe *model.Excellent) (submissions *[]model.Exe, total int64, err error) {
	if submission_db == nil {
		return nil, -1, errors.New("数据库未连接")
	}
	if exe.Department != "" {
		result := submission_db.Joins("JOIN homeworks ON submissions.homework_id = homeworks.id").
			Offset((exe.Page-1)*exe.Page_Size).Limit(exe.Page_Size).
			Where("homeworks.department = ? AND submissions.is_excellent = ?", exe.Department, true).
			Find(&submissions).Count(&total)
		if result.Error != nil {
			return nil, -1, result.Error
		}
		return submissions, total, nil
	} else {
		result := submission_db.Offset((exe.Page-1)*exe.Page_Size).Limit(exe.Page_Size).Where("is_excellent=?", true).
			Find(&submissions).Count(&total)
		if result.Error != nil {
			return nil, -1, result.Error
		}
		return submissions, total, nil
	}
}

func GetDepartment_ByID(id uint) (department string, err error) {
	if submission_db == nil {
		return "", errors.New("数据库未连接")
	}
	var sub model.Homework
	result := submission_db.Where("id = ?", id).Find(&sub)
	department = sub.Department
	if result.Error != nil {
		return "", result.Error
	}
	return department, nil
}
func Close_SubmissionDB() {
	if submission_db == nil {
		return
	}
	sqlDB, _ := submission_db.DB()
	err := sqlDB.Close()
	if err != nil {
		hlog.Error("关闭homework数据库失败:", err)
	} else {
		hlog.Info("homework数据库关闭成功")
	}
}
