package model

import (
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecordBalanceLedger_CreatesEntryAndQueriesByUser(t *testing.T) {
	truncateTables(t)

	user := &User{
		Id:       501,
		Username: "ledger_user",
		Status:   common.UserStatusEnabled,
		Quota:    1200,
	}
	require.NoError(t, DB.Create(user).Error)

	entry := BalanceLedger{
		UserId:       user.Id,
		EventType:    BalanceLedgerEventTopUp,
		SourceType:   BalanceLedgerSourceTopUp,
		SourceId:     "topup-test-1",
		DeltaQuota:   300,
		BalanceAfter: 1500,
		Description:  "topup success",
		Metadata:     common.MapToJsonStr(map[string]interface{}{"payment_method": "stripe"}),
	}
	require.NoError(t, RecordBalanceLedger(entry))

	pageInfo := &common.PageInfo{Page: 1, PageSize: 20}
	items, total, err := GetUserBalanceLedgers(user.Id, pageInfo)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Len(t, items, 1)

	assert.Equal(t, user.Id, items[0].UserId)
	assert.Equal(t, BalanceLedgerEventTopUp, items[0].EventType)
	assert.Equal(t, BalanceLedgerSourceTopUp, items[0].SourceType)
	assert.Equal(t, "topup-test-1", items[0].SourceId)
	assert.Equal(t, 300, items[0].DeltaQuota)
	assert.Equal(t, 1500, items[0].BalanceAfter)
	assert.Equal(t, "topup success", items[0].Description)
	assert.Contains(t, items[0].Metadata, "stripe")
}

func TestManualCompleteTopUp_RecordsLedgerAndAdminAudit(t *testing.T) {
	truncateTables(t)

	user := &User{
		Id:       601,
		Username: "manual_topup_user",
		Status:   common.UserStatusEnabled,
		Quota:    0,
	}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:        user.Id,
		Amount:        2,
		Money:         19.9,
		TradeNo:       "manual-topup-audit-1",
		PaymentMethod: PaymentMethodWaffo,
		Status:        common.TopUpStatusPending,
		CreateTime:    time.Now().Unix(),
	}
	require.NoError(t, topUp.Insert())

	require.NoError(t, ManualCompleteTopUp(topUp.TradeNo, 9001, "root", "127.0.0.1"))

	var reloadedTopUp TopUp
	require.NoError(t, DB.Where("trade_no = ?", topUp.TradeNo).First(&reloadedTopUp).Error)
	assert.Equal(t, common.TopUpStatusSuccess, reloadedTopUp.Status)

	var reloadedUser User
	require.NoError(t, DB.Where("id = ?", user.Id).First(&reloadedUser).Error)
	assert.Equal(t, int(2*common.QuotaPerUnit), reloadedUser.Quota)

	ledgerPage := &common.PageInfo{Page: 1, PageSize: 20}
	ledgers, total, err := GetUserBalanceLedgers(user.Id, ledgerPage)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Len(t, ledgers, 1)
	assert.Equal(t, BalanceLedgerEventManualTopUp, ledgers[0].EventType)
	assert.Equal(t, BalanceLedgerSourceTopUp, ledgers[0].SourceType)
	assert.Equal(t, topUp.TradeNo, ledgers[0].SourceId)
	assert.Equal(t, reloadedUser.Quota, ledgers[0].BalanceAfter)

	logPage := &common.PageInfo{Page: 1, PageSize: 20}
	auditLogs, auditTotal, err := GetAdminActionLogs(0, logPage)
	require.NoError(t, err)
	require.EqualValues(t, 1, auditTotal)
	require.Len(t, auditLogs, 1)
	assert.Equal(t, 9001, auditLogs[0].AdminUserId)
	assert.Equal(t, "root", auditLogs[0].AdminUsername)
	assert.Equal(t, user.Id, auditLogs[0].TargetUserId)
	assert.Equal(t, AdminActionManualCompleteTopUp, auditLogs[0].Action)
	assert.Equal(t, AdminActionResourceTopUp, auditLogs[0].ResourceType)
	assert.Equal(t, topUp.TradeNo, auditLogs[0].ResourceId)
	assert.Equal(t, "127.0.0.1", auditLogs[0].Ip)
}
