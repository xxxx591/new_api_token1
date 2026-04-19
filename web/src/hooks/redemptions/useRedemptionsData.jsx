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

import { useEffect, useState } from 'react';
import {
  API,
  copy,
  downloadTextAsFile,
  showError,
  showSuccess,
} from '../../helpers';
import { ITEMS_PER_PAGE } from '../../constants';
import {
  REDEMPTION_ACTIONS,
  REDEMPTION_STATUS,
} from '../../constants/redemption.constants';
import { Modal } from '@douyinfe/semi-ui';
import { useTranslation } from 'react-i18next';
import { useTableCompactMode } from '../common/useTableCompactMode';

export const useRedemptionsData = () => {
  const { t } = useTranslation();

  const [redemptions, setRedemptions] = useState([]);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);
  const [activePage, setActivePage] = useState(1);
  const [pageSize, setPageSize] = useState(ITEMS_PER_PAGE);
  const [tokenCount, setTokenCount] = useState(0);
  const [selectedKeys, setSelectedKeys] = useState([]);

  const [editingRedemption, setEditingRedemption] = useState({
    id: undefined,
  });
  const [showEdit, setShowEdit] = useState(false);

  const [formApi, setFormApi] = useState(null);
  const [compactMode, setCompactMode] = useTableCompactMode('redemptions');

  const formInitValues = {
    searchKeyword: '',
    redeemType: '',
    statusFilter: '',
  };

  const getFormValues = () => {
    const formValues = formApi ? formApi.getValues() : {};
    return {
      searchKeyword: formValues.searchKeyword || '',
      redeemType: formValues.redeemType || '',
      statusFilter: formValues.statusFilter || '',
    };
  };

  const setRedemptionFormat = (items) => {
    setRedemptions(items);
  };

  const buildListUrl = (page = 1, currentPageSize = pageSize) => {
    const { redeemType, statusFilter } = getFormValues();
    return `/api/redemption/?p=${page}&page_size=${currentPageSize}&redeem_type=${encodeURIComponent(
      redeemType,
    )}&status=${encodeURIComponent(statusFilter)}`;
  };

  const buildSearchUrl = () => {
    const { searchKeyword, redeemType, statusFilter } = getFormValues();
    return `/api/redemption/search?keyword=${encodeURIComponent(
      searchKeyword,
    )}&redeem_type=${encodeURIComponent(
      redeemType,
    )}&status=${encodeURIComponent(statusFilter)}&p=1&page_size=${pageSize}`;
  };

  const loadRedemptions = async (page = 1, currentPageSize = pageSize) => {
    setLoading(true);
    try {
      const res = await API.get(buildListUrl(page, currentPageSize));
      const { success, message, data } = res.data;
      if (success) {
        setActivePage(data.page <= 0 ? 1 : data.page);
        setTokenCount(data.total);
        setRedemptionFormat(data.items || []);
      } else {
        showError(message);
      }
    } catch (error) {
      showError(error.message);
    } finally {
      setLoading(false);
    }
  };

  const searchRedemptions = async () => {
    const { searchKeyword } = getFormValues();
    if (searchKeyword === '') {
      await loadRedemptions(1, pageSize);
      return;
    }

    setSearching(true);
    try {
      const res = await API.get(buildSearchUrl());
      const { success, message, data } = res.data;
      if (success) {
        setActivePage(data.page || 1);
        setTokenCount(data.total);
        setRedemptionFormat(data.items || []);
      } else {
        showError(message);
      }
    } catch (error) {
      showError(error.message);
    } finally {
      setSearching(false);
    }
  };

  const manageRedemption = async (id, action, record) => {
    setLoading(true);
    let data = { id };
    let res;

    try {
      switch (action) {
        case REDEMPTION_ACTIONS.DELETE:
          res = await API.delete(`/api/redemption/${id}/`);
          break;
        case REDEMPTION_ACTIONS.ENABLE:
          data.status = REDEMPTION_STATUS.UNUSED;
          res = await API.put('/api/redemption/?status_only=true', data);
          break;
        case REDEMPTION_ACTIONS.DISABLE:
          data.status = REDEMPTION_STATUS.DISABLED;
          res = await API.put('/api/redemption/?status_only=true', data);
          break;
        default:
          throw new Error('Unknown operation type');
      }

      const { success, message } = res.data;
      if (success) {
        showSuccess(t('操作成功完成！'));
        const next = [...redemptions];
        if (action !== REDEMPTION_ACTIONS.DELETE && record) {
          record.status = res.data.data?.status;
        }
        setRedemptions(next);
      } else {
        showError(message);
      }
    } catch (error) {
      showError(error.message);
    } finally {
      setLoading(false);
    }
  };

  const refresh = async (page = activePage) => {
    const { searchKeyword } = getFormValues();
    if (searchKeyword === '') {
      await loadRedemptions(page, pageSize);
    } else {
      await searchRedemptions();
    }
  };

  const handlePageChange = (page) => {
    setActivePage(page);
    const { searchKeyword } = getFormValues();
    if (searchKeyword === '') {
      loadRedemptions(page, pageSize);
    } else {
      searchRedemptions();
    }
  };

  const handlePageSizeChange = (size) => {
    setPageSize(size);
    setActivePage(1);
    const { searchKeyword } = getFormValues();
    if (searchKeyword === '') {
      loadRedemptions(1, size);
    } else {
      searchRedemptions();
    }
  };

  const rowSelection = {
    onSelect: () => {},
    onSelectAll: () => {},
    onChange: (_, selectedRows) => {
      setSelectedKeys(selectedRows);
    },
  };

  const handleRow = (record) => {
    const isExpired =
      record.status === REDEMPTION_STATUS.UNUSED &&
      record.expired_time !== 0 &&
      record.expired_time < Math.floor(Date.now() / 1000);

    if (record.status !== REDEMPTION_STATUS.UNUSED || isExpired) {
      return {
        style: {
          background: 'var(--semi-color-disabled-border)',
        },
      };
    }
    return {};
  };

  const copyText = async (text) => {
    if (await copy(text)) {
      showSuccess('已复制到剪贴板！');
    } else {
      Modal.error({
        title: '无法复制到剪贴板，请手动复制',
        content: text,
        size: 'large',
      });
    }
  };

  const buildSelectedRedemptionText = () => {
    let text = '';
    for (let i = 0; i < selectedKeys.length; i++) {
      text += `${selectedKeys[i].name}    ${selectedKeys[i].key}\n`;
    }
    return text;
  };

  const batchCopyRedemptions = async () => {
    if (selectedKeys.length === 0) {
      showError(t('请至少选择一个兑换码！'));
      return;
    }
    await copyText(buildSelectedRedemptionText());
  };

  const batchExportRedemptions = () => {
    if (selectedKeys.length === 0) {
      showError(t('请至少选择一个兑换码！'));
      return;
    }
    const timestamp = new Date()
      .toISOString()
      .replace(/[:.]/g, '-')
      .replace('T', '_')
      .slice(0, 19);
    downloadTextAsFile(
      buildSelectedRedemptionText(),
      `redemptions_${timestamp}.txt`,
    );
    showSuccess(t('导出'));
  };

  const batchDeleteRedemptions = async () => {
    Modal.confirm({
      title: t('确定清除所有失效兑换码？'),
      content: t('将删除已使用、已禁用及过期的兑换码，此操作不可撤销。'),
      onOk: async () => {
        setLoading(true);
        const res = await API.delete('/api/redemption/invalid');
        const { success, message, data } = res.data;
        if (success) {
          showSuccess(t('已删除 {{count}} 条失效兑换码', { count: data }));
          await refresh();
        } else {
          showError(message);
        }
        setLoading(false);
      },
    });
  };

  const closeEdit = () => {
    setShowEdit(false);
    setTimeout(() => {
      setEditingRedemption({
        id: undefined,
      });
    }, 500);
  };

  const removeRecord = (key) => {
    const next = [...redemptions];
    if (key != null) {
      const idx = next.findIndex((data) => data.key === key);
      if (idx > -1) {
        next.splice(idx, 1);
        setRedemptions(next);
      }
    }
  };

  useEffect(() => {
    loadRedemptions(1, pageSize).catch((reason) => {
      showError(reason);
    });
  }, [pageSize]);

  return {
    redemptions,
    loading,
    searching,
    activePage,
    pageSize,
    tokenCount,
    selectedKeys,

    editingRedemption,
    showEdit,

    formApi,
    formInitValues,

    compactMode,
    setCompactMode,

    loadRedemptions,
    searchRedemptions,
    manageRedemption,
    refresh,
    copyText,
    removeRecord,

    setActivePage,
    setPageSize,
    setSelectedKeys,
    setEditingRedemption,
    setShowEdit,
    setFormApi,
    setLoading,

    handlePageChange,
    handlePageSizeChange,
    rowSelection,
    handleRow,
    closeEdit,
    getFormValues,

    batchCopyRedemptions,
    batchExportRedemptions,
    batchDeleteRedemptions,

    t,
  };
};
