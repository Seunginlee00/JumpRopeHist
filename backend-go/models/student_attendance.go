package models

import "time"

// StudentAttendance stores whether a student attended a class on a given date.
type StudentAttendance struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	ClassID       uint      `json:"class_id" gorm:"not null;index"`
	StudentInfoID uint      `json:"student_info_id" gorm:"not null;index"`
	ReportDate    time.Time `json:"report_date" gorm:"not null;index"`
	IsPresent     bool      `json:"is_present" gorm:"not null"`
}
