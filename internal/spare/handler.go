package spare

import (
	"equipment-management/internal/common"
	"equipment-management/internal/util"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateSpareHandler(c *gin.Context) {
	var req CreateSpareRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if req.SpareNo == "" || req.Name == "" {
		common.BadRequest(c, "备件编号和名称不能为空")
		return
	}

	if _, exists := GetSpareByNo(req.SpareNo); exists {
		common.BadRequest(c, "备件编号已存在")
		return
	}

	spare := CreateSpare(&req)
	common.Success(c, spare)
}

func GetSpareHandler(c *gin.Context) {
	id := c.Param("id")
	spare, ok := GetSpare(id)
	if !ok {
		common.NotFound(c, "备件不存在")
		return
	}
	common.Success(c, spare)
}

func UpdateSpareHandler(c *gin.Context) {
	id := c.Param("id")
	var req UpdateSpareRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	spare, ok := UpdateSpare(id, &req)
	if !ok {
		common.NotFound(c, "备件不存在")
		return
	}
	common.Success(c, spare)
}

func DeleteSpareHandler(c *gin.Context) {
	id := c.Param("id")
	if !DeleteSpare(id) {
		common.NotFound(c, "备件不存在")
		return
	}
	common.Success(c, nil)
}

func ListSparesHandler(c *gin.Context) {
	keyword := c.Query("keyword")
	supplier := c.Query("supplier")
	lowStockOnly := c.Query("lowStockOnly") == "true"
	page, pageSize := util.GetPageParams(c)

	list, total := ListSpares(keyword, supplier, lowStockOnly, page, pageSize)
	common.Success(c, gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func StockInHandler(c *gin.Context) {
	id := c.Param("id")
	var req StockInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	record, ok := StockIn(id, &req)
	if !ok {
		common.NotFound(c, "备件不存在")
		return
	}
	common.Success(c, record)
}

func StockOutHandler(c *gin.Context) {
	id := c.Param("id")
	var req StockOutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	record, err := StockOut(id, &req)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}
	common.Success(c, record)
}

func RollbackStockOutHandler(c *gin.Context) {
	recordID := c.Param("recordId")
	record, err := RollbackStockOut(recordID)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}
	common.Success(c, record)
}

func ListStockOutHandler(c *gin.Context) {
	spareID := c.Query("spareId")
	repairID := c.Query("repairId")
	page, pageSize := util.GetPageParams(c)

	list, total := ListStockOutRecords(spareID, repairID, page, pageSize)
	common.Success(c, gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func ListStockInHandler(c *gin.Context) {
	spareID := c.Query("spareId")
	page, pageSize := util.GetPageParams(c)

	list, total := ListStockInRecords(spareID, page, pageSize)
	common.Success(c, gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func GetLowStockSparesHandler(c *gin.Context) {
	list := GetLowStockSpares()
	common.Success(c, list)
}

func CreatePurchaseRequestHandler(c *gin.Context) {
	var req CreatePurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	pr, ok := CreatePurchaseRequest(&req)
	if !ok {
		common.BadRequest(c, "创建采购申请失败")
		return
	}
	common.Success(c, pr)
}

func ApprovePurchaseRequestHandler(c *gin.Context) {
	id := c.Param("id")
	var req ApprovePurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	pr, ok := ApprovePurchaseRequest(id, &req)
	if !ok {
		common.BadRequest(c, "审批失败，申请不存在或已处理")
		return
	}
	common.Success(c, pr)
}

func ListPurchaseRequestsHandler(c *gin.Context) {
	spareID := c.Query("spareId")
	status := c.Query("status")
	page, pageSize := util.GetPageParams(c)

	list, total := ListPurchaseRequests(spareID, status, page, pageSize)
	common.Success(c, gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func GetPurchaseRequestHandler(c *gin.Context) {
	id := c.Param("id")
	pr, ok := GetPurchaseRequest(id)
	if !ok {
		common.NotFound(c, "采购申请不存在")
		return
	}
	common.Success(c, pr)
}

func AutoGeneratePurchaseRequestsHandler(c *gin.Context) {
	lowStockList := GetLowStockSpares()
	var createdPRs []*PurchaseRequest

	for _, spare := range lowStockList {
		qty := spare.SafetyStock*2 - spare.Stock
		if qty <= 0 {
			qty = spare.SafetyStock
		}
		req := &CreatePurchaseRequest{
			SpareID:   spare.ID,
			Quantity:  qty,
			Applicant: "系统自动",
			Reason:    "库存低于安全线，自动生成采购申请",
		}
		if pr, ok := CreatePurchaseRequest(req); ok {
			createdPRs = append(createdPRs, pr)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"generatedCount": len(createdPRs),
			"requests":       createdPRs,
		},
	})
}
