package model

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"gorm.io/gorm"
)

const (
	RedemptionTypeWallet       = "wallet"
	RedemptionTypeSubscription = "subscription"
)

type Redemption struct {
	Id                 int            `json:"id"`
	UserId             int            `json:"user_id"`
	Key                string         `json:"key" gorm:"type:char(32);uniqueIndex"`
	Status             int            `json:"status" gorm:"default:1"`
	Name               string         `json:"name" gorm:"index"`
	Quota              int            `json:"quota" gorm:"default:100"`
	RedeemType         string         `json:"redeem_type" gorm:"type:varchar(32);not null;default:'wallet';index"`
	SubscriptionPlanId int            `json:"subscription_plan_id" gorm:"default:0;index"`
	GrantAction        string         `json:"grant_action" gorm:"type:varchar(32);default:''"`
	CreatedTime        int64          `json:"created_time" gorm:"bigint"`
	RedeemedTime       int64          `json:"redeemed_time" gorm:"bigint"`
	Count              int            `json:"count" gorm:"-:all"`
	UsedUserId         int            `json:"used_user_id"`
	DeletedAt          gorm.DeletedAt `gorm:"index"`
	ExpiredTime        int64          `json:"expired_time" gorm:"bigint"`
}

type RedemptionResult struct {
	RedeemType      string `json:"redeem_type"`
	Quota           int    `json:"quota,omitempty"`
	GrantAction     string `json:"grant_action,omitempty"`
	PlanId          int    `json:"plan_id,omitempty"`
	PlanTitle       string `json:"plan_title,omitempty"`
	SubscriptionId  int    `json:"subscription_id,omitempty"`
	SubscriptionEnd int64  `json:"end_time,omitempty"`
}

func GetAllRedemptions(startIdx int, num int, redeemType string, status string) (redemptions []*Redemption, total int64, err error) {
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	query := tx.Model(&Redemption{})
	redeemType = normalizeRedemptionListType(redeemType)
	if redeemType != "" {
		query = query.Where("redeem_type = ?", redeemType)
	}
	query = applyRedemptionStatusFilter(query, status)

	err = query.Count(&total).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	err = query.Order("id desc").Limit(num).Offset(startIdx).Find(&redemptions).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}
	return redemptions, total, nil
}

func SearchRedemptions(keyword string, startIdx int, num int, redeemType string, status string) (redemptions []*Redemption, total int64, err error) {
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	query := tx.Model(&Redemption{})
	redeemType = normalizeRedemptionListType(redeemType)
	if redeemType != "" {
		query = query.Where("redeem_type = ?", redeemType)
	}
	query = applyRedemptionStatusFilter(query, status)
	if id, convErr := strconv.Atoi(keyword); convErr == nil {
		query = query.Where("id = ? OR name LIKE ?", id, keyword+"%")
	} else {
		query = query.Where("name LIKE ?", keyword+"%")
	}

	err = query.Count(&total).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	err = query.Order("id desc").Limit(num).Offset(startIdx).Find(&redemptions).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}
	return redemptions, total, nil
}

