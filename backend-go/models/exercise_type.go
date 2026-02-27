package models

// ExerciseType 운동 종목 (관리자가 설정)
type ExerciseType struct {
	BaseModel             // ID, CreatedAt, UpdatedAt
	AdminID     uint      `json:"adminId" gorm:"not null;index"`
	Admin       User      `json:"-" gorm:"foreignKey:AdminID"` // 관계 설정
	Name        string    `json:"name" gorm:"not null"`        // 예: "2단뛰기"
	Description string    `json:"description"`                  // 설명 (선택)
}
