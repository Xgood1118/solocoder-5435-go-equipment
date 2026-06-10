package downtime

import "time"

const (
	WeightEmergency = 1.0
	WeightNormal    = 0.5
	WeightMinor     = 0.1
)

type DowntimeRecord struct {
	ID            string    `json:"id"`
	EquipmentID   string    `json:"equipmentId"`
	EquipmentNo   string    `json:"equipmentNo"`
	EquipmentName string    `json:"equipmentName"`
	EquipmentModel string   `json:"equipmentModel"`
	Workshop      string    `json:"workshop"`
	RepairID      string    `json:"repairId,omitempty"`
	FaultType     string    `json:"faultType"`
	FaultLevel    string    `json:"faultLevel"`
	StartTime     time.Time `json:"startTime"`
	EndTime       time.Time `json:"endTime,omitempty"`
	Duration      float64   `json:"duration"`
	WeightedDuration float64 `json:"weightedDuration"`
	Weight        float64   `json:"weight"`
	RepairFee     float64   `json:"repairFee"`
	Remark        string    `json:"remark"`
	CreatedAt     time.Time `json:"createdAt"`
}

type DowntimeStats struct {
	TotalDuration       float64 `json:"totalDuration"`
	WeightedDuration    float64 `json:"weightedDuration"`
	TotalRepairFee      float64 `json:"totalRepairFee"`
	RepairCount         int     `json:"repairCount"`
	EmergencyCount      int     `json:"emergencyCount"`
	NormalCount         int     `json:"normalCount"`
	MinorCount          int     `json:"minorCount"`
}

type EquipmentDowntimeStats struct {
	EquipmentID   string  `json:"equipmentId"`
	EquipmentNo   string  `json:"equipmentNo"`
	EquipmentName string  `json:"equipmentName"`
	Workshop      string  `json:"workshop"`
	Model         string  `json:"model"`
	DowntimeStats
}

type ModelMTBFStats struct {
	EquipmentModel string  `json:"equipmentModel"`
	EquipmentCount int     `json:"equipmentCount"`
	MTBF           float64 `json:"mtbf"`
	MTTR           float64 `json:"mttr"`
	FailureCount   int     `json:"failureCount"`
	TotalDowntime  float64 `json:"totalDowntime"`
}

type WorkshopStats struct {
	Workshop string `json:"workshop"`
	DowntimeStats
}

type FaultTypeStats struct {
	FaultType string `json:"faultType"`
	Count     int    `json:"count"`
	TotalFee  float64 `json:"totalFee"`
}
