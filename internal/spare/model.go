package spare

import "time"

type SparePart struct {
	ID            string    `json:"id"`
	SpareNo       string    `json:"spareNo"`
	Name          string    `json:"name"`
	Model         string    `json:"model"`
	Specification string    `json:"specification"`
	Unit          string    `json:"unit"`
	UnitPrice     float64   `json:"unitPrice"`
	Stock         int       `json:"stock"`
	SafetyStock   int       `json:"safetyStock"`
	Supplier      string    `json:"supplier"`
	Location      string    `json:"location"`
	EquipmentIDs  []string  `json:"equipmentIds"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type StockOutRecord struct {
	ID         string    `json:"id"`
	SpareID    string    `json:"spareId"`
	SpareNo    string    `json:"spareNo"`
	SpareName  string    `json:"spareName"`
	Quantity   int       `json:"quantity"`
	UnitPrice  float64   `json:"unitPrice"`
	RepairID   string    `json:"repairId"`
	Operator   string    `json:"operator"`
	OutTime    time.Time `json:"outTime"`
	RolledBack bool      `json:"rolledBack"`
	RollbackAt time.Time `json:"rollbackAt,omitempty"`
	Remark     string    `json:"remark"`
}

type StockInRecord struct {
	ID        string    `json:"id"`
	SpareID   string    `json:"spareId"`
	SpareNo   string    `json:"spareNo"`
	SpareName string    `json:"spareName"`
	Quantity  int       `json:"quantity"`
	UnitPrice float64   `json:"unitPrice"`
	Operator  string    `json:"operator"`
	InTime    time.Time `json:"inTime"`
	Source    string    `json:"source"`
	Remark    string    `json:"remark"`
}

type PurchaseRequest struct {
	ID              string    `json:"id"`
	RequestNo       string    `json:"requestNo"`
	SpareID         string    `json:"spareId"`
	SpareNo         string    `json:"spareNo"`
	SpareName       string    `json:"spareName"`
	Quantity        int       `json:"quantity"`
	ExpectedPrice   float64   `json:"expectedPrice"`
	Applicant       string    `json:"applicant"`
	Reason          string    `json:"reason"`
	Approver        string    `json:"approver,omitempty"`
	ApprovalOpinion string    `json:"approvalOpinion,omitempty"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"createdAt"`
	ApprovedAt      time.Time `json:"approvedAt,omitempty"`
}

type CreateSpareRequest struct {
	SpareNo       string   `json:"spareNo" binding:"required"`
	Name          string   `json:"name" binding:"required"`
	Model         string   `json:"model"`
	Specification string   `json:"specification"`
	Unit          string   `json:"unit"`
	UnitPrice     float64  `json:"unitPrice"`
	Stock         int      `json:"stock"`
	SafetyStock   int      `json:"safetyStock"`
	Supplier      string   `json:"supplier"`
	Location      string   `json:"location"`
	EquipmentIDs  []string `json:"equipmentIds"`
}

type UpdateSpareRequest struct {
	Name          string   `json:"name"`
	Model         string   `json:"model"`
	Specification string   `json:"specification"`
	Unit          string   `json:"unit"`
	UnitPrice     float64  `json:"unitPrice"`
	SafetyStock   int      `json:"safetyStock"`
	Supplier      string   `json:"supplier"`
	Location      string   `json:"location"`
	EquipmentIDs  []string `json:"equipmentIds"`
}

type StockInRequest struct {
	Quantity int     `json:"quantity" binding:"required,min=1"`
	UnitPrice float64 `json:"unitPrice"`
	Operator string  `json:"operator" binding:"required"`
	Source   string  `json:"source"`
	Remark   string  `json:"remark"`
}

type StockOutRequest struct {
	Quantity int    `json:"quantity" binding:"required,min=1"`
	RepairID string `json:"repairId"`
	Operator string `json:"operator" binding:"required"`
	Remark   string `json:"remark"`
}

type CreatePurchaseRequest struct {
	SpareID string `json:"spareId" binding:"required"`
	Quantity int    `json:"quantity" binding:"required,min=1"`
	Applicant string `json:"applicant" binding:"required"`
	Reason    string `json:"reason"`
}

type ApprovePurchaseRequest struct {
	Approver        string `json:"approver" binding:"required"`
	ApprovalOpinion string `json:"approvalOpinion"`
	Approved        bool   `json:"approved"`
}
