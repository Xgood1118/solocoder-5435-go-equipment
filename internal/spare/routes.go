package spare

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup) {
	sp := r.Group("/spares")
	{
		sp.POST("", CreateSpareHandler)
		sp.GET("", ListSparesHandler)
		sp.GET("/low-stock", GetLowStockSparesHandler)
		sp.GET("/:id", GetSpareHandler)
		sp.PUT("/:id", UpdateSpareHandler)
		sp.DELETE("/:id", DeleteSpareHandler)

		sp.POST("/:id/stock-in", StockInHandler)
		sp.POST("/:id/stock-out", StockOutHandler)
		sp.POST("/stock-out/:recordId/rollback", RollbackStockOutHandler)

		sp.GET("/stock/records/out", ListStockOutHandler)
		sp.GET("/stock/records/in", ListStockInHandler)

		pr := sp.Group("/purchase-requests")
		{
			pr.POST("", CreatePurchaseRequestHandler)
			pr.GET("", ListPurchaseRequestsHandler)
			pr.POST("/auto-generate", AutoGeneratePurchaseRequestsHandler)
			pr.GET("/:id", GetPurchaseRequestHandler)
			pr.POST("/:id/approve", ApprovePurchaseRequestHandler)
		}
	}
}
