package service

import (
	"net/http"
	"strconv"

	"go-admin/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetLogList(c *gin.Context) {
	in := &GetLogListRequest{QueryRequest: NewQueryRequest()}
	if err := c.ShouldBindQuery(in); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "参数异常"})
		return
	}

	var (
		cnt  int64
		list = make([]GetLogListReply, 0)
	)

	tx := models.GetLogList(in.Keyword)
	if in.Status > 0 {
		tx = tx.Where("status = ?", in.Status)
	}
	if in.Action != "" {
		tx = tx.Where("action = ?", in.Action)
	}
	if in.StartTime != "" {
		tx = tx.Where("visited_at >= ?", in.StartTime)
	}
	if in.EndTime != "" {
		tx = tx.Where("visited_at <= ?", in.EndTime+" 23:59:59")
	}
	err := tx.Count(&cnt).Offset((in.Page - 1) * in.PageSize).Limit(in.PageSize).Find(&list).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "系统异常, 查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "查询成功",
		"result": gin.H{
			"list":  list,
			"count": cnt,
		},
	})
}

func GetLogDetail(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if id <= 0 {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "ID格式错误"})
		return
	}
	log, err := models.GetLogByID(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "查询成功", "result": log})
}

func DeleteLog(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if id <= 0 {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "ID格式错误"})
		return
	}
	if err := models.DB.Delete(&models.SysLog{}, id).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "删除成功"})
}

func ClearLog(c *gin.Context) {
	if err := models.DB.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&models.SysLog{}).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "清空失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "清空成功"})
}
