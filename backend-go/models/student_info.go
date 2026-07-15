package models

// StudentInfo 학생 상세 정보 (학기별)
type StudentInfo struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	StudentID       uint   `json:"student_id" gorm:"not null;index"` // 학생 FK (논리적)
	ClassID         *uint  `json:"class_id" gorm:"index"`            // 반 FK (논리적, nullable)
	EnrollmentOrder int    `json:"enrollment_order" gorm:"not null"` // 등록 순서
	Year            string `json:"year" gorm:"not null"`             // 연도
	Semester        string `json:"semester" gorm:"not null"`         // 학기
	Grade           int    `json:"grade" gorm:"not null"`            // 학년
	Class           int    `json:"class" gorm:"not null"`            // 반
	StudentNo       *int   `json:"student_no"`                       // 번호 (nullable)
}
