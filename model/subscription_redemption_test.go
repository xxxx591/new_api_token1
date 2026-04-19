package model

import (
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ensureSubscriptionRedemptionTables(t *testing.T) {
	t.Helper()
}

func insertUserForSubscriptionRedeemTest(t *testing.T, id int, group string, setting string) {
	t.Helper()
	user := &User{
		Id:       id,
		Username: "subscription_redeem_user",
		Status:   common.UserStatusEnabled,
		Group:    group,
		Setting:  setting,
	}
	require.NoError(t, DB.Create(user).Error)
}

func insertPlanForSubscriptionRedeemTest(t *testing.T, plan *SubscriptionPlan) {
	t.Helper()
	require.NoError(t, DB.Create(plan).Error)
}

func TestRedeemSubscriptionCode_CreatesSubscriptionAndDefaultsPreference(t *testing.T) {
	truncateTables(t)
	ensureSubscriptionRedemptionTables(t)

	insertUserForSubscriptionRedeemTest(t, 1001, "default", `{"billing_preference":"wallet_first"}`)
	insertPlanForSubscriptionRedeemTest(t, &SubscriptionPlan{
		Id:            2001,
		Title:         "Daily 100",
		PriceAmount:   9.99,
		Currency:      "USD",
		DurationUnit:  SubscriptionDurationDay,
		DurationValue: 30,
		Enabled:       true,
		TotalAmount:   100_000_000,
	})
	require.NoError(t, DB.Create(&Redemption{
		Id:                 3001,
		UserId:             1,
		Key:                "SUB-CREATE-001",
		Status:             common.RedemptionCodeStatusEnabled,
		Name:               "daily subscription",
		RedeemType:         RedemptionTypeSubscription,
		SubscriptionPlanId: 2001,
		CreatedTime:        common.GetTimestamp(),
	}).Error)

	result, err := RedeemWithResult("SUB-CREATE-001", 1001)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, RedemptionTypeSubscription, result.RedeemType)
	assert.Equal(t, SubscriptionGrantActionCreate, result.GrantAction)
	assert.Equal(t, 2001, result.PlanId)
	assert.Equal(t, "Daily 100", result.PlanTitle)
	assert.NotZero(t, result.SubscriptionId)

	var sub UserSubscription
	require.NoError(t, DB.Where("user_id = ?", 1001).First(&sub).Error)
	assert.Equal(t, 2001, sub.PlanId)
	assert.Equal(t, int64(100_000_000), sub.AmountTotal)
	assert.Equal(t, int64(0), sub.AmountUsed)
	assert.Equal(t, "active", sub.Status)

	user, err := GetUserById(1001, true)
	require.NoError(t, err)
	assert.Equal(t, "subscription_first", user.GetSetting().BillingPreference)

	var record SubscriptionGrantRecord
	require.NoError(t, DB.Where("user_id = ? AND plan_id = ?", 1001, 2001).First(&record).Error)
	assert.Equal(t, SubscriptionGrantSourceRedemption, record.Source)
}

func TestRedeemSubscriptionCode_ExtendsNonResetSubscription(t *testing.T) {
	truncateTables(t)
	ensureSubscriptionRedemptionTables(t)

	insertUserForSubscriptionRedeemTest(t, 1002, "default", `{"billing_preference":"wallet_first"}`)
	insertPlanForSubscriptionRedeemTest(t, &SubscriptionPlan{
		Id:            2002,
		Title:         "Monthly Pack",
		PriceAmount:   19.99,
		Currency:      "USD",
		DurationUnit:  SubscriptionDurationDay,
		DurationValue: 30,
		Enabled:       true,
		TotalAmount:   200_000_000,
	})
	baseEndTime := time.Now().Add(10 * 24 * time.Hour).Unix()
	require.NoError(t, DB.Create(&UserSubscription{
		Id:          4002,
		UserId:      1002,
		PlanId:      2002,
		AmountTotal: 500_000_000,
		AmountUsed:  90_000_000,
		StartTime:   time.Now().Add(-20 * 24 * time.Hour).Unix(),
		EndTime:     baseEndTime,
		Status:      "active",
		Source:      "order",
		CreatedAt:   common.GetTimestamp(),
		UpdatedAt:   common.GetTimestamp(),
	}).Error)
	require.NoError(t, DB.Create(&Redemption{
		Id:                 3002,
		UserId:             1,
		Key:                "SUB-EXTEND-001",
		Status:             common.RedemptionCodeStatusEnabled,
		Name:               "extend subscription",
		RedeemType:         RedemptionTypeSubscription,
		SubscriptionPlanId: 2002,
		CreatedTime:        common.GetTimestamp(),
	}).Error)

	result, err := RedeemWithResult("SUB-EXTEND-001", 1002)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, SubscriptionGrantActionExtend, result.GrantAction)
	assert.Equal(t, 4002, result.SubscriptionId)

	var sub UserSubscription
	require.NoError(t, DB.Where("id = ?", 4002).First(&sub).Error)
	assert.Equal(t, int64(700_000_000), sub.AmountTotal)
	assert.Equal(t, int64(90_000_000), sub.AmountUsed)
	assert.Greater(t, sub.EndTime, baseEndTime)
}

