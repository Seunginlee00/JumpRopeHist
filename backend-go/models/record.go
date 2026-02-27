package models

import "time"

// Record 줄넘기 기록
type Record struct {
	BaseModel                  // ID, CreatedAt, UpdatedAt
	UserID         uint        `json:"userId" gorm:"not null;index"`
	User           User        `json:"-" gorm:"foreignKey:UserID"`
	ExerciseTypeID uint        `json:"exerciseTypeId" gorm:"not null;index"`
	ExerciseType   ExerciseType `json:"exerciseType,omitempty" gorm:"foreignKey:ExerciseTypeID"`
	Count          int         `json:"count" gorm:"not null"`       // 횟수
	Date           time.Time   `json:"date" gorm:"not null;index"`  // 기록 날짜
}
