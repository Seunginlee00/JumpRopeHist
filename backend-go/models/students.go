package models

// Students 학생 기본 정보
type Students struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	Name         string `json:"name" gorm:"not null"`   // 학생 이름
	ParentID     *uint  `json:"parent_id" gorm:"index"` // 학부모 FK (논리적, nullable)
	Gender       string `json:"gender"`                 // 성별 (선택)
	StudentPhone string `json:"student_phone"`          // 학생 연락처 (선택)
}