func TestRedeemSubscriptionCode_ExtendsResetSubscriptionWithoutAddingAmount(t *testing.T) {
	truncateTables(t)
	ensureSubscriptionRedemptionTables(t)

	insertUserForSubscriptionRedeemTest(t, 1003, "default", "")
	insertPlanForSubscriptionRedeemTest(t, &SubscriptionPlan{
		Id:                      2003,
		Title:                   "Daily Reset",
		PriceAmount:             29.99,
		Currency:                "USD",
		DurationUnit:            SubscriptionDurationDay,
		DurationValue:           30,
		Enabled:                 true,
		TotalAmount:             100_000_000,
		QuotaResetPeriod:        SubscriptionResetDaily,
		QuotaResetCustomSeconds: 0,
	})
	baseEndTime := time.Now().Add(5 * 24 * time.Hour).Unix()
	require.NoError(t, DB.Create(&UserSubscription{
		Id:            4003,
		UserId:        1003,
		PlanId:        2003,
		AmountTotal:   100_000_000,
		AmountUsed:    90_000_000,
		StartTime:     time.Now().Add(-2 * 24 * time.Hour).Unix(),
		EndTime:       baseEndTime,
		Status:        "active",
		Source:        "order",
		LastResetTime: time.Now().Add(-12 * time.Hour).Unix(),
		NextResetTime: time.Now().Add(12 * time.Hour).Unix(),
		CreatedAt:     common.GetTimestamp(),
		UpdatedAt:     common.GetTimestamp(),
	}).Error)
	require.NoError(t, DB.Create(&Redemption{
		Id:                 3003,
		UserId:             1,
		Key:                "SUB-RESET-EXTEND-001",
		Status:             common.RedemptionCodeStatusEnabled,
		Name:               "reset extend subscription",
		RedeemType:         RedemptionTypeSubscription,
		SubscriptionPlanId: 2003,
		CreatedTime:        common.GetTimestamp(),
	}).Error)

	result, err := RedeemWithResult("SUB-RESET-EXTEND-001", 1003)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, SubscriptionGrantActionExtend, result.GrantAction)

	var sub UserSubscription
	require.NoError(t, DB.Where("id = ?", 4003).First(&sub).Error)
	assert.Equal(t, int64(100_000_000), sub.AmountTotal)
	assert.Equal(t, int64(90_000_000), sub.AmountUsed)
	assert.Greater(t, sub.EndTime, baseEndTime)
}

func TestManualResetUserSubscription_ConsumesOneResetPeriod(t *testing.T) {
	truncateTables(t)
	ensureSubscriptionRedemptionTables(t)

	insertUserForSubscriptionRedeemTest(t, 1004, "default", "")
	insertPlanForSubscriptionRedeemTest(t, &SubscriptionPlan{
		Id:               2004,
		Title:            "Daily Reset",
		PriceAmount:      9.99,
		Currency:         "USD",
		DurationUnit:     SubscriptionDurationDay,
		DurationValue:    30,
		Enabled:          true,
		TotalAmount:      100_000_000,
		QuotaResetPeriod: SubscriptionResetDaily,
	})
	endTime := time.Now().Add(20 * 24 * time.Hour).Unix()
	require.NoError(t, DB.Create(&UserSubscription{
		Id:            4004,
		UserId:        1004,
		PlanId:        2004,
		AmountTotal:   100_000_000,
		AmountUsed:    90_000_000,
		StartTime:     time.Now().Add(-10 * 24 * time.Hour).Unix(),
		EndTime:       endTime,
		Status:        "active",
		Source:        "order",
		LastResetTime: time.Now().Add(-2 * time.Hour).Unix(),
		NextResetTime: time.Now().Add(22 * time.Hour).Unix(),
		CreatedAt:     common.GetTimestamp(),
		UpdatedAt:     common.GetTimestamp(),
	}).Error)

	resetResult, err := ManualResetUserSubscription(1004, 4004)
	require.NoError(t, err)
	require.NotNil(t, resetResult)

	var sub UserSubscription
	require.NoError(t, DB.Where("id = ?", 4004).First(&sub).Error)
	assert.Equal(t, int64(0), sub.AmountUsed)
	assert.Equal(t, endTime-86400, sub.EndTime)
	assert.Greater(t, sub.NextResetTime, common.GetTimestamp())
}

func TestManualResetUserSubscription_RejectsInsufficientRemainingDuration(t *testing.T) {
	truncateTables(t)
	ensureSubscriptionRedemptionTables(t)

	insertUserForSubscriptionRedeemTest(t, 1005, "default", "")
	insertPlanForSubscriptionRedeemTest(t, &SubscriptionPlan{
		Id:               2005,
		Title:            "Weekly Reset",
		PriceAmount:      9.99,
		Currency:         "USD",
		DurationUnit:     SubscriptionDurationDay,
		DurationValue:    7,
		Enabled:          true,
		TotalAmount:      100_000_000,
		QuotaResetPeriod: SubscriptionResetWeekly,
	})
	endTime := time.Now().Add(2 * 24 * time.Hour).Unix()
	require.NoError(t, DB.Create(&UserSubscription{
		Id:          4005,
		UserId:      1005,
		PlanId:      2005,
		AmountTotal: 100_000_000,
		AmountUsed:  50_000_000,
		StartTime:   time.Now().Add(-5 * 24 * time.Hour).Unix(),
		EndTime:     endTime,
		Status:      "active",
		Source:      "order",
		CreatedAt:   common.GetTimestamp(),
		UpdatedAt:   common.GetTimestamp(),
	}).Error)

	_, err := ManualResetUserSubscription(1005, 4005)
	require.Error(t, err)

	var sub UserSubscription
	require.NoError(t, DB.Where("id = ?", 4005).First(&sub).Error)
	assert.Equal(t, int64(50_000_000), sub.AmountUsed)
	assert.Equal(t, endTime, sub.EndTime)
}
