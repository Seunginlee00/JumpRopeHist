package models

// Parents 학부모 정보
type Parents struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	ParentName  string `json:"parent_name" gorm:"not null"`  // 학부모 이름
	ParentPhone string `json:"parent_phone" gorm:"not null"` // 학부모 전화번호
}
