package models

// Schools 학교 정보
type Schools struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	Name    string `json:"name" gorm:"not null"` // 학교명
	Address string `json:"address"`              // 주소
}
