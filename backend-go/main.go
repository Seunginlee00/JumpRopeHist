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
		&models.StudentAttendance{},
		&models.Classes{},
		&models.UserSchools{},
	); err != nil {
		log.Fatalf("table migration failed: %v", err)
	}
	log.Println("✅ 테이블 마이그레이션 완료!")
	seedDefaultJumpRopeTypes()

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

func seedDefaultJumpRopeTypes() {
	defaults := []models.JumpRopeType{
		{TypeName: "이단뛰기", TypeDescription: "양발을 한 번의 회전에 두 번 넘기는 기본 이단 뛰기"},
		{TypeName: "번갈아 뛰기", TypeDescription: "왼발과 오른발을 번갈아 넘는 줄넘기"},
		{TypeName: "오래 뛰기", TypeDescription: "정해진 시간 동안 연속으로 뛰는 줄넘기"},
		{TypeName: "한발 뛰기", TypeDescription: "한 발로 연속해서 뛰는 줄넘기"},
		{TypeName: "앞뒤 뛰기", TypeDescription: "앞과 뒤로 이동하며 뛰는 줄넘기"},
	}

	for _, jumpRopeType := range defaults {
		var count int64
		if err := config.DB.Model(&models.JumpRopeType{}).
			Where("type_name = ?", jumpRopeType.TypeName).
			Count(&count).Error; err != nil {
			log.Printf("기본 종목 확인 실패: %v", err)
			continue
		}
		if count > 0 {
			continue
		}
		if err := config.DB.Create(&jumpRopeType).Error; err != nil {
			log.Printf("기본 종목 생성 실패 (%s): %v", jumpRopeType.TypeName, err)
		}
	}
}
