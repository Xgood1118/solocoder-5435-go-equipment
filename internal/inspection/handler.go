package inspection

import (
	"equipment-management/internal/common"
	"equipment-management/internal/equipment"
	"equipment-management/internal/util"
	"time"

	"github.com/gin-gonic/gin"
)

func CreatePlanHandler(c *gin.Context) {
	var req CreatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if req.PlanName == "" || req.EquipmentModel == "" || req.Cycle == "" {
		common.BadRequest(c, "计划名称、设备型号、点检周期不能为空")
		return
	}

	validCycles := map[InspectionCycle]bool{
		CycleDaily:   true,
		CycleWeekly:  true,
		CycleMonthly: true,
		CycleYearly:  true,
	}
	if !validCycles[req.Cycle] {
		common.BadRequest(c, "无效的点检周期")
		return
	}

	plan := CreatePlan(&req)
	common.Success(c, plan)
}

func GetPlanHandler(c *gin.Context) {
	id := c.Param("id")
	plan, ok := GetPlan(id)
	if !ok {
		common.NotFound(c, "点检计划不存在")
		return
	}
	common.Success(c, plan)
}

func UpdatePlanHandler(c *gin.Context) {
	id := c.Param("id")
	var req UpdatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	plan, ok := UpdatePlan(id, &req)
	if !ok {
		common.NotFound(c, "点检计划不存在")
		return
	}
	common.Success(c, plan)
}

func DeletePlanHandler(c *gin.Context) {
	id := c.Param("id")
	if !DeletePlan(id) {
		common.NotFound(c, "点检计划不存在")
		return
	}
	common.Success(c, nil)
}

func ListPlansHandler(c *gin.Context) {
	equipmentModel := c.Query("equipmentModel")
	cycle := InspectionCycle(c.Query("cycle"))
	page, pageSize := util.GetPageParams(c)

	list, total := ListPlans(equipmentModel, cycle, page, pageSize)
	common.Success(c, gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func GenerateTasksHandler(c *gin.Context) {
	var req GenerateTasksRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req.Date = time.Now().Format("2006-01-02")
	}

	count, err := GenerateDailyTasks(req.Date)
	if err != nil {
		common.BadRequest(c, "生成任务失败: "+err.Error())
		return
	}

	common.Success(c, gin.H{
		"generatedCount": count,
		"date":           req.Date,
	})
}

func GetTaskHandler(c *gin.Context) {
	id := c.Param("id")
	task, ok := GetTask(id)
	if !ok {
		common.NotFound(c, "点检任务不存在")
		return
	}
	common.Success(c, task)
}

func SubmitInspectionHandler(c *gin.Context) {
	id := c.Param("id")
	var req SubmitInspectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if req.TotalScore < 0 || req.TotalScore > 5 {
		common.BadRequest(c, "评分必须在0-5分之间")
		return
	}

	task, err := SubmitInspection(id, &req)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}
	common.Success(c, task)
}

func ListTasksHandler(c *gin.Context) {
	equipmentID := c.Query("equipmentId")
	status := c.Query("status")
	workshop := c.Query("workshop")
	date := c.Query("date")
	page, pageSize := util.GetPageParams(c)

	list, total := ListTasks(equipmentID, status, workshop, date, page, pageSize)
	common.Success(c, gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func GetEquipmentTasksHandler(c *gin.Context) {
	equipmentID := c.Param("equipmentId")
	tasks := GetTasksByEquipment(equipmentID)
	common.Success(c, tasks)
}

func CheckMissedHandler(c *gin.Context) {
	escalatedCount := CheckMissedInspections()
	common.Success(c, gin.H{
		"escalatedCount": escalatedCount,
		"message":         "漏检检查完成",
	})
}

func ScanTaskHandler(c *gin.Context) {
	type ScanRequest struct {
		AssetCardNo string `json:"assetCardNo" binding:"required"`
	}

	var req ScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	eq, ok := equipment.GetEquipmentByAssetCardNo(req.AssetCardNo)
	if !ok {
		common.NotFound(c, "未找到对应设备")
		return
	}

	today := time.Now().Format("2006-01-02")
	task, exists := ScanAndGetTask(eq.ID, today)

	common.Success(c, gin.H{
		"equipment":  eq,
		"todayTask":  task,
		"taskExists": exists,
		"today":      today,
	})
}

func ListExceptionsHandler(c *gin.Context) {
	equipmentID := c.Query("equipmentId")
	status := c.Query("status")
	page, pageSize := util.GetPageParams(c)

	list, total := ListExceptions(equipmentID, status, page, pageSize)
	common.Success(c, gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func ResolveExceptionHandler(c *gin.Context) {
	id := c.Param("id")
	ex, ok := ResolveException(id)
	if !ok {
		common.NotFound(c, "异常记录不存在")
		return
	}
	common.Success(c, ex)
}
