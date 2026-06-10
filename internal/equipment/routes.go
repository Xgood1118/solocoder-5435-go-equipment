package equipment

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup) {
	eq := r.Group("/equipments")
	{
		eq.POST("", CreateEquipmentHandler)
		eq.GET("", ListEquipmentsHandler)
		eq.GET("/:id", GetEquipmentHandler)
		eq.PUT("/:id", UpdateEquipmentHandler)
		eq.DELETE("/:id", DeleteEquipmentHandler)

		eq.GET("/scan/qrcode", GetEquipmentByAssetCardHandler)
		eq.POST("/scan/qrcode", ScanQRCodeHandler)

		eq.POST("/:id/status-change", ApplyStatusChangeHandler)
		eq.GET("/status-approvals", ListStatusApprovalsHandler)
		eq.GET("/status-approvals/:approvalId", GetStatusApprovalHandler)
		eq.POST("/status-approvals/:approvalId/approve", ApproveStatusChangeHandler)
	}
}
