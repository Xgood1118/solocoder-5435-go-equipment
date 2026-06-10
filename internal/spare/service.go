package spare

import (
	"equipment-management/internal/store"
	"equipment-management/internal/util"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

var stockMutex sync.Mutex

func CreateSpare(req *CreateSpareRequest) *SparePart {
	now := time.Now()
	spare := &SparePart{
		ID:            util.GenerateID(),
		SpareNo:       req.SpareNo,
		Name:          req.Name,
		Model:         req.Model,
		Specification: req.Specification,
		Unit:          req.Unit,
		UnitPrice:     req.UnitPrice,
		Stock:         req.Stock,
		SafetyStock:   req.SafetyStock,
		Supplier:      req.Supplier,
		Location:      req.Location,
		EquipmentIDs:  req.EquipmentIDs,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	store.Spares.Store(spare.ID, spare)
	return spare
}

func GetSpare(id string) (*SparePart, bool) {
	val, ok := store.Spares.Load(id)
	if !ok {
		return nil, false
	}
	return val.(*SparePart), true
}

func GetSpareByNo(spareNo string) (*SparePart, bool) {
	var result *SparePart
	store.Spares.Range(func(key, value interface{}) bool {
		spare := value.(*SparePart)
		if spare.SpareNo == spareNo {
			result = spare
			return false
		}
		return true
	})
	return result, result != nil
}

func UpdateSpare(id string, req *UpdateSpareRequest) (*SparePart, bool) {
	spare, ok := GetSpare(id)
	if !ok {
		return nil, false
	}

	if req.Name != "" {
		spare.Name = req.Name
	}
	if req.Model != "" {
		spare.Model = req.Model
	}
	if req.Specification != "" {
		spare.Specification = req.Specification
	}
	if req.Unit != "" {
		spare.Unit = req.Unit
	}
	if req.UnitPrice > 0 {
		spare.UnitPrice = req.UnitPrice
	}
	if req.SafetyStock >= 0 {
		spare.SafetyStock = req.SafetyStock
	}
	if req.Supplier != "" {
		spare.Supplier = req.Supplier
	}
	if req.Location != "" {
		spare.Location = req.Location
	}
	if req.EquipmentIDs != nil {
		spare.EquipmentIDs = req.EquipmentIDs
	}
	spare.UpdatedAt = time.Now()

	store.Spares.Store(id, spare)
	return spare, true
}

func DeleteSpare(id string) bool {
	_, ok := store.Spares.LoadAndDelete(id)
	return ok
}

func ListSpares(keyword, supplier string, lowStockOnly bool, page, pageSize int) ([]*SparePart, int) {
	var list []*SparePart
	store.Spares.Range(func(key, value interface{}) bool {
		spare := value.(*SparePart)
		if keyword != "" && !strings.Contains(spare.Name, keyword) &&
			!strings.Contains(spare.SpareNo, keyword) &&
			!strings.Contains(spare.Model, keyword) {
			return true
		}
		if supplier != "" && !strings.Contains(spare.Supplier, supplier) {
			return true
		}
		if lowStockOnly && spare.Stock > spare.SafetyStock {
			return true
		}
		list = append(list, spare)
		return true
	})

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})

	total := len(list)
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= total {
		return []*SparePart{}, total
	}
	if end > total {
		end = total
	}

	return list[start:end], total
}

func StockIn(spareID string, req *StockInRequest) (*StockInRecord, bool) {
	stockMutex.Lock()
	defer stockMutex.Unlock()

	spare, ok := GetSpare(spareID)
	if !ok {
		return nil, false
	}

	spare.Stock += req.Quantity
	if req.UnitPrice > 0 {
		spare.UnitPrice = req.UnitPrice
	}
	spare.UpdatedAt = time.Now()
	store.Spares.Store(spareID, spare)

	record := &StockInRecord{
		ID:        util.GenerateID(),
		SpareID:   spareID,
		SpareNo:   spare.SpareNo,
		SpareName: spare.Name,
		Quantity:  req.Quantity,
		UnitPrice: req.UnitPrice,
		Operator:  req.Operator,
		InTime:    time.Now(),
		Source:    req.Source,
		Remark:    req.Remark,
	}
	store.StockInRecords.Store(record.ID, record)

	return record, true
}

func StockOut(spareID string, req *StockOutRequest) (*StockOutRecord, error) {
	stockMutex.Lock()
	defer stockMutex.Unlock()

	spare, ok := GetSpare(spareID)
	if !ok {
		return nil, fmt.Errorf("备件不存在")
	}

	if spare.Stock < req.Quantity {
		return nil, fmt.Errorf("库存不足，当前库存: %d", spare.Stock)
	}

	spare.Stock -= req.Quantity
	spare.UpdatedAt = time.Now()
	store.Spares.Store(spareID, spare)

	record := &StockOutRecord{
		ID:         util.GenerateID(),
		SpareID:    spareID,
		SpareNo:    spare.SpareNo,
		SpareName:  spare.Name,
		Quantity:   req.Quantity,
		UnitPrice:  spare.UnitPrice,
		RepairID:   req.RepairID,
		Operator:   req.Operator,
		OutTime:    time.Now(),
		RolledBack: false,
		Remark:     req.Remark,
	}
	store.StockOutRecords.Store(record.ID, record)

	return record, nil
}

