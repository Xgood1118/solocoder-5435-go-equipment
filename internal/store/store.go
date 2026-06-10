package store

import (
	"sync"
)

var (
	Equipments           *sync.Map
	Repairs              *sync.Map
	Spares               *sync.Map
	StockOutRecords      *sync.Map
	StockInRecords       *sync.Map
	PurchaseRequests     *sync.Map
	InspectionPlans      *sync.Map
	InspectionTasks      *sync.Map
	DowntimeRecords      *sync.Map
	StatusApprovals      *sync.Map
	InspectionExceptions *sync.Map
)

func Init() {
	Equipments = &sync.Map{}
	Repairs = &sync.Map{}
	Spares = &sync.Map{}
	StockOutRecords = &sync.Map{}
	StockInRecords = &sync.Map{}
	PurchaseRequests = &sync.Map{}
	InspectionPlans = &sync.Map{}
	InspectionTasks = &sync.Map{}
	DowntimeRecords = &sync.Map{}
	StatusApprovals = &sync.Map{}
	InspectionExceptions = &sync.Map{}
}

func LoadAll(m *sync.Map) []interface{} {
	var result []interface{}
	m.Range(func(key, value interface{}) bool {
		result = append(result, value)
		return true
	})
	return result
}

func LoadAllByFilter(m *sync.Map, filter func(interface{}) bool) []interface{} {
	var result []interface{}
	m.Range(func(key, value interface{}) bool {
		if filter(value) {
			result = append(result, value)
		}
		return true
	})
	return result
}

func CountAll(m *sync.Map) int {
	count := 0
	m.Range(func(key, value interface{}) bool {
		count++
		return true
	})
	return count
}
