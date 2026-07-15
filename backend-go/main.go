package main

import (
	"log"
	"os"

	"jump-rope-hist/config"
	"jump-rope-hist/models"
	"jump-rope-hist/routes"
	"jump-rope-hist/utils"

	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 1. .env 파일 로딩
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️ .env 파일을 찾을 수 없습니다. 환경변수를 직접 설정해주세요.")
	}

	// 2. DB 연결
	config.ConnectDatabase()

	// 2.5 RSA 키쌍 생성 (서버 시작 시 1회)
	utils.InitRSAKeys()

	// 3. 테이블 자동 생성 (AutoMigrate)
	// Java JPA의 ddl-auto=update 같은 역할!
	if err := config.DB.AutoMigrate(
		&models.Users{},
		&models.Schools{},
		&models.Parents{},
		&models.Students{},
		&models.StudentParents{},
		&models.StudentInfo{},
		&models.JumpRopeType{},
		&models.Lessons{},
		&models.StudentLog{},
		&models.Classes{},
		&models.UserSchools{},
	); err != nil {
		log.Fatalf("table migration failed: %v", err)
	}
	log.Println("✅ 테이블 마이그레이션 완료!")

	// 4. Gin 엔진 생성
	r := gin.Default()

	// CORS 설정
	allowedOrigins := []string{
		"http://localhost",
		"https://jump-rope-hist.vercel.app",
	}
	r.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		for _, allowed := range allowedOrigins {
			if strings.HasPrefix(origin, allowed) {
				c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
				break
			}
		}
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	// 5. 헬스체크 (서버 살아있나 확인용)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "message": "서버가 정상 작동중입니다 🚀"})
	})

	// 6. 라우트 설정
	routes.SetupRoutes(r)

	// 7. 서버 시작
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 서버 시작: http://localhost:%s\n", port)
	r.Run(":" + port)
}
