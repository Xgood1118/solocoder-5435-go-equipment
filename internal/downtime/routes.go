package downtime

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup) {
	dt := r.Group("/downtime")
	{
		dt.GET("/records", ListDowntimeRecordsHandler)
		dt.GET("/records/:id", GetDowntimeRecordHandler)
		dt.POST("/sync-repairs", SyncFromRepairsHandler)

		dt.GET("/stats/overall", GetOverallStatsHandler)
		dt.GET("/stats/equipment", GetEquipmentStatsHandler)
		dt.GET("/stats/mtbf", GetMTBFStatsHandler)
		dt.GET("/stats/workshop", GetWorkshopStatsHandler)
		dt.GET("/stats/fault-type", GetFaultTypeStatsHandler)
		dt.GET("/stats/summary", GetDowntimeSummaryHandler)

		dt.GET("/export/excel", ExportStatsExcelHandler)
	}
}
