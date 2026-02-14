package utils

import (
	"fmt"
	"homework/model"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

func StripBearer(s string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "bearer ") {
		return strings.TrimSpace(s[len("bearer "):])
	}
	return strings.TrimSpace(s)
}
func Error_Make(code string, err error) model.Response {
	return model.Response{
		Code:    code,
		Message: err.Error(),
	}
}
func FinalError_Make(r model.Response, data interface{}) model.FinalReponse {
	return model.FinalReponse{
		Code:    r.Code,
		Message: r.Message,
		Data:    data,
	}
}
func Uint64ToString(number uint64) (chars string) {
	chars = strconv.FormatUint(number, 10)
	return chars
}
func Enum(key string) string {
	switch key {
	case "backend":
		return "后端"
	case "frontend":
		return "前端"
	case "sre":
		return "SRE"
	case "product":
		return "产品"
	case "design":
		return "视觉设计"
	case "android":
		return "Android"
	case "ios":
		return "iOS"
	default:
		return "未知部门"
	}
}
func EncryptPasswordByBcrypt(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("密码加密失败：%w", err)
	}
	return string(hashedBytes), nil
}
func VerifyPasswordByBcrypt(hashedPassword string, inputPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(inputPassword))
	return err == nil
}

var Global sync.RWMutex
var Glo sync.RWMutex
