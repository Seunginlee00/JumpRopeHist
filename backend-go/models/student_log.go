package models

import "time"

// StudentLog 학생별 실력 기록
type StudentLog struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	ReportDate     time.Time `json:"report_date" gorm:"not null;index"`       // 기록일
	JumpRopeTypeID uint      `json:"jump_rope_type_id" gorm:"not null;index"` // 줄넘기 종목 FK (논리적)
	StudentInfoID  uint      `json:"student_info_id" gorm:"not null;index"`   // 학생 정보 FK (논리적)
	TypeCount      int       `json:"type_count" gorm:"not null"`              // 횟수 (몇 개 했는지)
}
