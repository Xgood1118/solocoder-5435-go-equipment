package inspection

import (
	"equipment-management/internal/equipment"
	"equipment-management/internal/repair"
	"equipment-management/internal/store"
	"equipment-management/internal/util"
	"fmt"
	"sort"
	"time"
)

func CreatePlan(req *CreatePlanRequest) *InspectionPlan {
	now := time.Now()
	plan := &InspectionPlan{
		ID:             util.GenerateID(),
		PlanName:       req.PlanName,
		EquipmentModel: req.EquipmentModel,
		Cycle:          req.Cycle,
		Items:          req.Items,
		StandardScore:  req.StandardScore,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	store.InspectionPlans.Store(plan.ID, plan)
	return plan
}

func GetPlan(id string) (*InspectionPlan, bool) {
	val, ok := store.InspectionPlans.Load(id)
	if !ok {
		return nil, false
	}
	return val.(*InspectionPlan), true
}

func UpdatePlan(id string, req *UpdatePlanRequest) (*InspectionPlan, bool) {
	plan, ok := GetPlan(id)
	if !ok {
		return nil, false
	}

	if req.PlanName != "" {
		plan.PlanName = req.PlanName
	}
	if req.EquipmentModel != "" {
		plan.EquipmentModel = req.EquipmentModel
	}
	if req.Cycle != "" {
		plan.Cycle = req.Cycle
	}
	if req.Items != nil {
		plan.Items = req.Items
	}
	if req.StandardScore > 0 {
		plan.StandardScore = req.StandardScore
	}
	plan.UpdatedAt = time.Now()

	store.InspectionPlans.Store(id, plan)
	return plan, true
}

func DeletePlan(id string) bool {
	_, ok := store.InspectionPlans.LoadAndDelete(id)
	return ok
}

func ListPlans(equipmentModel string, cycle InspectionCycle, page, pageSize int) ([]*InspectionPlan, int) {
	var list []*InspectionPlan
	store.InspectionPlans.Range(func(key, value interface{}) bool {
		plan := value.(*InspectionPlan)
		if equipmentModel != "" && plan.EquipmentModel != equipmentModel {
			return true
		}
		if cycle != "" && plan.Cycle != cycle {
			return true
		}
		list = append(list, plan)
		return true
	})

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})

	total := len(list)
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= total {
		return []*InspectionPlan{}, total
	}
	if end > total {
		end = total
	}

	return list[start:end], total
}

func GenerateDailyTasks(date string) (int, error) {
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	today, err := time.Parse("2006-01-02", date)
	if err != nil {
		return 0, err
	}

	generatedCount := 0
	var plans []*InspectionPlan
	store.InspectionPlans.Range(func(key, value interface{}) bool {
		plan := value.(*InspectionPlan)
		plans = append(plans, plan)
		return true
	})

	for _, plan := range plans {
		if !shouldGenerateTask(plan.Cycle, today) {
			continue
		}

		var targetEquipments []*equipment.Equipment
		store.Equipments.Range(func(key, value interface{}) bool {
			eq := value.(*equipment.Equipment)
			if eq.Model == plan.EquipmentModel && eq.Status != equipment.StatusScrapped {
				targetEquipments = append(targetEquipments, eq)
			}
			return true
		})

		for _, eq := range targetEquipments {
			if !taskExists(eq.ID, plan.ID, date) {
				task := &InspectionTask{
					ID:            util.GenerateID(),
					PlanID:        plan.ID,
					PlanName:      plan.PlanName,
					EquipmentID:   eq.ID,
					EquipmentNo:   eq.EquipmentNo,
					EquipmentName: eq.Name,
					Workshop:      eq.Workshop,
					PlanDate:      date,
					Status:        TaskStatusPending,
					CreatedAt:     time.Now(),
					UpdatedAt:     time.Now(),
				}
				store.InspectionTasks.Store(task.ID, task)
				generatedCount++
			}
		}
	}

	return generatedCount, nil
}

func shouldGenerateTask(cycle InspectionCycle, date time.Time) bool {
	switch cycle {
	case CycleDaily:
		return true
	case CycleWeekly:
		return date.Weekday() == time.Monday
	case CycleMonthly:
		return date.Day() == 1
	case CycleYearly:
		return date.Month() == time.January && date.Day() == 1
	default:
		return false
	}
}

func taskExists(equipmentID, planID, date string) bool {
	found := false
	store.InspectionTasks.Range(func(key, value interface{}) bool {
		task := value.(*InspectionTask)
		if task.EquipmentID == equipmentID && task.PlanID == planID && task.PlanDate == date {
			found = true
			return false
		}
		return true
	})
	return found
}

func GetTask(id string) (*InspectionTask, bool) {
	val, ok := store.InspectionTasks.Load(id)
	if !ok {
		return nil, false
	}
	return val.(*InspectionTask), true
}

func SubmitInspection(taskID string, req *SubmitInspectionRequest) (*InspectionTask, error) {
	task, ok := GetTask(taskID)
	if !ok {
		return nil, fmt.Errorf("点检任务不存在")
	}

	if task.Status == TaskStatusCompleted || task.Status == TaskStatusException {
		return nil, fmt.Errorf("任务已完成，不可重复提交")
	}

	now := time.Now()
	task.Operator = req.Operator
	task.TotalScore = req.TotalScore
	task.PhotoUrls = req.PhotoUrls
	task.Remark = req.Remark
	task.CheckTime = now
	task.UpdatedAt = now

	if req.TotalScore < 3 {
		task.Status = TaskStatusException

		repairID := autoGenerateRepair(task)
		createException(task, "score", fmt.Sprintf("点检得分%d分，低于3分，自动生成报修", req.TotalScore), "一般", repairID)
	} else {
		task.Status = TaskStatusCompleted
	}

	store.InspectionTasks.Store(taskID, task)
	return task, nil
}

