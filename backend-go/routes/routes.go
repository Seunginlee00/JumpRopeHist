package routes

import (
	"jump-rope-hist/auth/controller"
	"jump-rope-hist/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 라우터를 설정한다
// Java Spring의 @RequestMapping 설정과 같은 역할
func SetupRoutes(r *gin.Engine) {
	// API 그룹
	api := r.Group("/api")

	// ─── 인증 (토큰 필요 없음) ───
	auth := api.Group("/auth")
	{
		auth.GET("/public-key", controller.GetPublicKey) // RSA 공개키 조회
		auth.POST("/encrypt", controller.EncryptText)    // 테스트용: 평문 암호화
		auth.POST("/register", controller.Register)
		auth.POST("/login", controller.Login)
	}

	// ─── 인증 필요한 API (JWT 필요) ───
	v1 := api.Group("/v1")
	v1.Use(middleware.AuthRequired())
	{
		// TODO: 새 모델에 맞는 라우트 추가
	}
}
