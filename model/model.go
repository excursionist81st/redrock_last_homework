package model

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

// token相关
type Customclaims struct {
	Username string `json:"username"`
	UserID   uint64 `json:"user_id"`
	Role     string `json:"role"`
	Type     string `json:"type"`
	jwt.RegisteredClaims
}
type RefreshToken struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint64    ` json:"user_id"`
	Token     string    ` json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Notbefore time.Time ` json:"not_before"`
	IssuedAt  time.Time ` json:"issued_at"`
}

func (RefreshToken) TableName() string {
	return "refresh_tokens"
}

// 错误响应
type Response struct {
	Code    string      `json:"code"`
	Message interface{} `json:"message"`
}

type FinalReponse struct {
	Code    string      `json:"code"`
	Message interface{} `json:"message"`
	Data    interface{} `json:"data"`
}

func (r FinalReponse) Error() string {
	return r.Message.(string)
}

// 用户注册
type User struct {
	UserID     uint64         `gorm:"primaryKey" json:"id"`
	Username   string         `gorm:"unique" json:"username" binding:"required"`
	Password   string         `json:"password" binding:"required"`
	Nickname   string         `json:"nickname" binding:"required"`
	Role       string         `json:"role" default:"student"`
	Department string         `json:"department" binding:"required"`
	Created_at time.Time      `json:"created_at" gorm:"autoCreateTime"`
	Updated_at time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	Deleted_At gorm.DeletedAt `json:"deleted_at" default:"null"`
}

func (User) TableName() string {
	return "users"
}

// 用户登录
type Login struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (Login) TableName() string {
	return "logins"
}

type RT_Req struct {
	RT string `json:"rt" binding:"required"`
}

type Password_Req struct {
	Password string
}

// 作业布置
type Homework struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description" binding:"required"`
	Department  string    `json:"department" binding:"required"`
	Creator_ID  uint64    `json:"creator_id" gorm:"column:user_id"`
	Creator     User      `gorm:"foreignKey:CreatorID;references:ID" json:"-"`
	Deadline    time.Time `json:"deadline" binding:"required"`
	Allow_Late  bool      `json:"allow_late" default:"false"`
	User        User      `json:"user"`
	Page        int       `json:"page"`
	Page_Size   int       `json:"page_size"`
}

func (Homework) TableName() string {
	return "homeworks"
}

// 作业查找
type Homework_Search struct {
	Department string `json:"department" binding:"required"`
	Page       int    `json:"page" binding:"required"`
	Page_Size  int    `json:"page_size" binding:"required"`
}
type Create struct {
	Creator_ID       uint64 `json:"id"`
	Creator_Nickname string `json:"nickname"`
}
type Homeworks struct {
	ID               uint      `json:"id"`
	Title            string    `json:"title"`
	Department       string    `json:"department"`
	Department_Label string    `json:"department_label"`
	Creator          Create    `json:"creator"`
	Deadline         time.Time `json:"deadline"`
	Allow_Late       bool      `json:"allow_late"`
	Submission_Count int64     `json:"submission_count"`
}

// 作业详细信息获取
type My_Submission struct {
	ID           uint64 `json:"id"`
	Score        uint   `json:"score"`
	Is_excellent bool   `json:"is_excellent"`
}
type Homework_Info struct {
	ID               uint          `json:"id"`
	Title            string        `json:"title"`
	Description      string        `json:"description"`
	Department       string        `json:"department"`
	Department_Label string        `json:"department_label"`
	Creator          Create        `json:"creator"`
	Deadline         time.Time     `json:"deadline"`
	Allow_Late       bool          `json:"allow_late"`
	Submission_Count int64         `json:"submission_count"`
	My_Submission    My_Submission `json:"my_submission"`
}
type HomeworkInfo struct {
	ID               uint      `json:"id"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	Department       string    `json:"department"`
	Department_Label string    `json:"department_label"`
	Creator          Create    `json:"creator"`
	Deadline         time.Time `json:"deadline"`
	Allow_Late       bool      `json:"allow_late"`
	Submission_Count int64     `json:"submission_count"`
}

// 作业修改
type Homework_Update struct {
	ID          uint      `json:"id" binding:"required"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Deadline    time.Time `json:"deadline"`
	Allow_Late  bool      `json:"allow_late"`
}

