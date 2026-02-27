package routes

import (
	"jump-rope-hist/handlers"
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
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
	}

	// ─── 관리자 전용 (JWT + admin 역할 필요) ───
	admin := api.Group("/admin")
	admin.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		admin.GET("/exercise-types", handlers.GetExerciseTypes)
		admin.POST("/exercise-types", handlers.CreateExerciseType)
		admin.PUT("/exercise-types/:id", handlers.UpdateExerciseType)
		admin.DELETE("/exercise-types/:id", handlers.DeleteExerciseType)

		admin.GET("/users", handlers.GetAdminUsers)
		admin.GET("/records", handlers.GetAdminRecords)
	}

	// ─── 유저 전용 (JWT 필요) ───
	user := api.Group("/user")
	user.Use(middleware.AuthRequired())
	{
		user.GET("/exercise-types", handlers.GetUserExerciseTypes)
		user.POST("/records", handlers.CreateRecord)
		user.GET("/records", handlers.GetRecords)
		user.GET("/records/:date", handlers.GetRecordsByDate)
	}
}
