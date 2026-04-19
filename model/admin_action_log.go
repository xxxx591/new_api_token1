package model

import "github.com/QuantumNous/new-api/common"

const (
	AdminActionManualCompleteTopUp = "manual_complete_topup"

	AdminActionResourceTopUp = "topup"
)

type AdminActionLog struct {
	Id            int    `json:"id"`
	AdminUserId   int    `json:"admin_user_id" gorm:"index"`
	AdminUsername string `json:"admin_username" gorm:"type:varchar(64);index"`
	TargetUserId  int    `json:"target_user_id" gorm:"index"`
	Action        string `json:"action" gorm:"type:varchar(64);index"`
	ResourceType  string `json:"resource_type" gorm:"type:varchar(64);index"`
	ResourceId    string `json:"resource_id" gorm:"type:varchar(255);index"`
	Ip            string `json:"ip" gorm:"type:varchar(64);default:''"`
	Detail        string `json:"detail" gorm:"type:text"`
	Metadata      string `json:"metadata" gorm:"type:text"`
	CreatedAt     int64  `json:"created_at" gorm:"bigint;index"`
}

func RecordAdminActionLog(logEntry AdminActionLog) error {
	if logEntry.CreatedAt == 0 {
		logEntry.CreatedAt = common.GetTimestamp()
	}
	return DB.Create(&logEntry).Error
}

func GetAdminActionLogs(targetUserId int, pageInfo *common.PageInfo) (items []*AdminActionLog, total int64, err error) {
	tx := DB.Model(&AdminActionLog{})
	if targetUserId > 0 {
		tx = tx.Where("target_user_id = ?", targetUserId)
	}
	if err = tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err = tx.Order("id desc").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).Find(&items).Error
	return items, total, err
}
