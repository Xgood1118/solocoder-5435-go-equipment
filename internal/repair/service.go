package repair

import (
	"equipment-management/internal/equipment"
	"equipment-management/internal/spare"
	"equipment-management/internal/store"
	"equipment-management/internal/util"
	"fmt"
	"sort"
	"strings"
	"time"
)

func CreateRepair(req *CreateRepairRequest) (*RepairRecord, error) {
	eq, ok := equipment.GetEquipment(req.EquipmentID)
	if !ok {
		return nil, fmt.Errorf("设备不存在")
	}

	if eq.Status == equipment.StatusScrapped {
		return nil, fmt.Errorf("设备已报废，无法报修")
	}

	now := time.Now()
	repair := &RepairRecord{
		ID:            util.GenerateID(),
		RepairNo:      fmt.Sprintf("WX%s%04d", now.Format("20060102"), time.Now().Unix()%10000),
		EquipmentID:   req.EquipmentID,
		EquipmentNo:   eq.EquipmentNo,
		EquipmentName: eq.Name,
		ReportTime:    now,
		Reporter:      req.Reporter,
		FaultType:     req.FaultType,
		FaultLevel:    req.FaultLevel,
		FaultDesc:     req.FaultDesc,
		Status:        RepairStatusPending,
		Remark:        req.Remark,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	store.Repairs.Store(repair.ID, repair)

	updateEquipmentStatus(req.EquipmentID, equipment.StatusRepairing)

	return repair, nil
}

func GetRepair(id string) (*RepairRecord, bool) {
	val, ok := store.Repairs.Load(id)
	if !ok {
		return nil, false
	}
	return val.(*RepairRecord), true
}

func GetRepairByNo(repairNo string) (*RepairRecord, bool) {
	var result *RepairRecord
	store.Repairs.Range(func(key, value interface{}) bool {
		repair := value.(*RepairRecord)
		if repair.RepairNo == repairNo {
			result = repair
			return false
		}
		return true
	})
	return result, result != nil
}

func StartRepair(id string, req *StartRepairRequest) (*RepairRecord, error) {
	repair, ok := GetRepair(id)
	if !ok {
		return nil, fmt.Errorf("维修记录不存在")
	}

	if repair.Status != RepairStatusPending {
		return nil, fmt.Errorf("当前状态不可开始维修")
	}

	repair.Status = RepairStatusRepairing
	repair.Repairer = req.Repairer
	repair.UpdatedAt = time.Now()
	store.Repairs.Store(id, repair)

	return repair, nil
}

func CompleteRepair(id string, req *CompleteRepairRequest) (*RepairRecord, error) {
	repair, ok := GetRepair(id)
	if !ok {
		return nil, fmt.Errorf("维修记录不存在")
	}

	if repair.Status != RepairStatusRepairing && repair.Status != RepairStatusPending {
		return nil, fmt.Errorf("当前状态不可完成维修")
	}

	var usedSpareParts []UsedSparePart
	totalSpareFee := 0.0

	for _, item := range req.SpareParts {
		sp, exists := spare.GetSpare(item.SpareID)
		if !exists {
			return nil, fmt.Errorf("备件不存在: %s", item.SpareID)
		}

		outReq := &spare.StockOutRequest{
			Quantity: item.Quantity,
			RepairID: id,
			Operator: repair.Repairer,
			Remark:   "维修出库",
		}
		record, err := spare.StockOut(item.SpareID, outReq)
		if err != nil {
			for _, used := range usedSpareParts {
				spare.RollbackStockOut(used.StockOutRecordID)
			}
			return nil, fmt.Errorf("备件 %s 出库失败: %v", sp.Name, err)
		}

		subTotal := float64(record.Quantity) * record.UnitPrice
		totalSpareFee += subTotal

		usedSpareParts = append(usedSpareParts, UsedSparePart{
			StockOutRecordID: record.ID,
			SpareID:          record.SpareID,
			SpareNo:          record.SpareNo,
			SpareName:        record.SpareName,
			Quantity:         record.Quantity,
			UnitPrice:        record.UnitPrice,
			SubTotal:         subTotal,
		})
	}

	now := time.Now()
	repair.Status = RepairStatusCompleted
	repair.RepairHours = req.RepairHours
	repair.UsedSpareParts = usedSpareParts
	repair.RepairFee = req.RepairFee + totalSpareFee
	repair.FixTime = now
	repair.Remark = req.Remark
	repair.UpdatedAt = now
	store.Repairs.Store(id, repair)

	updateEquipmentStatus(repair.EquipmentID, equipment.StatusInUse)

	return repair, nil
}

func CancelRepair(id string, req *CancelRepairRequest) (*RepairRecord, error) {
	repair, ok := GetRepair(id)
	if !ok {
		return nil, fmt.Errorf("维修记录不存在")
	}

	if repair.Status == RepairStatusCancelled {
		return nil, fmt.Errorf("维修记录已作废")
	}
	if repair.Status == RepairStatusCompleted {
		return nil, fmt.Errorf("已完成的维修记录不可作废")
	}

	if repair.Status == RepairStatusRepairing && len(repair.UsedSpareParts) > 0 {
		if err := spare.RollbackStockOutByRepairID(id); err != nil {
			return nil, fmt.Errorf("备件回滚失败: %v", err)
		}
	}

	repair.Status = RepairStatusCancelled
	repair.Remark = req.Reason
	repair.UpdatedAt = time.Now()
	store.Repairs.Store(id, repair)

	eq, _ := equipment.GetEquipment(repair.EquipmentID)
	if eq != nil && eq.Status == equipment.StatusRepairing {
		updateEquipmentStatus(repair.EquipmentID, equipment.StatusInUse)
	}

	return repair, nil
}

func updateEquipmentStatus(equipmentID string, status equipment.EquipmentStatus) {
	eq, ok := equipment.GetEquipment(equipmentID)
	if !ok {
		return
	}

	if eq.Status == equipment.StatusScrapped {
		return
	}

	eq.Status = status
	eq.UpdatedAt = time.Now()
	store.Equipments.Store(equipmentID, eq)
}

func DeleteRepair(id string) bool {
	_, ok := store.Repairs.LoadAndDelete(id)
	return ok
}

func ListRepairs(equipmentID, status, faultType, faultLevel, workshop string, page, pageSize int) ([]*RepairRecord, int) {
	var list []*RepairRecord
	store.Repairs.Range(func(key, value interface{}) bool {
		repair := value.(*RepairRecord)
		if equipmentID != "" && repair.EquipmentID != equipmentID {
			return true
		}
		if status != "" && string(repair.Status) != status {
			return true
		}
		if faultType != "" && string(repair.FaultType) != faultType {
			return true
		}
		if faultLevel != "" && string(repair.FaultLevel) != faultLevel {
			return true
		}
		if workshop != "" {
			eq, ok := equipment.GetEquipment(repair.EquipmentID)
			if !ok || !strings.Contains(eq.Workshop, workshop) {
				return true
			}
		}
		list = append(list, repair)
		return true
	})

	sort.Slice(list, func(i, j int) bool {
		return list[i].ReportTime.After(list[j].ReportTime)
	})

	total := len(list)
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= total {
		return []*RepairRecord{}, total
	}
	if end > total {
		end = total
	}

	return list[start:end], total
}

func GetRepairsByEquipment(equipmentID string) []*RepairRecord {
	var list []*RepairRecord
	store.Repairs.Range(func(key, value interface{}) bool {
		repair := value.(*RepairRecord)
		if repair.EquipmentID == equipmentID {
			list = append(list, repair)
		}
		return true
	})

	sort.Slice(list, func(i, j int) bool {
		return list[i].ReportTime.After(list[j].ReportTime)
	})

	return list
}

func GetTotalRepairFee(equipmentID string) float64 {
	var total float64
	store.Repairs.Range(func(key, value interface{}) bool {
		repair := value.(*RepairRecord)
		if repair.EquipmentID == equipmentID && repair.Status == RepairStatusCompleted {
			total += repair.RepairFee
		}
		return true
	})
	return total
}
