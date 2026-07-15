package models

import "time"

// UserRole 사용자 역할 enum
type UserRole string

const (
	RoleAdmin   UserRole = "ADMIN"   // 관리자
	RoleTeacher UserRole = "TEACHER" // 선생님
	RoleUser    UserRole = "USER"    // 일반 사용자
)

// Users 사용자 모델 (선생님, 관리자 등)
type Users struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	UserRole     UserRole   `json:"user_role" gorm:"type:varchar(20);not null;default:'USER'"` // 역할
	LoginID      string     `json:"login_id" gorm:"uniqueIndex;not null"`                      // 로그인 ID
	Name         string     `json:"name" gorm:"not null"`                                      // 이름
	Password     string     `json:"password" gorm:"not null"`                                  // 비밀번호 (JSON 응답에 안 나감)
	Email        string     `json:"email" gorm:"index"`                                        // 이메일
	SchoolLevels string     `json:"school_levels"`                                             // 표시할 학교급 목록 (쉼표 구분)
	LastLoginAt  *time.Time `json:"last_login_at"`                                             // 마지막 로그인 시간 (nullable)
}
