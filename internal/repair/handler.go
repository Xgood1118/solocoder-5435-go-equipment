package repair

import (
	"equipment-management/internal/common"
	"equipment-management/internal/util"

	"github.com/gin-gonic/gin"
)

func CreateRepairHandler(c *gin.Context) {
	var req CreateRepairRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	validFaultTypes := map[FaultType]bool{
		FaultMechanical: true,
		FaultElectrical: true,
		FaultHydraulic:  true,
		FaultSoftware:   true,
		FaultSensor:     true,
	}
	if !validFaultTypes[req.FaultType] {
		common.BadRequest(c, "无效的故障类型")
		return
	}

	validFaultLevels := map[FaultLevel]bool{
		LevelEmergency: true,
		LevelNormal:    true,
		LevelMinor:     true,
	}
	if !validFaultLevels[req.FaultLevel] {
		common.BadRequest(c, "无效的故障等级")
		return
	}

	repair, err := CreateRepair(&req)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}
	common.Success(c, repair)
}

func GetRepairHandler(c *gin.Context) {
	id := c.Param("id")
	repair, ok := GetRepair(id)
	if !ok {
		common.NotFound(c, "维修记录不存在")
		return
	}
	common.Success(c, repair)
}

func StartRepairHandler(c *gin.Context) {
	id := c.Param("id")
	var req StartRepairRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	repair, err := StartRepair(id, &req)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}
	common.Success(c, repair)
}

func CompleteRepairHandler(c *gin.Context) {
	id := c.Param("id")
	var req CompleteRepairRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	repair, err := CompleteRepair(id, &req)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}
	common.Success(c, repair)
}

func CancelRepairHandler(c *gin.Context) {
	id := c.Param("id")
	var req CancelRepairRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	repair, err := CancelRepair(id, &req)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}
	common.Success(c, repair)
}

func ListRepairsHandler(c *gin.Context) {
	equipmentID := c.Query("equipmentId")
	status := c.Query("status")
	faultType := c.Query("faultType")
	faultLevel := c.Query("faultLevel")
	workshop := c.Query("workshop")
	page, pageSize := util.GetPageParams(c)

	list, total := ListRepairs(equipmentID, status, faultType, faultLevel, workshop, page, pageSize)
	common.Success(c, gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func GetEquipmentRepairsHandler(c *gin.Context) {
	equipmentID := c.Param("equipmentId")
	repairs := GetRepairsByEquipment(equipmentID)
	common.Success(c, repairs)
}

func GetEquipmentTotalFeeHandler(c *gin.Context) {
	equipmentID := c.Param("equipmentId")
	totalFee := GetTotalRepairFee(equipmentID)
	common.Success(c, gin.H{
		"equipmentId": equipmentID,
		"totalFee":    totalFee,
	})
}

func DeleteRepairHandler(c *gin.Context) {
	id := c.Param("id")
	if !DeleteRepair(id) {
		common.NotFound(c, "维修记录不存在")
		return
	}
	common.Success(c, nil)
}
