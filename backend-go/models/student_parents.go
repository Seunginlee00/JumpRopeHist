package models

// StudentParents connects students and guardians. One student may have multiple guardians.
type StudentParents struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	StudentID    uint   `json:"student_id" gorm:"not null;uniqueIndex:idx_student_parents_pair"`
	ParentID     uint   `json:"parent_id" gorm:"not null;uniqueIndex:idx_student_parents_pair"`
	Relationship string `json:"relationship" gorm:"not null"`
	IsPrimary    bool   `json:"is_primary" gorm:"not null;default:false"`
}
