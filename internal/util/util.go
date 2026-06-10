package util

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GenerateID() string {
	return uuid.New().String()
}

func GetPageParams(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	return page, pageSize
}

func Paginate(list []interface{}, page, pageSize int) ([]interface{}, int) {
	total := len(list)
	start := (page - 1) * pageSize
	end := start + pageSize

	if start >= total {
		return []interface{}{}, total
	}
	if end > total {
		end = total
	}

	return list[start:end], total
}
