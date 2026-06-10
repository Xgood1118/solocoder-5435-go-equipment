package downtime

import (
	"bytes"
	"equipment-management/internal/equipment"
	"equipment-management/internal/repair"
	"equipment-management/internal/store"
	"equipment-management/internal/util"
	"fmt"
	"sort"
	"time"

	"github.com/xuri/excelize/v2"
)

func GetFaultWeight(level string) float64 {
	switch level {
	case "紧急":
		return WeightEmergency
	case "一般":
		return WeightNormal
	case "轻微":
		return WeightMinor
	default:
		return 1.0
	}
}

func GenerateFromRepair(repairID string) (*DowntimeRecord, bool) {
	r, ok := repair.GetRepair(repairID)
	if !ok || r.Status != repair.RepairStatusCompleted {
		return nil, false
	}

	eq, ok := equipment.GetEquipment(r.EquipmentID)
	if !ok {
		return nil, false
	}

	endTime := r.FixTime
	duration := endTime.Sub(r.ReportTime).Minutes()
	weight := GetFaultWeight(string(r.FaultLevel))
	weightedDuration := duration * weight

	record := &DowntimeRecord{
		ID:               util.GenerateID(),
		EquipmentID:      r.EquipmentID,
		EquipmentNo:      r.EquipmentNo,
		EquipmentName:    r.EquipmentName,
		EquipmentModel:   eq.Model,
		Workshop:         eq.Workshop,
		RepairID:         repairID,
		FaultType:        string(r.FaultType),
		FaultLevel:       string(r.FaultLevel),
		StartTime:        r.ReportTime,
		EndTime:          endTime,
		Duration:         duration,
		WeightedDuration: weightedDuration,
		Weight:           weight,
		RepairFee:        r.RepairFee,
		Remark:           r.Remark,
		CreatedAt:        time.Now(),
	}
	store.DowntimeRecords.Store(record.ID, record)
	return record, true
}

func GetDowntimeRecord(id string) (*DowntimeRecord, bool) {
	val, ok := store.DowntimeRecords.Load(id)
	if !ok {
		return nil, false
	}
	return val.(*DowntimeRecord), true
}

func ListDowntimeRecords(equipmentID, workshop, faultLevel string, startTime, endTime time.Time, page, pageSize int) ([]*DowntimeRecord, int) {
	var list []*DowntimeRecord
	store.DowntimeRecords.Range(func(key, value interface{}) bool {
		record := value.(*DowntimeRecord)
		if equipmentID != "" && record.EquipmentID != equipmentID {
			return true
		}
		if workshop != "" && record.Workshop != workshop {
			return true
		}
		if faultLevel != "" && record.FaultLevel != faultLevel {
			return true
		}
		if !startTime.IsZero() && record.StartTime.Before(startTime) {
			return true
		}
		if !endTime.IsZero() && record.EndTime.After(endTime) {
			return true
		}
		list = append(list, record)
		return true
	})

	sort.Slice(list, func(i, j int) bool {
		return list[i].StartTime.After(list[j].StartTime)
	})

	total := len(list)
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= total {
		return []*DowntimeRecord{}, total
	}
	if end > total {
		end = total
	}

	return list[start:end], total
}

func GetOverallStats(startTime, endTime time.Time, workshop string) DowntimeStats {
	var stats DowntimeStats

	store.DowntimeRecords.Range(func(key, value interface{}) bool {
		record := value.(*DowntimeRecord)
		if workshop != "" && record.Workshop != workshop {
			return true
		}
		if !startTime.IsZero() && record.StartTime.Before(startTime) {
			return true
		}
		if !endTime.IsZero() && record.EndTime.After(endTime) {
			return true
		}

		stats.TotalDuration += record.Duration
		stats.WeightedDuration += record.WeightedDuration
		stats.TotalRepairFee += record.RepairFee
		stats.RepairCount++

		switch record.FaultLevel {
		case "紧急":
			stats.EmergencyCount++
		case "一般":
			stats.NormalCount++
		case "轻微":
			stats.MinorCount++
		}

		return true
	})

	return stats
}

func GetEquipmentStats(startTime, endTime time.Time, workshop string) []EquipmentDowntimeStats {
	equipMap := make(map[string]*EquipmentDowntimeStats)

	store.DowntimeRecords.Range(func(key, value interface{}) bool {
		record := value.(*DowntimeRecord)
		if workshop != "" && record.Workshop != workshop {
			return true
		}
		if !startTime.IsZero() && record.StartTime.Before(startTime) {
			return true
		}
		if !endTime.IsZero() && record.EndTime.After(endTime) {
			return true
		}

		if _, ok := equipMap[record.EquipmentID]; !ok {
			equipMap[record.EquipmentID] = &EquipmentDowntimeStats{
				EquipmentID:   record.EquipmentID,
				EquipmentNo:   record.EquipmentNo,
				EquipmentName: record.EquipmentName,
				Workshop:      record.Workshop,
				Model:         record.EquipmentModel,
			}
		}

		stats := equipMap[record.EquipmentID]
		stats.TotalDuration += record.Duration
		stats.WeightedDuration += record.WeightedDuration
		stats.TotalRepairFee += record.RepairFee
		stats.RepairCount++

		switch record.FaultLevel {
		case "紧急":
			stats.EmergencyCount++
		case "一般":
			stats.NormalCount++
		case "轻微":
			stats.MinorCount++
		}

		return true
	})

	var result []EquipmentDowntimeStats
	for _, v := range equipMap {
		result = append(result, *v)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].WeightedDuration > result[j].WeightedDuration
	})

	return result
}

