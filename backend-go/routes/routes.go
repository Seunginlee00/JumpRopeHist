package routes

import (
	authController "jump-rope-hist/auth/controller"
	classController "jump-rope-hist/class/controller"
	jumpRopeTypeController "jump-rope-hist/jump_rope_type/controller"
	"jump-rope-hist/middleware"
	schoolController "jump-rope-hist/school/controller"
	studentController "jump-rope-hist/student/controller"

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
		auth.GET("/public-key", authController.GetPublicKey) // RSA 공개키 조회
		auth.POST("/encrypt", authController.EncryptText)    // 테스트용: 평문 암호화
		auth.POST("/register", authController.Register)
		auth.POST("/login", authController.Login)
		auth.POST("/change-password", authController.ChangePassword)
	}

	// ─── 인증 필요한 API (JWT 필요) ───
	v1 := api.Group("/v1")
	v1.Use(middleware.AuthRequired())
	{
		// 학교 (로그인한 사용자 모두 가능)
		schools := v1.Group("/schools")
		{
			schools.POST("", schoolController.Create)
			schools.GET("", schoolController.GetAll)
			schools.GET("/:id", schoolController.GetByID)
			schools.PUT("/:id", schoolController.Update)
			schools.DELETE("/:id", schoolController.Delete)
		}

		// 학생
		students := v1.Group("/students")
		{
			students.POST("", studentController.Create)
			students.POST("/bulk", studentController.BulkCreate)
			students.POST("/upload-excel", studentController.UploadExcel)
			students.GET("/template", studentController.DownloadTemplate)
			students.GET("", studentController.GetAll)
			students.GET("/:id", studentController.GetByID)
			students.PUT("/:id", studentController.Update)
			students.DELETE("/:id", studentController.Delete)
		}

		// 반 (로그인한 사용자 - 자기가 만든 반만 관리)
		classes := v1.Group("/classes")
		{
			classes.POST("", classController.Create)
			classes.GET("", classController.GetAll)
			classes.GET("/:id", classController.GetByID)
			classes.PUT("/:id", classController.Update)
			classes.DELETE("/:id", classController.Delete)
		}

		// 줄넘기 종목 (관리자 전용)
		jumpRopeTypes := v1.Group("/jump-rope-types")
		jumpRopeTypes.Use(middleware.AdminRequired())
		{
			jumpRopeTypes.POST("", jumpRopeTypeController.Create)
			jumpRopeTypes.GET("", jumpRopeTypeController.GetAll)
			jumpRopeTypes.GET("/:id", jumpRopeTypeController.GetByID)
			jumpRopeTypes.PUT("/:id", jumpRopeTypeController.Update)
			jumpRopeTypes.DELETE("/:id", jumpRopeTypeController.Delete)
		}
	}
}
