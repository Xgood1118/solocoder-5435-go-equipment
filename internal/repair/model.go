package repair

import "time"

type FaultType string

const (
	FaultMechanical FaultType = "机械故障"
	FaultElectrical FaultType = "电气故障"
	FaultHydraulic  FaultType = "液压故障"
	FaultSoftware   FaultType = "软件故障"
	FaultSensor     FaultType = "传感器故障"
)

type FaultLevel string

const (
	LevelEmergency FaultLevel = "紧急"
	LevelNormal    FaultLevel = "一般"
	LevelMinor     FaultLevel = "轻微"
)

type RepairStatus string

const (
	RepairStatusPending   RepairStatus = "待维修"
	RepairStatusRepairing RepairStatus = "维修中"
	RepairStatusCompleted RepairStatus = "已完成"
	RepairStatusCancelled RepairStatus = "已作废"
)

type UsedSparePart struct {
	StockOutRecordID string  `json:"stockOutRecordId"`
	SpareID          string  `json:"spareId"`
	SpareNo          string  `json:"spareNo"`
	SpareName        string  `json:"spareName"`
	Quantity         int     `json:"quantity"`
	UnitPrice        float64 `json:"unitPrice"`
	SubTotal         float64 `json:"subTotal"`
}

type RepairRecord struct {
	ID             string       `json:"id"`
	RepairNo       string       `json:"repairNo"`
	EquipmentID    string       `json:"equipmentId"`
	EquipmentNo    string       `json:"equipmentNo"`
	EquipmentName  string       `json:"equipmentName"`
	ReportTime     time.Time    `json:"reportTime"`
	Reporter       string       `json:"reporter"`
	FaultType      FaultType    `json:"faultType"`
	FaultLevel     FaultLevel   `json:"faultLevel"`
	FaultDesc      string       `json:"faultDesc"`
	Repairer       string       `json:"repairer,omitempty"`
	RepairHours    float64      `json:"repairHours,omitempty"`
	UsedSpareParts []UsedSparePart `json:"usedSpareParts,omitempty"`
	RepairFee      float64      `json:"repairFee,omitempty"`
	FixTime        time.Time    `json:"fixTime,omitempty"`
	Status         RepairStatus `json:"status"`
	Remark         string       `json:"remark,omitempty"`
	CreatedAt      time.Time    `json:"createdAt"`
	UpdatedAt      time.Time    `json:"updatedAt"`
}

type CreateRepairRequest struct {
	EquipmentID string     `json:"equipmentId" binding:"required"`
	Reporter    string     `json:"reporter" binding:"required"`
	FaultType   FaultType  `json:"faultType" binding:"required"`
	FaultLevel  FaultLevel `json:"faultLevel" binding:"required"`
	FaultDesc   string     `json:"faultDesc" binding:"required"`
	Remark      string     `json:"remark"`
}

type StartRepairRequest struct {
	Repairer string `json:"repairer" binding:"required"`
}

type CompleteRepairRequest struct {
	RepairHours    float64         `json:"repairHours" binding:"required,min=0"`
	SpareParts     []RepairSpareItem `json:"spareParts"`
	RepairFee      float64         `json:"repairFee"`
	Remark         string          `json:"remark"`
}

type RepairSpareItem struct {
	SpareID  string `json:"spareId" binding:"required"`
	Quantity int    `json:"quantity" binding:"required,min=1"`
}

type CancelRepairRequest struct {
	Reason string `json:"reason" binding:"required"`
	Operator string `json:"operator" binding:"required"`
}
