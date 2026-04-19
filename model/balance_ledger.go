package model

import (
	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

const (
	BalanceLedgerEventTopUp       = "topup"
	BalanceLedgerEventManualTopUp = "manual_topup"

	BalanceLedgerSourceTopUp = "topup"
)

type BalanceLedger struct {
	Id           int    `json:"id"`
	UserId       int    `json:"user_id" gorm:"index:idx_balance_ledgers_user_id_created_at,priority:1"`
	EventType    string `json:"event_type" gorm:"type:varchar(64);index"`
	SourceType   string `json:"source_type" gorm:"type:varchar(64);index"`
	SourceId     string `json:"source_id" gorm:"type:varchar(255);index"`
	DeltaQuota   int    `json:"delta_quota"`
	BalanceAfter int    `json:"balance_after"`
	Description  string `json:"description" gorm:"type:text"`
	Metadata     string `json:"metadata" gorm:"type:text"`
	CreatedAt    int64  `json:"created_at" gorm:"bigint;index:idx_balance_ledgers_user_id_created_at,priority:2"`
}

func RecordBalanceLedger(entry BalanceLedger) error {
	if entry.CreatedAt == 0 {
		entry.CreatedAt = common.GetTimestamp()
	}
	return DB.Create(&entry).Error
}

func recordBalanceLedgerTx(tx *gorm.DB, entry BalanceLedger) error {
	if entry.CreatedAt == 0 {
		entry.CreatedAt = common.GetTimestamp()
	}
	return tx.Create(&entry).Error
}

func GetUserBalanceLedgers(userId int, pageInfo *common.PageInfo) (items []*BalanceLedger, total int64, err error) {
	tx := DB.Model(&BalanceLedger{}).Where("user_id = ?", userId)
	if err = tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err = tx.Order("id desc").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).Find(&items).Error
	return items, total, err
}

func GetAllBalanceLedgers(pageInfo *common.PageInfo, userId int) (items []*BalanceLedger, total int64, err error) {
	tx := DB.Model(&BalanceLedger{})
	if userId > 0 {
		tx = tx.Where("user_id = ?", userId)
	}
	if err = tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err = tx.Order("id desc").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).Find(&items).Error
	return items, total, err
}
