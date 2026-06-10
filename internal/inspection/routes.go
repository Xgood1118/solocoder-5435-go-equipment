package inspection

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup) {
	insp := r.Group("/inspections")
	{
		plans := insp.Group("/plans")
		{
			plans.POST("", CreatePlanHandler)
			plans.GET("", ListPlansHandler)
			plans.GET("/:id", GetPlanHandler)
			plans.PUT("/:id", UpdatePlanHandler)
			plans.DELETE("/:id", DeletePlanHandler)
		}

		tasks := insp.Group("/tasks")
		{
			tasks.POST("/generate", GenerateTasksHandler)
			tasks.GET("", ListTasksHandler)
			tasks.GET("/:id", GetTaskHandler)
			tasks.POST("/:id/submit", SubmitInspectionHandler)
			tasks.GET("/equipment/:equipmentId", GetEquipmentTasksHandler)
		}

		insp.POST("/scan", ScanTaskHandler)
		insp.POST("/check-missed", CheckMissedHandler)

		exceptions := insp.Group("/exceptions")
		{
			exceptions.GET("", ListExceptionsHandler)
			exceptions.POST("/:id/resolve", ResolveExceptionHandler)
		}
	}
}
