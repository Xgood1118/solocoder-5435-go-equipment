package equipment

import (
	"equipment-management/internal/spare"
	"equipment-management/internal/store"
	"equipment-management/internal/util"
	"sort"
	"strings"
	"time"
)

func CreateEquipment(req *CreateEquipmentRequest) *Equipment {
	now := time.Now()
	eq := &Equipment{
		ID:            util.GenerateID(),
		EquipmentNo:   req.EquipmentNo,
		Name:          req.Name,
		Model:         req.Model,
		Manufacturer:  req.Manufacturer,
		FactoryDate:   req.FactoryDate,
		PurchaseDate:  req.PurchaseDate,
		OriginalValue: req.OriginalValue,
		NetValue:      req.NetValue,
		Workshop:      req.Workshop,
		Manager:       req.Manager,
		Status:        StatusInUse,
		Location:      req.Location,
		AssetCardNo:   req.AssetCardNo,
		SpareParts:    req.SpareParts,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	store.Equipments.Store(eq.ID, eq)
	return eq
}

func GetEquipment(id string) (*Equipment, bool) {
	val, ok := store.Equipments.Load(id)
	if !ok {
		return nil, false
	}
	return val.(*Equipment), true
}

func GetEquipmentByAssetCardNo(assetCardNo string) (*Equipment, bool) {
	var result *Equipment
	store.Equipments.Range(func(key, value interface{}) bool {
		eq := value.(*Equipment)
		if eq.AssetCardNo == assetCardNo {
			result = eq
			return false
		}
		return true
	})
	return result, result != nil
}

func GetEquipmentByNo(equipmentNo string) (*Equipment, bool) {
	var result *Equipment
	store.Equipments.Range(func(key, value interface{}) bool {
		eq := value.(*Equipment)
		if eq.EquipmentNo == equipmentNo {
			result = eq
			return false
		}
		return true
	})
	return result, result != nil
}

func UpdateEquipment(id string, req *UpdateEquipmentRequest) (*Equipment, bool) {
	eq, ok := GetEquipment(id)
	if !ok {
		return nil, false
	}

	if req.Name != "" {
		eq.Name = req.Name
	}
	if req.Model != "" {
		eq.Model = req.Model
	}
	if req.Manufacturer != "" {
		eq.Manufacturer = req.Manufacturer
	}
	if req.FactoryDate != "" {
		eq.FactoryDate = req.FactoryDate
	}
	if req.PurchaseDate != "" {
		eq.PurchaseDate = req.PurchaseDate
	}
	if req.OriginalValue > 0 {
		eq.OriginalValue = req.OriginalValue
	}
	if req.Workshop != "" {
		eq.Workshop = req.Workshop
	}
	if req.Manager != "" {
		eq.Manager = req.Manager
	}
	if req.Location != "" {
		eq.Location = req.Location
	}
	if req.SpareParts != nil {
		eq.SpareParts = req.SpareParts
	}
	eq.NetValue = req.NetValue
	eq.UpdatedAt = time.Now()

	store.Equipments.Store(id, eq)
	return eq, true
}

func DeleteEquipment(id string) bool {
	_, ok := store.Equipments.LoadAndDelete(id)
	return ok
}

func ListEquipments(workshop, status, keyword string, page, pageSize int) ([]*Equipment, int) {
	var list []*Equipment
	store.Equipments.Range(func(key, value interface{}) bool {
		eq := value.(*Equipment)
		if workshop != "" && !strings.Contains(eq.Workshop, workshop) {
			return true
		}
		if status != "" && string(eq.Status) != status {
			return true
		}
		if keyword != "" && !strings.Contains(eq.Name, keyword) &&
			!strings.Contains(eq.EquipmentNo, keyword) &&
			!strings.Contains(eq.Model, keyword) {
			return true
		}
		list = append(list, eq)
		return true
	})

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})

	total := len(list)
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= total {
		return []*Equipment{}, total
	}
	if end > total {
		end = total
	}

	return list[start:end], total
}

func ApplyStatusChange(equipmentID string, req *StatusChangeRequest) (*StatusApproval, bool) {
	eq, ok := GetEquipment(equipmentID)
	if !ok {
		return nil, false
	}

	if eq.Status == req.ToStatus {
		return nil, false
	}

	approval := &StatusApproval{
		ID:          util.GenerateID(),
		EquipmentID: equipmentID,
		FromStatus:  eq.Status,
		ToStatus:    req.ToStatus,
		Applicant:   req.Applicant,
		Reason:      req.Reason,
		Status:      "待审批",
		CreatedAt:   time.Now(),
	}
	store.StatusApprovals.Store(approval.ID, approval)
	return approval, true
}

func ApproveStatusChange(approvalID string, req *StatusApprovalRequest) (*StatusApproval, bool) {
	val, ok := store.StatusApprovals.Load(approvalID)
	if !ok {
		return nil, false
	}

	approval := val.(*StatusApproval)
	if approval.Status != "待审批" {
		return nil, false
	}

	approval.Approver = req.Approver
	approval.ApprovalOpinion = req.ApprovalOpinion
	approval.ApprovedAt = time.Now()

	if req.Approved {
		approval.Status = "已通过"
		eq, ok := GetEquipment(approval.EquipmentID)
		if ok {
			oldStatus := eq.Status
			eq.Status = approval.ToStatus
			eq.UpdatedAt = time.Now()
			store.Equipments.Store(eq.ID, eq)

			if approval.ToStatus == StatusScrapped {
				HandleEquipmentScrapped(eq.ID)
			}
			_ = oldStatus
		}
	} else {
		approval.Status = "已驳回"
	}

	store.StatusApprovals.Store(approvalID, approval)
	return approval, true
}

func HandleEquipmentScrapped(equipmentID string) {
	eq, ok := GetEquipment(equipmentID)
	if !ok {
		return
	}
	for _, spareID := range eq.SpareParts {
		spare.RemoveEquipmentFromSpare(spareID, equipmentID)
	}
}

func ListStatusApprovals(equipmentID, status string, page, pageSize int) ([]*StatusApproval, int) {
	var list []*StatusApproval
	store.StatusApprovals.Range(func(key, value interface{}) bool {
		approval := value.(*StatusApproval)
		if equipmentID != "" && approval.EquipmentID != equipmentID {
			return true
		}
		if status != "" && approval.Status != status {
			return true
		}
		list = append(list, approval)
		return true
	})

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})

	total := len(list)
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= total {
		return []*StatusApproval{}, total
	}
	if end > total {
		end = total
	}

	return list[start:end], total
}

func GetStatusApproval(id string) (*StatusApproval, bool) {
	val, ok := store.StatusApprovals.Load(id)
	if !ok {
		return nil, false
	}
	return val.(*StatusApproval), true
}
