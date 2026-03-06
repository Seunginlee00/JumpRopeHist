package models

// JumpRopeType 줄넘기 종목
type JumpRopeType struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	TypeName        string `json:"type_name" gorm:"not null"`         // 종목명 (예: "2단뛰기")
	TypeDescription string `json:"type_description" gorm:"type:text"` // 상세 설명
	CreatedBy       uint   `json:"created_by" gorm:"not null"`        // 생성한 유저 IDX
}