func autoGenerateRepair(task *InspectionTask) string {
	req := &repair.CreateRepairRequest{
		EquipmentID: task.EquipmentID,
		Reporter:    task.Operator,
		FaultType:   repair.FaultMechanical,
		FaultLevel:  repair.LevelNormal,
		FaultDesc:   fmt.Sprintf("点检异常自动生成报修：%s", task.Remark),
		Remark:      "点检异常自动生成",
	}

	newRepair, err := repair.CreateRepair(req)
	if err != nil {
		return ""
	}
	return newRepair.ID
}

func createException(task *InspectionTask, exType, description, severity, repairID string) *InspectionException {
	ex := &InspectionException{
		ID:            util.GenerateID(),
		TaskID:        task.ID,
		EquipmentID:   task.EquipmentID,
		EquipmentNo:   task.EquipmentNo,
		EquipmentName: task.EquipmentName,
		Type:          exType,
		Description:   description,
		Severity:      severity,
		RepairID:      repairID,
		CreatedAt:     time.Now(),
		Resolved:      false,
	}
	store.InspectionExceptions.Store(ex.ID, ex)
	return ex
}

func ListTasks(equipmentID, status, workshop, date string, page, pageSize int) ([]*InspectionTask, int) {
	CheckMissedInspections()

	var list []*InspectionTask
	store.InspectionTasks.Range(func(key, value interface{}) bool {
		task := value.(*InspectionTask)
		if equipmentID != "" && task.EquipmentID != equipmentID {
			return true
		}
		if status != "" && string(task.Status) != status {
			return true
		}
		if workshop != "" && task.Workshop != workshop {
			return true
		}
		if date != "" && task.PlanDate != date {
			return true
		}
		list = append(list, task)
		return true
	})

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})

	total := len(list)
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= total {
		return []*InspectionTask{}, total
	}
	if end > total {
		end = total
	}

	return list[start:end], total
}

func CheckMissedInspections() int {
	today := time.Now().Format("2006-01-02")
	escalatedCount := 0

	store.InspectionTasks.Range(func(key, value interface{}) bool {
		task := value.(*InspectionTask)

		if task.Status == TaskStatusCompleted || task.Status == TaskStatusException {
			return true
		}

		planDate, err := time.Parse("2006-01-02", task.PlanDate)
		if err != nil {
			return true
		}

		todayTime, _ := time.Parse("2006-01-02", today)
		daysMissed := int(todayTime.Sub(planDate).Hours() / 24)

		if daysMissed < 1 {
			return true
		}

		task.MissedDays = daysMissed

		if daysMissed >= 1 && task.Status == TaskStatusPending {
			task.Status = TaskStatusMissed
			task.UpdatedAt = time.Now()
		}

		if daysMissed >= 3 && !task.Escalated {
			task.Escalated = true
			task.UpdatedAt = time.Now()

			createException(task, "missed",
				fmt.Sprintf("连续%d天漏检，自动升级异常通知车间主任", daysMissed),
				"严重", "")
			escalatedCount++
		}

		store.InspectionTasks.Store(task.ID, task)
		return true
	})

	return escalatedCount
}

func ListExceptions(equipmentID, status string, page, pageSize int) ([]*InspectionException, int) {
	CheckMissedInspections()

	var list []*InspectionException
	store.InspectionExceptions.Range(func(key, value interface{}) bool {
		ex := value.(*InspectionException)
		if equipmentID != "" && ex.EquipmentID != equipmentID {
			return true
		}
		if status == "resolved" && !ex.Resolved {
			return true
		}
		if status == "unresolved" && ex.Resolved {
			return true
		}
		list = append(list, ex)
		return true
	})

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})

	total := len(list)
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= total {
		return []*InspectionException{}, total
	}
	if end > total {
		end = total
	}

	return list[start:end], total
}

func ResolveException(id string) (*InspectionException, bool) {
	val, ok := store.InspectionExceptions.Load(id)
	if !ok {
		return nil, false
	}

	ex := val.(*InspectionException)
	ex.Resolved = true
	ex.ResolvedAt = time.Now()
	store.InspectionExceptions.Store(id, ex)
	return ex, true
}

func GetTasksByEquipment(equipmentID string) []*InspectionTask {
	var list []*InspectionTask
	store.InspectionTasks.Range(func(key, value interface{}) bool {
		task := value.(*InspectionTask)
		if task.EquipmentID == equipmentID {
			list = append(list, task)
		}
		return true
	})

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})

	return list
}

func ScanAndGetTask(equipmentID, date string) (*InspectionTask, bool) {
	CheckMissedInspections()

	var result *InspectionTask
	store.InspectionTasks.Range(func(key, value interface{}) bool {
		task := value.(*InspectionTask)
		if task.EquipmentID == equipmentID && task.PlanDate == date {
			result = task
			return false
		}
		return true
	})
	return result, result != nil
}
