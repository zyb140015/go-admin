package models

import "gorm.io/gorm"

type SysLog struct {
	gorm.Model
	IP        string `gorm:"column:ip;type:varchar(100)" json:"ip"`
	Status    int    `gorm:"column:status;type:int" json:"status"`
	Action    string `gorm:"column:action;type:varchar(20)" json:"action"`
	Method    string `gorm:"column:method;type:varchar(255)" json:"method"`
	Cost      int64  `gorm:"column:cost;type:bigint" json:"cost"`
	Browser   string `gorm:"column:browser;type:varchar(100)" json:"browser"`
	VisitedAt string `gorm:"column:visited_at;type:varchar(30)" json:"visited_at"`
	Detail    string `gorm:"column:detail;type:text" json:"detail"`
}

func (SysLog) TableName() string {
	return "sys_log"
}

func GetLogList(keyword string) *gorm.DB {
	tx := DB.Model(new(SysLog)).Select("id,ip,status,action,method,cost,browser,visited_at,detail,created_at,updated_at")
	if keyword != "" {
		tx = tx.Where("ip LIKE ? OR action LIKE ? OR method LIKE ? OR browser LIKE ? OR visited_at LIKE ?", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	return tx.Order("id desc")
}

func GetLogByID(id int) (*SysLog, error) {
	data := new(SysLog)
	err := DB.Where("id = ?", id).First(data).Error
	return data, err
}
