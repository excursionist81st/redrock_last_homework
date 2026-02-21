package dao

import (
	"errors"
	"homework/model"
	"time"

	"github.com/cloudwego/hertz/pkg/common/hlog"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var homework_db *gorm.DB

func Init_HomeworkDB() error {
	var err error
	homework_db, err = gorm.Open(mysql.Open("root:%40%40Gu20070716@tcp(127.0.0.1:3306)/homework?charset=utf8mb4&parseTime=True&loc=Local"), &gorm.Config{})
	if err != nil {
		return err
	}
	err = homework_db.AutoMigrate(&model.Homework{})
	return err
}
func Homework_Create(Homework *model.Homework) error {
	if homework_db == nil {
		return errors.New("数据库未连接")
	}
	result := homework_db.Create(Homework)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func Homework_List(HS *model.Homework_Search) (homeworks []model.Homeworks, total int64, err error) {
	result := homework_db.Offset((HS.Page-1)*HS.Page_Size).Limit(HS.Page_Size).Where("department = ?", HS.Department).Find(&homeworks)
	if result.Error != nil {
		return nil, -1, result.Error
	}
	result = homework_db.Model(&model.Homework{}).Where("department = ?", HS.Department).Count(&total)
	if result.Error != nil {
		return nil, -1, result.Error
	}
	return homeworks, total, nil
}
func Homework_Info_Get(ID uint, homework *model.HomeworkInfo) (err error) {
	if homework_db == nil {
		return errors.New("数据库未连接")
	}
	err = homework_db.Where("student_id = ?", ID).First(homework).Error
	if err != nil {
		return err
	}
	return nil
}
func Homework_Update(HU *model.Homework_Update, department string) error {
	if homework_db == nil {
		return errors.New("数据库未连接")
	}
	result := homework_db.Model(&model.Homework{}).Where("id = ? AND department=?", HU.ID, department).Updates(model.Homework{
		Title:       HU.Title,
		Description: HU.Description,
		Deadline:    HU.Deadline,
		Allow_Late:  HU.Allow_Late,
	})
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func Homework_Delete(ID uint, department string) error {
	if homework_db == nil {
		return errors.New("数据库未连接")
	}
	result := homework_db.Where("id = ? AND department=?", ID, department).Delete(&model.Homework{})
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func Homework_Exist(ID uint, department string) (deadline time.Time, allowlate bool, err error) {
	if homework_db == nil {
		return time.Time{}, false, errors.New("数据库未连接")
	}
	var homework model.Homework
	err = homework_db.Where("id = ?", ID).First(&homework).Error
	if err != nil {
		return time.Time{}, false, errors.New("作业不存在")
	}
	if homework.Department != department {
		return time.Time{}, false, errors.New("非本部门作业")
	}
	return homework.Deadline, homework.Allow_Late, nil
}
func Close_HomeworkDB() {
	if homework_db == nil {
		return
	}
	sqlDB, _ := homework_db.DB()
	err := sqlDB.Close()
	if err != nil {
		hlog.Error("关闭homework数据库失败:", err)
	} else {
		hlog.Info("homework数据库关闭成功")
	}
}
