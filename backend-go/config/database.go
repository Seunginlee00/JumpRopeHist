package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB 는 전역 데이터베이스 연결 인스턴스
var DB *gorm.DB

// ConnectDatabase PostgreSQL에 연결하고 DB 변수를 초기화한다.
// 컨테이너(Docker/Terraform/K8s) 환경에서 DB보다 앱이 먼저 기동될 수 있으므로
// 일정 횟수까지 재시도(backoff) 후 최종 실패 시 종료한다.
func ConnectDatabase() {
	sslMode := os.Getenv("DB_SSLMODE")
	if sslMode == "" {
		sslMode = "disable"
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		sslMode,
	)

	maxRetries := getEnvAsInt("DB_CONNECT_MAX_RETRIES", 15)
	retryInterval := time.Duration(getEnvAsInt("DB_CONNECT_RETRY_INTERVAL_SEC", 2)) * time.Second

	var (
		db  *gorm.DB
		err error
	)

	for attempt := 1; attempt <= maxRetries; attempt++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			log.Println("✅ DB 연결 성공!")
			DB = db
			return
		}

		log.Printf("⏳ DB 연결 대기 중 (%d/%d): %v", attempt, maxRetries, err)
		if attempt < maxRetries {
			time.Sleep(retryInterval)
		}
	}

	log.Fatal("❌ DB 연결 실패:", err)
}

func getEnvAsInt(key string, defaultVal int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return defaultVal
	}
	return v
}
