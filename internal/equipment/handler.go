package equipment

import (
	"equipment-management/internal/common"
	"equipment-management/internal/util"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateEquipmentHandler(c *gin.Context) {
	var req CreateEquipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if req.EquipmentNo == "" || req.Name == "" {
		common.BadRequest(c, "设备编号和名称不能为空")
		return
	}

	if _, exists := GetEquipmentByNo(req.EquipmentNo); exists {
		common.BadRequest(c, "设备编号已存在")
		return
	}

	if req.AssetCardNo != "" {
		if _, exists := GetEquipmentByAssetCardNo(req.AssetCardNo); exists {
			common.BadRequest(c, "资产卡号已存在")
			return
		}
	}

	eq := CreateEquipment(&req)
	common.Success(c, eq)
}

func GetEquipmentHandler(c *gin.Context) {
	id := c.Param("id")
	eq, ok := GetEquipment(id)
	if !ok {
		common.NotFound(c, "设备不存在")
		return
	}
	common.Success(c, eq)
}

func GetEquipmentByAssetCardHandler(c *gin.Context) {
	assetCardNo := c.Query("assetCardNo")
	if assetCardNo == "" {
		common.BadRequest(c, "资产卡号不能为空")
		return
	}

	eq, ok := GetEquipmentByAssetCardNo(assetCardNo)
	if !ok {
		common.NotFound(c, "未找到对应设备")
		return
	}
	common.Success(c, eq)
}

func UpdateEquipmentHandler(c *gin.Context) {
	id := c.Param("id")
	var req UpdateEquipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	eq, ok := UpdateEquipment(id, &req)
	if !ok {
		common.NotFound(c, "设备不存在")
		return
	}
	common.Success(c, eq)
}

func DeleteEquipmentHandler(c *gin.Context) {
	id := c.Param("id")
	if !DeleteEquipment(id) {
		common.NotFound(c, "设备不存在")
		return
	}
	common.Success(c, nil)
}

func ListEquipmentsHandler(c *gin.Context) {
	workshop := c.Query("workshop")
	status := c.Query("status")
	keyword := c.Query("keyword")
	page, pageSize := util.GetPageParams(c)

	list, total := ListEquipments(workshop, status, keyword, page, pageSize)
	common.Success(c, gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func ApplyStatusChangeHandler(c *gin.Context) {
	id := c.Param("id")
	var req StatusChangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	validStatuses := map[EquipmentStatus]bool{
		StatusInUse:     true,
		StatusIdle:      true,
		StatusRepairing: true,
		StatusScrapped:  true,
	}
	if !validStatuses[req.ToStatus] {
		common.BadRequest(c, "无效的设备状态")
		return
	}

	approval, ok := ApplyStatusChange(id, &req)
	if !ok {
		common.BadRequest(c, "状态变更申请失败，设备不存在或状态相同")
		return
	}
	common.Success(c, approval)
}

func ApproveStatusChangeHandler(c *gin.Context) {
	approvalID := c.Param("approvalId")
	var req StatusApprovalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	approval, ok := ApproveStatusChange(approvalID, &req)
	if !ok {
		common.BadRequest(c, "审批失败，审批记录不存在或已处理")
		return
	}
	common.Success(c, approval)
}

func ListStatusApprovalsHandler(c *gin.Context) {
	equipmentID := c.Query("equipmentId")
	status := c.Query("status")
	page, pageSize := util.GetPageParams(c)

	list, total := ListStatusApprovals(equipmentID, status, page, pageSize)
	common.Success(c, gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func GetStatusApprovalHandler(c *gin.Context) {
	id := c.Param("approvalId")
	approval, ok := GetStatusApproval(id)
	if !ok {
		common.NotFound(c, "审批记录不存在")
		return
	}
	common.Success(c, approval)
}

func ScanQRCodeHandler(c *gin.Context) {
	type ScanRequest struct {
		AssetCardNo string `json:"assetCardNo" binding:"required"`
	}

	var req ScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	eq, ok := GetEquipmentByAssetCardNo(req.AssetCardNo)
	if !ok {
		common.NotFound(c, "未找到对应设备")
		return
	}

	common.Success(c, gin.H{
		"equipment": eq,
		"actions": []string{
			"查看详情",
			"报修",
			"点检",
			"查看维修记录",
		},
	})
	c.Status(http.StatusOK)
}
