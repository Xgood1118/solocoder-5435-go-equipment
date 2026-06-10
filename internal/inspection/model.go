package inspection

import "time"

type InspectionCycle string

const (
	CycleDaily   InspectionCycle = "日点检"
	CycleWeekly  InspectionCycle = "周点检"
	CycleMonthly InspectionCycle = "月点检"
	CycleYearly  InspectionCycle = "年点检"
)

type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "待点检"
	TaskStatusCompleted  TaskStatus = "已完成"
	TaskStatusMissed     TaskStatus = "漏检"
	TaskStatusException  TaskStatus = "异常"
)

type InspectionPlan struct {
	ID           string          `json:"id"`
	PlanName     string          `json:"planName"`
	EquipmentModel string        `json:"equipmentModel"`
	Cycle        InspectionCycle `json:"cycle"`
	Items        []InspectionItem `json:"items"`
	StandardScore int            `json:"standardScore"`
	CreatedAt    time.Time       `json:"createdAt"`
	UpdatedAt    time.Time       `json:"updatedAt"`
}

type InspectionItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Standard  string `json:"standard"`
	MaxScore  int    `json:"maxScore"`
}

type InspectionTask struct {
	ID            string     `json:"id"`
	PlanID        string     `json:"planId"`
	PlanName      string     `json:"planName"`
	EquipmentID   string     `json:"equipmentId"`
	EquipmentNo   string     `json:"equipmentNo"`
	EquipmentName string     `json:"equipmentName"`
	Workshop      string     `json:"workshop"`
	PlanDate      string     `json:"planDate"`
	Operator      string     `json:"operator,omitempty"`
	Status        TaskStatus `json:"status"`
	TotalScore    int        `json:"totalScore,omitempty"`
	PhotoUrls     []string   `json:"photoUrls,omitempty"`
	Remark        string     `json:"remark,omitempty"`
	CheckTime     time.Time  `json:"checkTime,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	MissedDays    int        `json:"missedDays,omitempty"`
	Escalated     bool       `json:"escalated,omitempty"`
}

type InspectionException struct {
	ID            string    `json:"id"`
	TaskID        string    `json:"taskId"`
	EquipmentID   string    `json:"equipmentId"`
	EquipmentNo   string    `json:"equipmentNo"`
	EquipmentName string    `json:"equipmentName"`
	Type          string    `json:"type"`
	Description   string    `json:"description"`
	Severity      string    `json:"severity"`
	RepairID      string    `json:"repairId,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
	Resolved      bool      `json:"resolved"`
	ResolvedAt    time.Time `json:"resolvedAt,omitempty"`
}

type CreatePlanRequest struct {
	PlanName       string           `json:"planName" binding:"required"`
	EquipmentModel string           `json:"equipmentModel" binding:"required"`
	Cycle          InspectionCycle  `json:"cycle" binding:"required"`
	Items          []InspectionItem `json:"items"`
	StandardScore  int              `json:"standardScore"`
}

type UpdatePlanRequest struct {
	PlanName       string           `json:"planName"`
	EquipmentModel string           `json:"equipmentModel"`
	Cycle          InspectionCycle  `json:"cycle"`
	Items          []InspectionItem `json:"items"`
	StandardScore  int              `json:"standardScore"`
}

type SubmitInspectionRequest struct {
	Operator  string   `json:"operator" binding:"required"`
	TotalScore int     `json:"totalScore" binding:"required,min=0,max=5"`
	PhotoUrls []string `json:"photoUrls"`
	Remark    string   `json:"remark"`
}

type GenerateTasksRequest struct {
	Date string `json:"date"`
}
