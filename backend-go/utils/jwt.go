package utils

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims JWT 토큰에 담기는 정보
type Claims struct {
	UserID uint   `json:"userId"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken JWT 토큰을 생성한다
func GenerateToken(userID uint, role string) (string, error) {
	// 토큰에 담을 정보 설정
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // 24시간 유효
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// 토큰 생성
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 시크릿 키로 서명
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

// ParseToken JWT 토큰을 파싱해서 Claims를 꺼낸다
func ParseToken(tokenString string) (*Claims, error) {
	// 토큰 파싱
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("JWT_SECRET")), nil
	})

	if err != nil {
		return nil, err
	}

	// Claims로 변환
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("유효하지 않은 토큰")
	}

	return claims, nil
}
