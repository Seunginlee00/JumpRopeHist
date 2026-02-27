package models

import "time"

// BaseModel 은 모든 모델의 공통 필드 (Go의 임베딩으로 "상속" 대체!)
// Java의 BaseEntity 같은 역할
type BaseModel struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