func RollbackStockOut(stockOutID string) (*StockOutRecord, error) {
	stockMutex.Lock()
	defer stockMutex.Unlock()

	val, ok := store.StockOutRecords.Load(stockOutID)
	if !ok {
		return nil, fmt.Errorf("出库记录不存在")
	}

	record := val.(*StockOutRecord)
	if record.RolledBack {
		return nil, fmt.Errorf("该出库记录已回滚")
	}

	spare, ok := GetSpare(record.SpareID)
	if !ok {
		return nil, fmt.Errorf("备件不存在")
	}

	spare.Stock += record.Quantity
	spare.UpdatedAt = time.Now()
	store.Spares.Store(spare.ID, spare)

	record.RolledBack = true
	record.RollbackAt = time.Now()
	store.StockOutRecords.Store(stockOutID, record)

	return record, nil
}

func RollbackStockOutByRepairID(repairID string) error {
	stockMutex.Lock()
	defer stockMutex.Unlock()

	var recordsToRollback []*StockOutRecord
	store.StockOutRecords.Range(func(key, value interface{}) bool {
		record := value.(*StockOutRecord)
		if record.RepairID == repairID && !record.RolledBack {
			recordsToRollback = append(recordsToRollback, record)
		}
		return true
	})

	for _, record := range recordsToRollback {
		spare, ok := GetSpare(record.SpareID)
		if !ok {
			continue
		}

		spare.Stock += record.Quantity
		spare.UpdatedAt = time.Now()
		store.Spares.Store(spare.ID, spare)

		record.RolledBack = true
		record.RollbackAt = time.Now()
		store.StockOutRecords.Store(record.ID, record)
	}

	return nil
}

func ListStockOutRecords(spareID, repairID string, page, pageSize int) ([]*StockOutRecord, int) {
	var list []*StockOutRecord
	store.StockOutRecords.Range(func(key, value interface{}) bool {
		record := value.(*StockOutRecord)
		if spareID != "" && record.SpareID != spareID {
			return true
		}
		if repairID != "" && record.RepairID != repairID {
			return true
		}
		list = append(list, record)
		return true
	})

	sort.Slice(list, func(i, j int) bool {
		return list[i].OutTime.After(list[j].OutTime)
	})

	total := len(list)
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= total {
		return []*StockOutRecord{}, total
	}
	if end > total {
		end = total
	}

	return list[start:end], total
}

func ListStockInRecords(spareID string, page, pageSize int) ([]*StockInRecord, int) {
	var list []*StockInRecord
	store.StockInRecords.Range(func(key, value interface{}) bool {
		record := value.(*StockInRecord)
		if spareID != "" && record.SpareID != spareID {
			return true
		}
		list = append(list, record)
		return true
	})

	sort.Slice(list, func(i, j int) bool {
		return list[i].InTime.After(list[j].InTime)
	})

	total := len(list)
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= total {
		return []*StockInRecord{}, total
	}
	if end > total {
		end = total
	}

	return list[start:end], total
}

func GetLowStockSpares() []*SparePart {
	var list []*SparePart
	store.Spares.Range(func(key, value interface{}) bool {
		spare := value.(*SparePart)
		if spare.Stock <= spare.SafetyStock {
			list = append(list, spare)
		}
		return true
	})
	return list
}

func CreatePurchaseRequest(req *CreatePurchaseRequest) (*PurchaseRequest, bool) {
	spare, ok := GetSpare(req.SpareID)
	if !ok {
		return nil, false
	}

	now := time.Now()
	pr := &PurchaseRequest{
		ID:            util.GenerateID(),
		RequestNo:     fmt.Sprintf("CG%04d%s", time.Now().Unix()%10000, util.GenerateID()[:4]),
		SpareID:       req.SpareID,
		SpareNo:       spare.SpareNo,
		SpareName:     spare.Name,
		Quantity:      req.Quantity,
		ExpectedPrice: spare.UnitPrice * float64(req.Quantity),
		Applicant:     req.Applicant,
		Reason:        req.Reason,
		Status:        "待审批",
		CreatedAt:     now,
	}
	store.PurchaseRequests.Store(pr.ID, pr)
	return pr, true
}

func ApprovePurchaseRequest(id string, req *ApprovePurchaseRequest) (*PurchaseRequest, bool) {
	val, ok := store.PurchaseRequests.Load(id)
	if !ok {
		return nil, false
	}

	pr := val.(*PurchaseRequest)
	if pr.Status != "待审批" {
		return nil, false
	}

	pr.Approver = req.Approver
	pr.ApprovalOpinion = req.ApprovalOpinion
	pr.ApprovedAt = time.Now()

	if req.Approved {
		pr.Status = "已通过"
	} else {
		pr.Status = "已驳回"
	}

	store.PurchaseRequests.Store(id, pr)
	return pr, true
}

func ListPurchaseRequests(spareID, status string, page, pageSize int) ([]*PurchaseRequest, int) {
	var list []*PurchaseRequest
	store.PurchaseRequests.Range(func(key, value interface{}) bool {
		pr := value.(*PurchaseRequest)
		if spareID != "" && pr.SpareID != spareID {
			return true
		}
		if status != "" && pr.Status != status {
			return true
		}
		list = append(list, pr)
		return true
	})

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})

	total := len(list)
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= total {
		return []*PurchaseRequest{}, total
	}
	if end > total {
		end = total
	}

	return list[start:end], total
}

func GetPurchaseRequest(id string) (*PurchaseRequest, bool) {
	val, ok := store.PurchaseRequests.Load(id)
	if !ok {
		return nil, false
	}
	return val.(*PurchaseRequest), true
}

func RemoveEquipmentFromSpare(spareID, equipmentID string) {
	spare, ok := GetSpare(spareID)
	if !ok {
		return
	}

	var newIDs []string
	for _, id := range spare.EquipmentIDs {
		if id != equipmentID {
			newIDs = append(newIDs, id)
		}
	}
	spare.EquipmentIDs = newIDs
	spare.UpdatedAt = time.Now()
	store.Spares.Store(spareID, spare)
}