func CalculateMTBF_MTTR(startTime, endTime time.Time) []ModelMTBFStats {
	modelMap := make(map[string]*modelStatsAccumulator)

	store.DowntimeRecords.Range(func(key, value interface{}) bool {
		record := value.(*DowntimeRecord)
		if !startTime.IsZero() && record.StartTime.Before(startTime) {
			return true
		}
		if !endTime.IsZero() && record.EndTime.After(endTime) {
			return true
		}

		model := record.EquipmentModel
		if model == "" {
			model = "未知型号"
		}

		if _, ok := modelMap[model]; !ok {
			modelMap[model] = &modelStatsAccumulator{
				model:    model,
				equipSet: make(map[string]bool),
			}
		}

		acc := modelMap[model]
		acc.failureCount++
		acc.totalDowntime += record.Duration
		acc.equipSet[record.EquipmentID] = true

		return true
	})

	var result []ModelMTBFStats
	periodHours := 24.0 * 30
	if !startTime.IsZero() && !endTime.IsZero() {
		periodHours = endTime.Sub(startTime).Hours()
	}

	for model, acc := range modelMap {
		equipCount := len(acc.equipSet)
		totalOperationalHours := float64(equipCount) * periodHours

		mtbf := 0.0
		mttr := 0.0
		if acc.failureCount > 0 {
			mtbf = totalOperationalHours / float64(acc.failureCount)
			mttr = acc.totalDowntime / float64(acc.failureCount)
		}

		result = append(result, ModelMTBFStats{
			EquipmentModel: model,
			EquipmentCount: equipCount,
			MTBF:           mtbf,
			MTTR:           mttr,
			FailureCount:   acc.failureCount,
			TotalDowntime:  acc.totalDowntime,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].MTBF < result[j].MTBF
	})

	return result
}

type modelStatsAccumulator struct {
	model         string
	equipSet      map[string]bool
	failureCount  int
	totalDowntime float64
}

func GetWorkshopStats(startTime, endTime time.Time) []WorkshopStats {
	workshopMap := make(map[string]*WorkshopStats)

	store.DowntimeRecords.Range(func(key, value interface{}) bool {
		record := value.(*DowntimeRecord)
		if !startTime.IsZero() && record.StartTime.Before(startTime) {
			return true
		}
		if !endTime.IsZero() && record.EndTime.After(endTime) {
			return true
		}

		workshop := record.Workshop
		if workshop == "" {
			workshop = "未分配"
		}

		if _, ok := workshopMap[workshop]; !ok {
			workshopMap[workshop] = &WorkshopStats{Workshop: workshop}
		}

		stats := workshopMap[workshop]
		stats.TotalDuration += record.Duration
		stats.WeightedDuration += record.WeightedDuration
		stats.TotalRepairFee += record.RepairFee
		stats.RepairCount++

		switch record.FaultLevel {
		case "紧急":
			stats.EmergencyCount++
		case "一般":
			stats.NormalCount++
		case "轻微":
			stats.MinorCount++
		}

		return true
	})

	var result []WorkshopStats
	for _, v := range workshopMap {
		result = append(result, *v)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].WeightedDuration > result[j].WeightedDuration
	})

	return result
}

func GetFaultTypeStats(startTime, endTime time.Time) []FaultTypeStats {
	typeMap := make(map[string]*FaultTypeStats)

	store.DowntimeRecords.Range(func(key, value interface{}) bool {
		record := value.(*DowntimeRecord)
		if !startTime.IsZero() && record.StartTime.Before(startTime) {
			return true
		}
		if !endTime.IsZero() && record.EndTime.After(endTime) {
			return true
		}

		faultType := record.FaultType
		if faultType == "" {
			faultType = "其他"
		}

		if _, ok := typeMap[faultType]; !ok {
			typeMap[faultType] = &FaultTypeStats{FaultType: faultType}
		}

		stats := typeMap[faultType]
		stats.Count++
		stats.TotalFee += record.RepairFee

		return true
	})

	var result []FaultTypeStats
	for _, v := range typeMap {
		result = append(result, *v)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Count > result[j].Count
	})

	return result
}

