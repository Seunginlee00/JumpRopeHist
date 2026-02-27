package config

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB 는 전역 데이터베이스 연결 인스턴스
var DB *gorm.DB

// ConnectDatabase PostgreSQL에 연결하고 DB 변수를 초기화한다
func ConnectDatabase() {
	// .env에서 읽은 환경변수로 DSN(접속 문자열) 만들기
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	// GORM으로 PostgreSQL 연결
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ DB 연결 실패:", err)
	}

	log.Println("✅ DB 연결 성공!")
	DB = db
}
