package routes

import (
	authController "jump-rope-hist/auth/controller"
	classController "jump-rope-hist/class/controller"
	jumpRopeTypeController "jump-rope-hist/jump_rope_type/controller"
	"jump-rope-hist/middleware"
	schoolController "jump-rope-hist/school/controller"
	studentController "jump-rope-hist/student/controller"
	studentLogController "jump-rope-hist/student_log/controller"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 라우트를 설정한다.
func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")

	auth := api.Group("/auth")
	{
		auth.GET("/public-key", authController.GetPublicKey)
		auth.POST("/encrypt", authController.EncryptText)
		auth.POST("/register", authController.Register)
		auth.POST("/login", authController.Login)
		auth.POST("/change-password", authController.ChangePassword)
	}

	v1 := api.Group("/v1")
	v1.Use(middleware.AuthRequired())
	{
		v1.GET("/school-search", schoolController.Search)
		v1.GET("/my-schools", schoolController.GetMySchools)
		v1.POST("/my-schools", schoolController.AddMySchool)
		v1.GET("/settings/school-levels", schoolController.GetSchoolLevelSettings)
		v1.PUT("/settings/school-levels", schoolController.UpdateSchoolLevelSettings)

		schools := v1.Group("/schools")
		{
			schools.POST("/import-neis", middleware.AdminRequired(), schoolController.ImportNEIS)
			schools.POST("", middleware.AdminRequired(), schoolController.Create)
			schools.GET("", schoolController.GetAll)
			schools.GET("/:id", schoolController.GetByID)
			schools.PUT("/:id", middleware.AdminRequired(), schoolController.Update)
			schools.DELETE("/:id", middleware.AdminRequired(), schoolController.Delete)
		}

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

		classes := v1.Group("/classes")
		{
			classes.POST("", classController.Create)
			classes.GET("", classController.GetAll)
			classes.GET("/:id", classController.GetByID)
			classes.PUT("/:id", classController.Update)
			classes.DELETE("/:id", classController.Delete)
		}

		jumpRopeTypes := v1.Group("/jump-rope-types")
		{
			jumpRopeTypes.GET("", jumpRopeTypeController.GetAll)
			jumpRopeTypes.GET("/:id", jumpRopeTypeController.GetByID)
			jumpRopeTypes.POST("", middleware.AdminRequired(), jumpRopeTypeController.Create)
			jumpRopeTypes.PUT("/:id", middleware.AdminRequired(), jumpRopeTypeController.Update)
			jumpRopeTypes.DELETE("/:id", middleware.AdminRequired(), jumpRopeTypeController.Delete)
		}

		studentLogs := v1.Group("/student-logs")
		{
			studentLogs.GET("", studentLogController.GetSheet)
			studentLogs.PUT("/bulk", studentLogController.SaveBulk)
		}

		statistics := v1.Group("/statistics")
		{
			statistics.GET("/class", studentLogController.GetClassStatistics)
			statistics.GET("/student", studentLogController.GetStudentStatistics)
		}

		attendances := v1.Group("/attendances")
		{
			attendances.GET("", studentLogController.GetAttendance)
			attendances.PUT("/bulk", studentLogController.SaveAttendance)
		}
	}
}