func GetRedemptionById(id int) (*Redemption, error) {
	if id == 0 {
		return nil, errors.New("id is empty")
	}
	redemption := Redemption{Id: id}
	if err := DB.First(&redemption, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &redemption, nil
}

func Redeem(key string, userId int) (quota int, err error) {
	result, err := RedeemWithResult(key, userId)
	if err != nil {
		return 0, err
	}
	if result == nil {
		return 0, nil
	}
	return result.Quota, nil
}

func RedeemWithResult(key string, userId int) (result *RedemptionResult, err error) {
	if key == "" {
		return nil, errors.New("未提供兑换码")
	}
	if userId == 0 {
		return nil, errors.New("无效的 user id")
	}

	redemption := &Redemption{}
	result = &RedemptionResult{}

	keyCol := "`key`"
	if common.UsingPostgreSQL {
		keyCol = `"key"`
	}

	common.RandomSleep()
	err = DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Set("gorm:query_option", "FOR UPDATE").Where(keyCol+" = ?", key).First(redemption).Error; err != nil {
			return errors.New("无效的兑换码")
		}
		if redemption.Status != common.RedemptionCodeStatusEnabled {
			return errors.New("该兑换码已被使用")
		}
		if redemption.ExpiredTime != 0 && redemption.ExpiredTime < common.GetTimestamp() {
			return errors.New("该兑换码已过期")
		}

		switch normalizeRedemptionType(redemption.RedeemType) {
		case RedemptionTypeSubscription:
			plan, err := getSubscriptionPlanByIdTx(tx, redemption.SubscriptionPlanId)
			if err != nil {
				return err
			}
			if !plan.Enabled {
				return errors.New("套餐未启用")
			}
			sub, grantAction, err := GrantSubscriptionFromRedemptionTx(tx, userId, plan)
			if err != nil {
				return err
			}
			result.RedeemType = RedemptionTypeSubscription
			result.GrantAction = grantAction
			result.PlanId = plan.Id
			result.PlanTitle = plan.Title
			result.SubscriptionId = sub.Id
			result.SubscriptionEnd = sub.EndTime
			redemption.GrantAction = grantAction
		default:
			if err := tx.Model(&User{}).Where("id = ?", userId).Update("quota", gorm.Expr("quota + ?", redemption.Quota)).Error; err != nil {
				return err
			}
			result.RedeemType = RedemptionTypeWallet
			result.Quota = redemption.Quota
		}

		redemption.RedeemedTime = common.GetTimestamp()
		redemption.Status = common.RedemptionCodeStatusUsed
		redemption.UsedUserId = userId
		return tx.Save(redemption).Error
	})
	if err != nil {
		common.SysError("redemption failed: " + err.Error())
		return nil, ErrRedeemFailed
	}
	_ = InvalidateUserCache(userId)

	if result.RedeemType == RedemptionTypeSubscription {
		RecordLog(userId, LogTypeTopup, fmt.Sprintf("通过套餐兑换码开通/续期套餐 %s，兑换码ID %d", result.PlanTitle, redemption.Id))
		return result, nil
	}

	RecordLog(userId, LogTypeTopup, fmt.Sprintf("通过兑换码充值 %s，兑换码ID %d", logger.LogQuota(redemption.Quota), redemption.Id))
	return result, nil
}

func normalizeRedemptionType(redeemType string) string {
	switch redeemType {
	case RedemptionTypeSubscription:
		return RedemptionTypeSubscription
	default:
		return RedemptionTypeWallet
	}
}

func normalizeRedemptionListType(redeemType string) string {
	switch redeemType {
	case RedemptionTypeWallet:
		return RedemptionTypeWallet
	case RedemptionTypeSubscription:
		return RedemptionTypeSubscription
	default:
		return ""
	}
}

func applyRedemptionStatusFilter(query *gorm.DB, status string) *gorm.DB {
	now := common.GetTimestamp()
	switch status {
	case "unused", "available":
		return query.Where(
			"status = ? AND (expired_time = 0 OR expired_time >= ?)",
			common.RedemptionCodeStatusEnabled,
			now,
		)
	case "used":
		return query.Where("status = ?", common.RedemptionCodeStatusUsed)
	case "disabled":
		return query.Where("status = ?", common.RedemptionCodeStatusDisabled)
	case "expired":
		return query.Where(
			"status = ? AND expired_time != 0 AND expired_time < ?",
			common.RedemptionCodeStatusEnabled,
			now,
		)
	default:
		return query
	}
}

func (redemption *Redemption) Insert() error {
	if redemption.RedeemType == "" {
		redemption.RedeemType = RedemptionTypeWallet
	}
	return DB.Create(redemption).Error
}

func (redemption *Redemption) SelectUpdate() error {
	return DB.Model(redemption).Select("redeemed_time", "status", "grant_action").Updates(redemption).Error
}

func (redemption *Redemption) Update() error {
	return DB.Model(redemption).Select(
		"name",
		"status",
		"quota",
		"redeem_type",
		"subscription_plan_id",
		"grant_action",
		"redeemed_time",
		"expired_time",
	).Updates(redemption).Error
}

func (redemption *Redemption) Delete() error {
	return DB.Delete(redemption).Error
}

func DeleteRedemptionById(id int) error {
	if id == 0 {
		return errors.New("id is empty")
	}
	redemption := Redemption{Id: id}
	if err := DB.Where(redemption).First(&redemption).Error; err != nil {
		return err
	}
	return redemption.Delete()
}

func DeleteInvalidRedemptions() (int64, error) {
	now := common.GetTimestamp()
	result := DB.Where(
		"status IN ? OR (status = ? AND expired_time != 0 AND expired_time < ?)",
		[]int{common.RedemptionCodeStatusUsed, common.RedemptionCodeStatusDisabled},
		common.RedemptionCodeStatusEnabled,
		now,
	).Delete(&Redemption{})
	return result.RowsAffected, result.Error
}
