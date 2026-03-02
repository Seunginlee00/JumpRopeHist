package auth

// LoginRequest 로그인 요청 바디
type LoginRequest struct {
	LoginID  string `json:"loginId" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RegisterRequest 회원가입 요청 바디
type RegisterRequest struct {
	LoginID  string `json:"loginId" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email"`
	UserRole string `json:"userRole"` // "ADMIN", "TEACHER", "USER"
}

// LoginResponse 로그인 응답
type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

// UserResponse 유저 응답 (비밀번호 제외)
type UserResponse struct {
	IDX      uint   `json:"idx"`
	LoginID  string `json:"loginId"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	UserRole string `json:"userRole"`
}

// PublicKeyResponse 공개키 응답
type PublicKeyResponse struct {
	PublicKey string `json:"publicKey"`
}
