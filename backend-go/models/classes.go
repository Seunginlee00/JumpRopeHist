package models

// Classes 반 정보
type Classes struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	UserID    uint   `json:"user_id" gorm:"not null;index"`    // 생성한 유저 FK (논리적)
	SchoolID  uint   `json:"school_id" gorm:"not null;index"`  // 학교 FK (논리적)
	ClassName string `json:"class_name" gorm:"not null"`        // 반 이름 (예: "1반", "A반")
	Grade     int    `json:"grade" gorm:"not null"`             // 학년
	Year      string `json:"year" gorm:"not null"`              // 연도 (예: "2026")
	Semester  string `json:"semester" gorm:"not null"`           // 학기 (예: "1학기")
}
