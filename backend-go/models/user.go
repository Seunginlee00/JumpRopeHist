package models

// User 사용자 모델 (관리자 또는 유저)
type User struct {
	BaseModel        // ID, CreatedAt, UpdatedAt 임베딩 (상속 대신 조합!)
	Name     string  `json:"name" gorm:"uniqueIndex;not null"`
	Password string  `json:"-" gorm:"not null"` // json:"-" → JSON 응답에 비밀번호 안 나감
	Role     string  `json:"role" gorm:"not null;default:user"` // "admin" 또는 "user"
	AdminID  *uint   `json:"adminId" gorm:"index"` // 유저인 경우 소속 관리자 ID (포인터 = nullable)
	Admin    *User   `json:"admin,omitempty" gorm:"foreignKey:AdminID"` // 관계 설정
	Users    []User  `json:"users,omitempty" gorm:"foreignKey:AdminID"` // 관리자가 가진 유저들
}
