package models

// JumpRopeType represents a jump-rope exercise type.
type JumpRopeType struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	TypeName        string `json:"type_name" gorm:"not null"`
	TypeDescription string `json:"type_description" gorm:"type:text"`
	// Existing shared types are backfilled with 0 during migration.
	CreatedBy uint `json:"created_by" gorm:"not null;default:0;index"`
}
