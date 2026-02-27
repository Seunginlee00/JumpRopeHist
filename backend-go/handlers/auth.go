package handlers

import (
	"net/http"

	"jump-rope-hist/config"
	"jump-rope-hist/models"
	"jump-rope-hist/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// --- 요청/응답 구조체 (Java의 DTO 같은 것) ---

// LoginRequest 로그인 요청 바디
type LoginRequest struct {
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RegisterRequest 회원가입 요청 바디
type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required"` // "admin" 또는 "user"
	AdminID  *uint  `json:"adminId"`                  // 유저인 경우 관리자 ID
}

// LoginResponse 로그인 응답
type LoginResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

// --- 핸들러 함수들 ---

// Register 회원가입
// POST /api/auth/register
func Register(c *gin.Context) {
	// 1. 요청 바디 파싱
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "입력값이 올바르지 않습니다"})
		return
	}

	// 2. 비밀번호 해싱 (bcrypt)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "비밀번호 처리 실패"})
		return
	}

	// 3. 유저 생성
	user := models.User{
		Name:     req.Name,
		Password: string(hashedPassword),
		Role:     req.Role,
		AdminID:  req.AdminID,
	}

	// 4. DB에 저장
	result := config.DB.Create(&user)
	if result.Error != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "이미 존재하는 이름입니다"})
		return
	}

	// 5. JWT 토큰 생성
	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "토큰 생성 실패"})
		return
	}

	// 6. 응답
	c.JSON(http.StatusCreated, LoginResponse{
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "입력값이 올바르지 않습니다"})
		return
	}

	// 2. DB에서 유저 찾기
	var user models.User
	result := config.DB.Where("name = ?", req.Name).First(&user)
	if result.Error != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "이름 또는 비밀번호가 틀렸습니다"})
		return
	}

	// 3. 비밀번호 확인
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "이름 또는 비밀번호가 틀렸습니다"})
		return
	}

	// 4. JWT 토큰 생성
	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "토큰 생성 실패"})
		return
	}

	// 5. 응답
	c.JSON(http.StatusOK, LoginResponse{
		Token: token,
		User:  user,
	})
}
