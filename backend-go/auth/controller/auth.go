package controller

import (
	"log"
	"time"

	"jump-rope-hist/config"
	"jump-rope-hist/models"
	"jump-rope-hist/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// --- 요청/응답 구조체 (Java의 DTO 같은 것) ---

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

// ChangePasswordRequest 비밀번호 변경 요청 바디
type ChangePasswordRequest struct {
	LoginID         string `json:"loginId" binding:"required"`
	CurrentPassword string `json:"currentPassword" binding:"required"`
	NewPassword     string `json:"newPassword" binding:"required"`
}

// LoginResponse 로그인 응답
type LoginResponse struct {
	Token string       `json:"token"`
	User  models.Users `json:"user"`
}

// GetPublicKey RSA 공개키 반환
// GET /api/auth/public-key
func GetPublicKey(c *gin.Context) {
	publicKeyPEM, err := utils.GetPublicKeyPEM()
	if err != nil {
		utils.InternalError(c, "공개키 조회 실패")
		return
	}

	utils.OK(c, "공개키 조회 성공", gin.H{"publicKey": publicKeyPEM})
}

// EncryptText 평문을 RSA 공개키로 암호화하여 반환 (테스트/개발용)
// POST /api/auth/encrypt
func EncryptText(c *gin.Context) {
	var req struct {
		Plaintext string `json:"plaintext" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "plaintext 필드가 필요합니다")
		return
	}

	encrypted, err := utils.EncryptRSA(req.Plaintext)
	if err != nil {
		utils.InternalError(c, "암호화 실패")
		return
	}

	utils.OK(c, "암호화 성공", gin.H{"encrypted": encrypted})
}

// Register 회원가입
// POST /api/auth/register
func Register(c *gin.Context) {
	// 1. 요청 바디 파싱
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "입력값이 올바르지 않습니다")
		return
	}

	// 2. RSA 복호화 → 평문 비밀번호 추출
	plainPassword, err := utils.DecryptRSA(req.Password)
	if err != nil {
		log.Println("⚠️ RSA 복호화 실패:", err)
		utils.BadRequest(c, "비밀번호 복호화 실패")
		return
	}

	// 3. 평문 비밀번호를 bcrypt로 해싱
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		utils.InternalError(c, "비밀번호 처리 실패")
		return
	}

	// 4. 역할 기본값 설정
	role := models.UserRole(req.UserRole)
	if role == "" {
		role = models.RoleUser
	}

	// 5. 유저 생성
	user := models.Users{
		LoginID:  req.LoginID,
		Name:     req.Name,
		Password: string(hashedPassword),
		Email:    req.Email,
		UserRole: role,
	}

	// 6. DB에 저장
	result := config.DB.Create(&user)
	if result.Error != nil {
		utils.Conflict(c, "이미 존재하는 로그인 ID입니다")
		return
	}

	// 7. JWT 토큰 생성
	token, err := utils.GenerateToken(user.IDX, string(user.UserRole))
	if err != nil {
		utils.InternalError(c, "토큰 생성 실패")
		return
	}

	// 8. 응답 (비밀번호는 응답에서 제외)
	user.Password = ""
	utils.Created(c, "회원가입 성공", LoginResponse{
		Token: token,
		User:  user,
	})
}

// Login 로그인
// POST /api/auth/login
func Login(c *gin.Context) {
	// 1. 요청 바디 파싱
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "입력값이 올바르지 않습니다")
		return
	}

	// 2. DB에서 유저 찾기 (LoginID로 검색)
	var user models.Users
	result := config.DB.Where("login_id = ?", req.LoginID).First(&user)
	if result.Error != nil {
		utils.Unauthorized(c, "로그인 ID 또는 비밀번호가 틀렸습니다")
		return
	}

	// 3. RSA 복호화 → 평문 비밀번호 추출
	plainPassword, err := utils.DecryptRSA(req.Password)
	if err != nil {
		log.Println("⚠️ RSA 복호화 실패:", err)
		utils.BadRequest(c, "비밀번호 복호화 실패")
		return
	}

	// 4. 비밀번호 확인 (bcrypt)
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(plainPassword))
	if err != nil {
		utils.Unauthorized(c, "로그인 ID 또는 비밀번호가 틀렸습니다")
		return
	}

	// 5. 마지막 로그인 시간 업데이트
	now := time.Now()
	config.DB.Model(&user).Update("last_login_at", now)

	// 6. JWT 토큰 생성
	token, err := utils.GenerateToken(user.IDX, string(user.UserRole))
	if err != nil {
		utils.InternalError(c, "토큰 생성 실패")
		return
	}

	// 7. 응답 (비밀번호는 응답에서 제외)
	user.Password = ""
	utils.OK(c, "로그인 성공", LoginResponse{
		Token: token,
		User:  user,
	})
}

// ChangePassword 현재 비밀번호 확인 후 새 비밀번호로 변경
// POST /api/auth/change-password
func ChangePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "입력값이 올바르지 않습니다")
		return
	}

	var user models.Users
	result := config.DB.Where("login_id = ?", req.LoginID).First(&user)
	if result.Error != nil {
		utils.Unauthorized(c, "로그인 ID 또는 현재 비밀번호가 틀렸습니다")
		return
	}

	currentPassword, err := utils.DecryptRSA(req.CurrentPassword)
	if err != nil {
		log.Println("⚠️ 현재 비밀번호 RSA 복호화 실패:", err)
		utils.BadRequest(c, "현재 비밀번호 복호화 실패")
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(currentPassword))
	if err != nil {
		utils.Unauthorized(c, "로그인 ID 또는 현재 비밀번호가 틀렸습니다")
		return
	}

	newPassword, err := utils.DecryptRSA(req.NewPassword)
	if err != nil {
		log.Println("⚠️ 새 비밀번호 RSA 복호화 실패:", err)
		utils.BadRequest(c, "새 비밀번호 복호화 실패")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		utils.InternalError(c, "비밀번호 처리 실패")
		return
	}

	if err := config.DB.Model(&user).Update("password", string(hashedPassword)).Error; err != nil {
		utils.InternalError(c, "비밀번호 변경 실패")
		return
	}

	utils.OK(c, "비밀번호 변경 성공", nil)
}
