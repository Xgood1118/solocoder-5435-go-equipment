package downtime

import (
	"equipment-management/internal/common"
	"equipment-management/internal/util"
	"time"

	"github.com/gin-gonic/gin"
)

func parseTimeRange(c *gin.Context) (time.Time, time.Time) {
	startStr := c.Query("startTime")
	endStr := c.Query("endTime")

	var startTime, endTime time.Time
	if startStr != "" {
		if t, err := time.Parse("2006-01-02", startStr); err == nil {
			startTime = t
		}
	}
	if endStr != "" {
		if t, err := time.Parse("2006-01-02", endStr); err == nil {
			endTime = t.Add(24 * time.Hour)
		}
	}
	return startTime, endTime
}

func GetOverallStatsHandler(c *gin.Context) {
	startTime, endTime := parseTimeRange(c)
	workshop := c.Query("workshop")

	stats := GetOverallStats(startTime, endTime, workshop)
	common.Success(c, stats)
}

func GetEquipmentStatsHandler(c *gin.Context) {
	startTime, endTime := parseTimeRange(c)
	workshop := c.Query("workshop")

	stats := GetEquipmentStats(startTime, endTime, workshop)
	common.Success(c, stats)
}

func GetMTBFStatsHandler(c *gin.Context) {
	startTime, endTime := parseTimeRange(c)

	stats := CalculateMTBF_MTTR(startTime, endTime)
	common.Success(c, stats)
}

func GetWorkshopStatsHandler(c *gin.Context) {
	startTime, endTime := parseTimeRange(c)

	stats := GetWorkshopStats(startTime, endTime)
	common.Success(c, stats)
}

func GetFaultTypeStatsHandler(c *gin.Context) {
	startTime, endTime := parseTimeRange(c)

	stats := GetFaultTypeStats(startTime, endTime)
	common.Success(c, stats)
}

func ListDowntimeRecordsHandler(c *gin.Context) {
	equipmentID := c.Query("equipmentId")
	workshop := c.Query("workshop")
	faultLevel := c.Query("faultLevel")
	startTime, endTime := parseTimeRange(c)
	page, pageSize := util.GetPageParams(c)

	list, total := ListDowntimeRecords(equipmentID, workshop, faultLevel, startTime, endTime, page, pageSize)
	common.Success(c, gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func GetDowntimeRecordHandler(c *gin.Context) {
	id := c.Param("id")
	record, ok := GetDowntimeRecord(id)
	if !ok {
		common.NotFound(c, "停机记录不存在")
		return
	}
	common.Success(c, record)
}

func SyncFromRepairsHandler(c *gin.Context) {
	count := SyncFromRepairs()
	common.Success(c, gin.H{
		"syncedCount": count,
	})
}

func ExportStatsExcelHandler(c *gin.Context) {
	startTime, endTime := parseTimeRange(c)
	workshop := c.Query("workshop")

	data, err := ExportStatsExcel(startTime, endTime, workshop)
	if err != nil {
		common.ServerError(c, "导出Excel失败: "+err.Error())
		return
	}

	fileName := "设备停机统计_" + time.Now().Format("20060102") + ".xlsx"

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

func GetDowntimeSummaryHandler(c *gin.Context) {
	startTime, endTime := parseTimeRange(c)
	workshop := c.Query("workshop")

	overall := GetOverallStats(startTime, endTime, workshop)
	workshopStats := GetWorkshopStats(startTime, endTime)
	mtbfStats := CalculateMTBF_MTTR(startTime, endTime)
	faultTypeStats := GetFaultTypeStats(startTime, endTime)

	common.Success(c, gin.H{
		"overall":      overall,
		"byWorkshop":   workshopStats,
		"mtbfMttr":     mtbfStats,
		"byFaultType":  faultTypeStats,
	})
}
