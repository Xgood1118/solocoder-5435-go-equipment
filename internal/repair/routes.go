package repair

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup) {
	rep := r.Group("/repairs")
	{
		rep.POST("", CreateRepairHandler)
		rep.GET("", ListRepairsHandler)
		rep.GET("/:id", GetRepairHandler)
		rep.DELETE("/:id", DeleteRepairHandler)

		rep.POST("/:id/start", StartRepairHandler)
		rep.POST("/:id/complete", CompleteRepairHandler)
		rep.POST("/:id/cancel", CancelRepairHandler)

		rep.GET("/equipment/:equipmentId", GetEquipmentRepairsHandler)
		rep.GET("/equipment/:equipmentId/total-fee", GetEquipmentTotalFeeHandler)
	}
}
