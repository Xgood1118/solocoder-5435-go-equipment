package equipment

import "time"

type EquipmentStatus string

const (
	StatusInUse     EquipmentStatus = "在用"
	StatusIdle      EquipmentStatus = "闲置"
	StatusRepairing EquipmentStatus = "维修中"
	StatusScrapped  EquipmentStatus = "报废"
)

type Equipment struct {
	ID             string          `json:"id"`
	EquipmentNo    string          `json:"equipmentNo"`
	Name           string          `json:"name"`
	Model          string          `json:"model"`
	Manufacturer   string          `json:"manufacturer"`
	FactoryDate    string          `json:"factoryDate"`
	PurchaseDate   string          `json:"purchaseDate"`
	OriginalValue  float64         `json:"originalValue"`
	NetValue       float64         `json:"netValue"`
	Workshop       string          `json:"workshop"`
	Manager        string          `json:"manager"`
	Status         EquipmentStatus `json:"status"`
	Location       string          `json:"location"`
	AssetCardNo    string          `json:"assetCardNo"`
	SpareParts     []string        `json:"spareParts"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
}

type StatusApproval struct {
	ID              string          `json:"id"`
	EquipmentID     string          `json:"equipmentId"`
	FromStatus      EquipmentStatus `json:"fromStatus"`
	ToStatus        EquipmentStatus `json:"toStatus"`
	Applicant       string          `json:"applicant"`
	Reason          string          `json:"reason"`
	Approver        string          `json:"approver,omitempty"`
	ApprovalOpinion string          `json:"approvalOpinion,omitempty"`
	Status          string          `json:"status"`
	CreatedAt       time.Time       `json:"createdAt"`
	ApprovedAt      time.Time       `json:"approvedAt,omitempty"`
}

type CreateEquipmentRequest struct {
	EquipmentNo   string   `json:"equipmentNo" binding:"required"`
	Name          string   `json:"name" binding:"required"`
	Model         string   `json:"model"`
	Manufacturer  string   `json:"manufacturer"`
	FactoryDate   string   `json:"factoryDate"`
	PurchaseDate  string   `json:"purchaseDate"`
	OriginalValue float64  `json:"originalValue"`
	NetValue      float64  `json:"netValue"`
	Workshop      string   `json:"workshop"`
	Manager       string   `json:"manager"`
	Location      string   `json:"location"`
	AssetCardNo   string   `json:"assetCardNo"`
	SpareParts    []string `json:"spareParts"`
}

type UpdateEquipmentRequest struct {
	Name          string   `json:"name"`
	Model         string   `json:"model"`
	Manufacturer  string   `json:"manufacturer"`
	FactoryDate   string   `json:"factoryDate"`
	PurchaseDate  string   `json:"purchaseDate"`
	OriginalValue float64  `json:"originalValue"`
	NetValue      float64  `json:"netValue"`
	Workshop      string   `json:"workshop"`
	Manager       string   `json:"manager"`
	Location      string   `json:"location"`
	SpareParts    []string `json:"spareParts"`
}

type StatusChangeRequest struct {
	ToStatus  EquipmentStatus `json:"toStatus" binding:"required"`
	Applicant string          `json:"applicant" binding:"required"`
	Reason    string          `json:"reason" binding:"required"`
}

type StatusApprovalRequest struct {
	Approver        string `json:"approver" binding:"required"`
	ApprovalOpinion string `json:"approvalOpinion"`
	Approved        bool   `json:"approved"`
}