// 作业提交
type Submission struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Homework_ID  uint      `json:"homework_id" gorm:"column:homework_id" binding:"required"`
	Homework     Homework  `gorm:"foreignKey:HomeworkID;references:ID" json:"-"`
	Student_ID   uint64    `json:"student_id" gorm:"column:student_id"`
	Student      User      `gorm:"foreignKey:StudentID;references:ID" json:"-"`
	Content      string    `json:"content" binding:"required"`
	Is_Late      bool      `json:"is_late"`
	Score        uint      `json:"score" default:"9999999"`
	Comment      string    `json:"comment"`
	Is_Excellent bool      `json:"is_excellent"`
	Reviewer_ID  uint64    `json:"reviewer_id" gorm:"column:user_id"`
	Reviewer     User      `gorm:"foreignKey:ReviewerID;references:ID" json:"-"`
	Submitted_At time.Time `json:"submitted_at"`
	Reviewed_At  time.Time `json:"reviewed_at"`
	Created_at   time.Time `json:"created_at"`
	Updated_at   time.Time `json:"updated_at"`
}

func (Submission) TableName() string {
	return "submissions"
}

type HK struct {
	Homework_ID      uint   `json:"id"`
	Title            string `json:"title"`
	Department       string `json:"department"`
	Department_Label string `json:"department_label"`
}
type MySubmission struct {
	Student_ID   uint64    `json:"id"`
	List         *[]HK     `json:"list"`
	Score        uint      `json:"score"`
	Comment      string    `json:"comment"`
	Is_Excellent bool      `json:"is_excellent"`
	Submitted_At time.Time `json:"submitted_at"`
	Total        int64     `json:"total"`
	Page         int       `json:"page"`
	Page_Size    int       `json:"page_size"`
}
type student struct {
	Student_ID       uint64 `json:"id"`
	Nickname         string `json:"nickname"`
	Department       string `json:"department"`
	Department_Label string `json:"department_label"`
}
type Alllist struct {
	ID           uint      `json:"id"`
	Student      student   `json:"student"`
	Is_Late      bool      `json:"is_late"`
	Score        uint      `json:"score"`
	Comment      string    `json:"comment"`
	Submitted_At time.Time `json:"submitted_at"`
}
type Allsubmission struct {
	List      *[]Alllist `json:"list"`
	Total     int64      `json:"total"`
	Page      int        `json:"page"`
	Page_Size int        `json:"page_size"`
}

// 作业批改
type Submission_Review struct {
	ID           uint      `json:"id" binding:"required"`
	Score        uint      `json:"score"`
	Comment      string    `json:"comment"`
	Is_Excellent bool      `json:"is_excellent"`
	Reviewed_At  time.Time `json:"reviewed_at"`
}
type Submission_Excellent struct {
	ID           uint `json:"id"`
	Is_Excellent bool `json:"is_excellent" binding:"required"`
}

// 优秀作业罗列
type Excellent struct {
	Department string `json:"department"`
	Page       int    `json:"page"`
	Page_Size  int    `json:"page_size"`
}
type Hom struct {
	Homework_ID      uint   `json:"id"`
	Title            string `json:"title"`
	Department       string `json:"department"`
	Department_Label string `json:"department_label"`
}
type Stu struct {
	Student_ID uint64 `json:"id"`
	Nickname   string `json:"nickname"`
}
type Exe struct {
	ID       uint   `json:"id"`
	Homework Hom    `json:"homework"`
	Student  Stu    `json:"student"`
	Score    uint   `json:"score"`
	Comment  string `json:"comment"`
}
type Excellent_List struct {
	List      *[]Exe `json:"list"`
	Total     int64  `json:"total"`
	Page      int    `json:"page"`
	Page_Size int    `json:"page_size"`
}
