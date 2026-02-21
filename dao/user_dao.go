package dao

import (
	"errors"
	"homework/model"
	"homework/utils"

	"github.com/cloudwego/hertz/pkg/common/hlog"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var user_db *gorm.DB

func Init_userDB() error {
	var err error
	user_db, err = gorm.Open(mysql.Open("root:%40%40Gu20070716@tcp(127.0.0.1:3306)/homework?charset=utf8mb4&parseTime=True&loc=Local"), &gorm.Config{})
	if err != nil {
		return err
	}
	err = user_db.AutoMigrate(&model.User{})
	return err
}
func User_Create(user *model.User) (err error) {
	if user_db == nil {
		return errors.New("数据库未连接")
	}
	user.Password, err = utils.EncryptPasswordByBcrypt(user.Password)
	if err != nil {
		return errors.New("密码加密失败")
	}
	result := user_db.Create(user)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func Login_Check(login *model.Login) (logger *model.User, err error) {
	if user_db == nil {
		return nil, errors.New("数据库未连接")
	}
	result := user_db.Where("username=?", login.Username).First(&logger)
	if result.Error != nil || !utils.VerifyPasswordByBcrypt(login.Password, logger.Password) {
		return nil, errors.New("用户名或密码错误")
	}
	return logger, nil
}
func GetUser_Info(username string) (*model.User, error) {
	var register model.User
	if user_db == nil {
		return &register, errors.New("数据库未连接")
	}
	result := user_db.Where("username=?", username).First(&register)
	if result.Error != nil {
		return &register, result.Error
	}
	return &register, nil
}
func Delete_User(Password string) error {
	if user_db == nil {
		return errors.New("数据库未连接")
	}
	result := user_db.Where("password=?", Password).Delete(&model.User{})
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func GetUser_Info_ByID(userid uint64) (user *model.User, err error) {
	if user_db == nil {
		return nil, errors.New("数据库未连接")
	}
	user = &model.User{}
	result := user_db.Where("id=?", userid).First(user)
	if result.Error != nil {
		return user, result.Error
	}
	return user, nil
}
func Close_UserDB() {
	if user_db == nil {
		return
	}
	sqlDB, _ := user_db.DB()
	err := sqlDB.Close()
	if err != nil {
		hlog.Error("关闭homework数据库失败:", err)
	} else {
		hlog.Info("homework数据库关闭成功")
	}
}