func ExportStatsExcel(startTime, endTime time.Time, workshop string) ([]byte, error) {
	f := excelize.NewFile()

	overall := GetOverallStats(startTime, endTime, workshop)
	sheet1 := "总览"
	f.SetSheetName("Sheet1", sheet1)

	headers := []string{"指标", "数值", "单位"}
	for i, h := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheet1, cell, h)
	}

	data := [][]interface{}{
		{"维修次数", overall.RepairCount, "次"},
		{"实际停机时间", overall.TotalDuration, "分钟"},
		{"折算停机时间", overall.WeightedDuration, "分钟"},
		{"总维修费用", overall.TotalRepairFee, "元"},
		{"紧急故障数", overall.EmergencyCount, "次"},
		{"一般故障数", overall.NormalCount, "次"},
		{"轻微故障数", overall.MinorCount, "次"},
	}
	for i, row := range data {
		for j, val := range row {
			cell := fmt.Sprintf("%c%d", 'A'+j, i+2)
			f.SetCellValue(sheet1, cell, val)
		}
	}

	sheet2 := "按设备统计"
	f.NewSheet(sheet2)
	equipHeaders := []string{"设备编号", "设备名称", "所属车间", "型号", "维修次数", "停机时间(分钟)", "折算停机(分钟)", "维修费用(元)"}
	for i, h := range equipHeaders {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheet2, cell, h)
	}

	equipStats := GetEquipmentStats(startTime, endTime, workshop)
	for i, s := range equipStats {
		row := i + 2
		f.SetCellValue(sheet2, fmt.Sprintf("A%d", row), s.EquipmentNo)
		f.SetCellValue(sheet2, fmt.Sprintf("B%d", row), s.EquipmentName)
		f.SetCellValue(sheet2, fmt.Sprintf("C%d", row), s.Workshop)
		f.SetCellValue(sheet2, fmt.Sprintf("D%d", row), s.Model)
		f.SetCellValue(sheet2, fmt.Sprintf("E%d", row), s.RepairCount)
		f.SetCellValue(sheet2, fmt.Sprintf("F%d", row), s.TotalDuration)
		f.SetCellValue(sheet2, fmt.Sprintf("G%d", row), s.WeightedDuration)
		f.SetCellValue(sheet2, fmt.Sprintf("H%d", row), s.TotalRepairFee)
	}

	sheet3 := "MTBF_MTTR"
	f.NewSheet(sheet3)
	mtbfHeaders := []string{"设备型号", "设备数量", "故障次数", "MTBF(小时)", "MTTR(分钟)", "总停机(分钟)"}
	for i, h := range mtbfHeaders {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheet3, cell, h)
	}

	mtbfStats := CalculateMTBF_MTTR(startTime, endTime)
	for i, s := range mtbfStats {
		row := i + 2
		f.SetCellValue(sheet3, fmt.Sprintf("A%d", row), s.EquipmentModel)
		f.SetCellValue(sheet3, fmt.Sprintf("B%d", row), s.EquipmentCount)
		f.SetCellValue(sheet3, fmt.Sprintf("C%d", row), s.FailureCount)
		f.SetCellValue(sheet3, fmt.Sprintf("D%d", row), round(s.MTBF, 2))
		f.SetCellValue(sheet3, fmt.Sprintf("E%d", row), round(s.MTTR, 2))
		f.SetCellValue(sheet3, fmt.Sprintf("F%d", row), round(s.TotalDowntime, 2))
	}

	sheet4 := "按车间统计"
	f.NewSheet(sheet4)
	workshopHeaders := []string{"车间", "维修次数", "停机时间(分钟)", "折算停机(分钟)", "维修费用(元)"}
	for i, h := range workshopHeaders {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheet4, cell, h)
	}

	workshopStats := GetWorkshopStats(startTime, endTime)
	for i, s := range workshopStats {
		row := i + 2
		f.SetCellValue(sheet4, fmt.Sprintf("A%d", row), s.Workshop)
		f.SetCellValue(sheet4, fmt.Sprintf("B%d", row), s.RepairCount)
		f.SetCellValue(sheet4, fmt.Sprintf("C%d", row), s.TotalDuration)
		f.SetCellValue(sheet4, fmt.Sprintf("D%d", row), s.WeightedDuration)
		f.SetCellValue(sheet4, fmt.Sprintf("E%d", row), s.TotalRepairFee)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func round(val float64, places int) float64 {
	multiplier := 1.0
	for i := 0; i < places; i++ {
		multiplier *= 10
	}
	return float64(int(val*multiplier+0.5)) / multiplier
}

func SyncFromRepairs() int {
	count := 0
	store.Repairs.Range(func(key, value interface{}) bool {
		r := value.(*repair.RepairRecord)
		if r.Status == repair.RepairStatusCompleted {
			exists := false
			store.DowntimeRecords.Range(func(_, v interface{}) bool {
				dr := v.(*DowntimeRecord)
				if dr.RepairID == r.ID {
					exists = true
					return false
				}
				return true
			})
			if !exists {
				if _, ok := GenerateFromRepair(r.ID); ok {
					count++
				}
			}
		}
		return true
	})
	return count
}
