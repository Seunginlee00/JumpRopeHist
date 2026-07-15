package models

// UserSchools connects a user with a school selected as one of their schools.
type UserSchools struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	UserID   uint `json:"user_id" gorm:"not null;uniqueIndex:idx_user_schools_user_school"`
	SchoolID uint `json:"school_id" gorm:"not null;uniqueIndex:idx_user_schools_user_school"`
}
