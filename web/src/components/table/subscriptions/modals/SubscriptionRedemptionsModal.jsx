/*
Copyright (C) 2025 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/

import React, { useEffect, useMemo, useState } from 'react';
import {
  Modal,
  Table,
  Button,
  Space,
  Select,
  Input,
  InputNumber,
  DatePicker,
  Tag,
  Popover,
  Typography,
} from '@douyinfe/semi-ui';
import {
  API,
  copy,
  downloadTextAsFile,
  showError,
  showSuccess,
  timestamp2string,
} from '../../../../helpers';

const { Text } = Typography;

const SubscriptionRedemptionsModal = ({
  visible,
  onCancel,
  planRecord,
  refreshPlans,
  t,
}) => {
  const plan = planRecord?.plan;
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [rows, setRows] = useState([]);
  const [statusFilter, setStatusFilter] = useState('all');
  const [name, setName] = useState('');
  const [count, setCount] = useState(1);
  const [expiredTime, setExpiredTime] = useState(null);

  const planId = plan?.id;

  const loadRows = async () => {
    if (!planId) return;
    setLoading(true);
    try {
      const res = await API.get(
        `/api/subscription/admin/plans/${planId}/redemptions`,
      );
      if (res.data?.success) {
        setRows(res.data.data || []);
      } else {
        showError(res.data?.message || t('加载失败'));
      }
    } catch (error) {
      showError(t('请求失败'));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (!visible || !planId) return;
    setName(plan?.title || '');
    setStatusFilter('all');
    setCount(1);
    setExpiredTime(null);
    loadRows();
  }, [visible, planId, plan?.title]);

  const handleCreate = async () => {
    if (!planId) return;
    setSubmitting(true);
    try {
      const res = await API.post(
        `/api/subscription/admin/plans/${planId}/redemptions`,
        {
          name,
          count,
          expired_time: expiredTime
            ? Math.floor(expiredTime.getTime() / 1000)
            : 0,
        },
      );
      if (res.data?.success) {
        const keys = res.data.data || [];
        showSuccess(t('兑换码创建成功'));
        if (keys.length > 0) {
          downloadTextAsFile(
            keys.join('\n'),
            `${name || plan?.title || 'subscription-redemptions'}.txt`,
          );
        }
        await loadRows();
        await refreshPlans?.();
      } else {
        showError(res.data?.message || t('创建失败'));
      }
    } catch (error) {
      showError(t('请求失败'));
    } finally {
      setSubmitting(false);
    }
  };

  const handleExport = () => {
    if (!rows.length) {
      showError(t('暂无可导出的兑换码'));
      return;
    }
    const text = rows.map((item) => `${item.name || ''}    ${item.key}`).join('\n');
    const timestamp = new Date()
      .toISOString()
      .replace(/[:.]/g, '-')
      .replace('T', '_')
      .slice(0, 19);
    downloadTextAsFile(
      text,
      `${plan?.title || 'subscription-redemptions'}_${timestamp}.txt`,
    );
    showSuccess(t('导出'));
  };

  const handleUpdateStatus = async (record, nextStatus) => {
    try {
      const res = await API.patch(
        `/api/subscription/admin/redemptions/${record.id}`,
        {
          name: record.name,
          status: nextStatus,
          expired_time: record.expired_time || 0,
        },
      );
      if (res.data?.success) {
        showSuccess(t('更新成功'));
        await loadRows();
      } else {
        showError(res.data?.message || t('更新失败'));
      }
    } catch (error) {
      showError(t('请求失败'));
    }
  };

  const handleDelete = async (record) => {
    Modal.confirm({
      title: t('确认删除此兑换码？'),
      content: `${record.name || plan?.title} / ${record.key}`,
      centered: true,
      onOk: async () => {
        try {
          const res = await API.delete(
            `/api/subscription/admin/redemptions/${record.id}`,
          );
          if (res.data?.success) {
            showSuccess(t('删除成功'));
            await loadRows();
          } else {
            showError(res.data?.message || t('删除失败'));
          }
        } catch (error) {
          showError(t('请求失败'));
        }
      },
    });
  };

  const columns = useMemo(
    () => [
      {
        title: 'ID',
        dataIndex: 'id',
        width: 72,
      },
      {
        title: t('名称'),
        dataIndex: 'name',
        render: (text) => text || '-',
      },
      {
        title: t('状态'),
        dataIndex: 'status',
        width: 96,
        render: (_, record) => {
          if (record.status === 0) {
            return <Tag color='grey'>{t('已禁用')}</Tag>;
          }
          if (record.used_user_id > 0) {
            return <Tag color='green'>{t('已使用')}</Tag>;
          }
          if (
            record.expired_time &&
            record.expired_time < Math.floor(Date.now() / 1000)
          ) {
            return <Tag color='orange'>{t('已过期')}</Tag>;
          }
          return <Tag color='blue'>{t('可用')}</Tag>;
        },
      },
      {
        title: t('兑换码'),
        dataIndex: 'key',
        render: (text) => (
          <Popover content={text} position='top'>
            <Button
              theme='borderless'
              size='small'
              onClick={async () => {
                const ok = await copy(text);
                if (ok) {
                  showSuccess(t('已复制到剪贴板'));
                }
              }}
            >
              {text?.slice(0, 8)}...
            </Button>
          </Popover>
        ),
      },
      {
        title: t('兑换用户ID'),
        dataIndex: 'used_user_id',
        width: 110,
        render: (text) => text || '-',
      },
      {
        title: t('过期时间'),
        dataIndex: 'expired_time',
        width: 168,
        render: (text) => (text ? timestamp2string(text) : t('永不过期')),
      },
      {
        title: t('兑换时间'),
        dataIndex: 'redeemed_time',
        width: 168,
        render: (text) => (text ? timestamp2string(text) : '-'),
      },
      {
        title: t('操作'),
        dataIndex: 'operate',
        width: 190,
        render: (_, record) => {
          const isUsed = record.used_user_id > 0;
          const isEnabled = record.status === 1;
          return (
            <Space>
              <Button
                size='small'
                theme='light'
                disabled={isUsed}
                onClick={() => handleUpdateStatus(record, isEnabled ? 0 : 1)}
              >
                {isEnabled ? t('禁用') : t('启用')}
              </Button>
              <Button
                size='small'
                type='danger'
                theme='light'
                onClick={() => handleDelete(record)}
              >
                {t('删除')}
              </Button>
            </Space>
          );
        },
      },
    ],
    [t],
  );

  const filteredRows = useMemo(() => {
    const now = Math.floor(Date.now() / 1000);
    return rows.filter((record) => {
      switch (statusFilter) {
        case 'available':
          return (
            record.status === 1 &&
            record.used_user_id <= 0 &&
            (!record.expired_time || record.expired_time >= now)
          );
        case 'used':
          return record.used_user_id > 0;
        case 'disabled':
          return record.status === 0;
        case 'expired':
          return (
            record.status === 1 &&
            record.used_user_id <= 0 &&
            !!record.expired_time &&
            record.expired_time < now
          );
        default:
          return true;
      }
    });
  }, [rows, statusFilter]);

  return (
    <Modal
      title={t('套餐兑换码管理')}
      visible={visible}
      onCancel={onCancel}
      footer={null}
      width={960}
      centered
    >
      <Space vertical style={{ width: '100%' }} spacing='medium'>
        <div className='rounded-xl border border-[var(--semi-color-border)] p-4'>
          <Space vertical style={{ width: '100%' }} spacing='medium'>
            <div>
              <Text strong>{plan?.title || '-'}</Text>
              <div className='text-xs text-[var(--semi-color-text-2)] mt-1'>
                {t(
                  '批量生成唯一且单次可用的套餐兑换码，用户兑换后将自动开通或续期该套餐。',
                )}
              </div>
            </div>
            <div className='grid grid-cols-1 md:grid-cols-3 gap-3'>
              <Input
                value={name}
                onChange={setName}
                placeholder={t('兑换码名称')}
                showClear
              />
              <InputNumber
                value={count}
                min={1}
                max={100}
                precision={0}
                onChange={(value) => setCount(Number(value || 1))}
                style={{ width: '100%' }}
              />
              <DatePicker
                type='dateTime'
                value={expiredTime}
                onChange={setExpiredTime}
                placeholder={t('过期时间（可选）')}
                style={{ width: '100%' }}
              />
            </div>
            <div className='flex justify-between items-center gap-2'>
              <div className='w-full md:w-52'>
                <Select
                  value={statusFilter}
                  onChange={setStatusFilter}
                  style={{ width: '100%' }}
                >
                  <Select.Option value='all'>{t('全部状态')}</Select.Option>
                  <Select.Option value='available'>{t('可用')}</Select.Option>
                  <Select.Option value='used'>{t('已使用')}</Select.Option>
                  <Select.Option value='disabled'>{t('已禁用')}</Select.Option>
                  <Select.Option value='expired'>{t('已过期')}</Select.Option>
                </Select>
              </div>
              <div className='text-xs text-[var(--semi-color-text-2)]'>
                {t('状态')}: {filteredRows.length} / {rows.length}
              </div>
            </div>
            <div className='flex justify-end gap-2'>
              <Button theme='light' onClick={handleExport}>
                {t('导出')}
              </Button>
              <Button type='primary' loading={submitting} onClick={handleCreate}>
                {t('生成兑换码')}
              </Button>
            </div>
          </Space>
        </div>

        <Table
          columns={columns}
          dataSource={filteredRows}
          loading={loading}
          pagination={false}
          rowKey='id'
          scroll={{ x: 'max-content', y: 420 }}
        />
      </Space>
    </Modal>
  );
};

export default SubscriptionRedemptionsModal;
