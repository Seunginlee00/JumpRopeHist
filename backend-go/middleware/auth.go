package middleware

import (
	"net/http"
	"strings"

	"jump-rope-hist/utils"

	"github.com/gin-gonic/gin"
)

// AuthRequired JWT 토큰 검증 미들웨어
// Java의 Spring Security 필터 같은 역할!
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Authorization 헤더에서 토큰 꺼내기
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "토큰이 없습니다"})
			c.Abort() // 다음 핸들러로 안 넘어감
			return
		}

		// 2. "Bearer {토큰}" 형식에서 토큰 부분만 추출
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "잘못된 토큰 형식"})
			c.Abort()
			return
		}

		// 3. 토큰 파싱 & 검증
		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "유효하지 않은 토큰"})
			c.Abort()
			return
		}

		// 4. 파싱한 정보를 Context에 저장 (핸들러에서 꺼내 쓸 수 있음)
		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)

		// 5. 다음 핸들러로 넘기기
		c.Next()
	}
}

// AdminRequired 관리자 전용 미들웨어 (AuthRequired 뒤에 붙임)
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "관리자 권한이 필요합니다"})
			c.Abort()
			return
		}

		c.Next()
	}
}
