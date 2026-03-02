package models

import "time"

// Lessons 수업 정보
type Lessons struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	UserID     uint      `json:"user_id" gorm:"not null;index"`          // 담당 선생님 FK (논리적)
	SchoolID   uint      `json:"school_id" gorm:"not null;index"`        // 학교 FK (논리적)
	DayOfWeek  int       `json:"day_of_week" gorm:"not null"`            // 요일 (0=일, 1=월, ..., 6=토)
	StartTime  time.Time `json:"start_time" gorm:"not null"`             // 수업 시작 시간
	EndTime    time.Time `json:"end_time" gorm:"not null"`               // 수업 종료 시간
	LessonName string    `json:"lesson_name" gorm:"not null"`            // 수업명
	IsActive   bool      `json:"is_active" gorm:"not null;default:true"` // 활성 여부
}
