import { useState } from 'react';
import {
  Button,
  Card,
  Col,
  Empty,
  Input,
  Popconfirm,
  Row,
  Select,
  Space,
  Switch,
  Table,
  Tag,
  Typography,
  message,
} from 'antd';
import {
  CopyOutlined,
  DeleteOutlined,
  GlobalOutlined,
  LinkOutlined,
  PlusOutlined,
  ReloadOutlined,
} from '@ant-design/icons';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { HttpUtil } from '@/utils';

const { Text } = Typography;

const postJson = <T = unknown,>(url: string, data: unknown = {}) =>
  HttpUtil.post<T>(url, data, { headers: { 'Content-Type': 'application/json' } });

interface SmartDnsAuthToken {
  id: string;
  label: string;
  token: string;
  enabled: boolean;
  currentIp?: string;
  previousIp?: string;
  lastActivated?: number;
  expiresAt?: number;
  hitCount: number;
  createdAt: number;
}

interface SmartDnsDdnsEntry {
  id: string;
  label: string;
  hostname: string;
  enabled: boolean;
  resolvedIp?: string;
  lastResolved?: number;
  lastError?: string;
}

interface DynamicAuthState {
  tokens: SmartDnsAuthToken[];
  ddnsEntries: SmartDnsDdnsEntry[];
}

export default function SmartDnsDynamicAuthCard({ enabled }: { enabled: boolean }) {
  const { t, i18n } = useTranslation();
  const isFa = i18n.language.startsWith('fa');
  const queryClient = useQueryClient();
  const [messageApi, contextHolder] = message.useMessage();

  const [tokenLabel, setTokenLabel] = useState('');
  const [expireDays, setExpireDays] = useState<number>(0);
  const [ddnsLabel, setDdnsLabel] = useState('');
  const [ddnsHost, setDdnsHost] = useState('');

  const dynQuery = useQuery({
    queryKey: ['smart-dns-dynamic-auth'],
    enabled,
    queryFn: async () => {
      const res = await HttpUtil.get<DynamicAuthState>('/panel/api/smart-dns/dynamic-auth');
      return res.obj ?? { tokens: [], ddnsEntries: [] };
    },
  });

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['smart-dns-dynamic-auth'] });
    void queryClient.invalidateQueries({ queryKey: ['smart-dns-status'] });
  };

  const createTokenMut = useMutation({
    mutationFn: async () => {
      const res = await postJson<SmartDnsAuthToken>('/panel/api/smart-dns/dynamic-auth/tokens', {
        label: tokenLabel.trim(),
        expireDays,
      });
      if (!res.success) throw new Error(res.msg || 'Failed to create token');
      return res.obj;
    },
    onSuccess: () => {
      setTokenLabel('');
      messageApi.success(t('pages.smartDns.dynAuthTokenCreated'));
      invalidate();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const toggleTokenMut = useMutation({
    mutationFn: async ({ id, nextEnabled }: { id: string; nextEnabled: boolean }) => {
      const res = await postJson('/panel/api/smart-dns/dynamic-auth/tokens/toggle', {
        id,
        enabled: nextEnabled,
      });
      if (!res.success) throw new Error(res.msg || 'Failed to update token');
    },
    onSuccess: () => {
      messageApi.success(t('pages.smartDns.actionSuccess'));
      invalidate();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const deleteTokenMut = useMutation({
    mutationFn: async (id: string) => {
      const res = await postJson('/panel/api/smart-dns/dynamic-auth/tokens/delete', { id });
      if (!res.success) throw new Error(res.msg || 'Failed to delete token');
    },
    onSuccess: () => {
      messageApi.success(t('pages.smartDns.actionSuccess'));
      invalidate();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const addDdnsMut = useMutation({
    mutationFn: async () => {
      const res = await postJson<SmartDnsDdnsEntry>('/panel/api/smart-dns/dynamic-auth/ddns', {
        label: ddnsLabel.trim(),
        hostname: ddnsHost.trim(),
      });
      if (!res.success) throw new Error(res.msg || 'Failed to add DDNS');
      return res.obj;
    },
    onSuccess: () => {
      setDdnsLabel('');
      setDdnsHost('');
      messageApi.success(t('pages.smartDns.dynAuthDdnsAdded'));
      invalidate();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const deleteDdnsMut = useMutation({
    mutationFn: async (id: string) => {
      const res = await postJson('/panel/api/smart-dns/dynamic-auth/ddns/delete', { id });
      if (!res.success) throw new Error(res.msg || 'Failed to delete DDNS');
    },
    onSuccess: () => {
      messageApi.success(t('pages.smartDns.actionSuccess'));
      invalidate();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const refreshDdnsMut = useMutation({
    mutationFn: async () => {
      const res = await postJson<{ changed: number }>(
        '/panel/api/smart-dns/dynamic-auth/ddns/refresh',
      );
      if (!res.success) throw new Error(res.msg || 'Failed to refresh DDNS');
      return res.obj?.changed ?? 0;
    },
    onSuccess: (changed) => {
      messageApi.success(t('pages.smartDns.dynAuthDdnsRefreshed', { count: changed }));
      invalidate();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const basePath =
    typeof window !== 'undefined' ? window.location.pathname.replace(/\/panel\/.*$/, '') : '';
  const origin = typeof window !== 'undefined' ? window.location.origin : '';

  const buildMagicUrl = (token: string) => `${origin}${basePath}/dns-auth/${token}`;

  const handleCopyMagic = async (token: string) => {
    try {
      await navigator.clipboard.writeText(buildMagicUrl(token));
      messageApi.success(t('pages.smartDns.copied'));
    } catch {
      messageApi.error(t('pages.smartDns.copyFailed'));
    }
  };

  const formatTs = (unixSec?: number) => {
    if (!unixSec) return '—';
    try {
      return new Date(unixSec * 1000).toLocaleString(isFa ? 'fa-IR' : 'en-US', {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
      });
    } catch {
      return '—';
    }
  };

  const tokens = dynQuery.data?.tokens ?? [];
  const ddnsEntries = dynQuery.data?.ddnsEntries ?? [];

  return (
    <Card
      size="small"
      title={
        <Space wrap>
          <LinkOutlined aria-hidden />
          <span>{t('pages.smartDns.dynAuthTitle')}</span>
          <Tag color="blue">{tokens.length}</Tag>
        </Space>
      }
    >
      {contextHolder}
      <Space direction="vertical" style={{ width: '100%' }} size={16}>
        <Text type="secondary" style={{ fontSize: 12 }}>
          {t('pages.smartDns.dynAuthDesc')}
        </Text>

        {/* Magic Links Section */}
        <Card size="small" type="inner" title={t('pages.smartDns.dynAuthTokensTitle')}>
          <Space direction="vertical" style={{ width: '100%' }} size={12}>
            <Row gutter={[8, 8]} align="middle">
              <Col xs={24} sm={10}>
                <Input
                  aria-label={t('pages.smartDns.dynAuthLabelPlaceholder')}
                  placeholder={t('pages.smartDns.dynAuthLabelPlaceholder')}
                  value={tokenLabel}
                  onChange={(e) => setTokenLabel(e.target.value)}
                  onPressEnter={() => {
                    if (tokenLabel.trim()) createTokenMut.mutate();
                  }}
                />
              </Col>
              <Col xs={12} sm={7}>
                <Select
                  aria-label={t('pages.smartDns.dynAuthExpiryLabel')}
                  style={{ width: '100%' }}
                  value={expireDays}
                  onChange={setExpireDays}
                  options={[
                    { value: 0, label: t('pages.smartDns.dynAuthExpiryNever') },
                    { value: 7, label: t('pages.smartDns.dynAuthExpiryDays', { days: 7 }) },
                    { value: 30, label: t('pages.smartDns.dynAuthExpiryDays', { days: 30 }) },
                    { value: 90, label: t('pages.smartDns.dynAuthExpiryDays', { days: 90 }) },
                    { value: 365, label: t('pages.smartDns.dynAuthExpiryDays', { days: 365 }) },
                  ]}
                />
              </Col>
              <Col xs={12} sm={7}>
                <Button
                  type="primary"
                  icon={<PlusOutlined aria-hidden />}
                  loading={createTokenMut.isPending}
                  disabled={!tokenLabel.trim()}
                  onClick={() => createTokenMut.mutate()}
                  block
                >
                  {t('pages.smartDns.dynAuthCreateBtn')}
                </Button>
              </Col>
            </Row>

            <Table
              size="small"
              rowKey="id"
              pagination={false}
              scroll={{ x: 'max-content' }}
              locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
              dataSource={tokens}
              columns={[
                {
                  title: t('pages.smartDns.dynAuthColLabel'),
                  dataIndex: 'label',
                  render: (v: string) => <Text strong>{v}</Text>,
                },
                {
                  title: t('pages.smartDns.dynAuthColIp'),
                  dataIndex: 'currentIp',
                  render: (ip: string | undefined) =>
                    ip ? (
                      <Tag color="success" dir="ltr">
                        {ip}
                      </Tag>
                    ) : (
                      <Tag>{t('pages.smartDns.dynAuthNotActivated')}</Tag>
                    ),
                },
                {
                  title: t('pages.smartDns.dynAuthColLastSeen'),
                  dataIndex: 'lastActivated',
                  render: (ts: number | undefined, row: SmartDnsAuthToken) => (
                    <Space size={4}>
                      <Text type="secondary" style={{ fontSize: 12 }}>
                        {formatTs(ts)}
                      </Text>
                      {row.hitCount > 0 && <Tag>{row.hitCount}×</Tag>}
                    </Space>
                  ),
                },
                {
                  title: t('pages.smartDns.dynAuthColEnabled'),
                  dataIndex: 'enabled',
                  render: (val: boolean, row: SmartDnsAuthToken) => (
                    <Switch
                      size="small"
                      aria-label={row.label}
                      checked={val}
                      onChange={(checked) =>
                        toggleTokenMut.mutate({ id: row.id, nextEnabled: checked })
                      }
                    />
                  ),
                },
                {
                  title: '',
                  key: 'actions',
                  render: (_: unknown, row: SmartDnsAuthToken) => (
                    <Space size={4}>
                      <Button
                        size="small"
                        icon={<CopyOutlined aria-hidden />}
                        onClick={() => void handleCopyMagic(row.token)}
                      >
                        {t('pages.smartDns.dynAuthCopyLinkBtn')}
                      </Button>
                      <Popconfirm
                        title={t('pages.smartDns.dynAuthConfirmDelete')}
                        onConfirm={() => deleteTokenMut.mutate(row.id)}
                      >
                        <Button
                          size="small"
                          danger
                          icon={<DeleteOutlined aria-hidden />}
                          aria-label={t('pages.smartDns.dynAuthConfirmDelete')}
                        />
                      </Popconfirm>
                    </Space>
                  ),
                },
              ]}
            />
          </Space>
        </Card>

        {/* DDNS Section */}
        <Card
          size="small"
          type="inner"
          title={
            <Space>
              <GlobalOutlined aria-hidden />
              <span>{t('pages.smartDns.dynAuthDdnsTitle')}</span>
            </Space>
          }
          extra={
            <Button
              size="small"
              icon={<ReloadOutlined aria-hidden />}
              loading={refreshDdnsMut.isPending}
              disabled={ddnsEntries.length === 0}
              onClick={() => refreshDdnsMut.mutate()}
            >
              {t('pages.smartDns.dynAuthDdnsRefreshBtn')}
            </Button>
          }
        >
          <Space direction="vertical" style={{ width: '100%' }} size={12}>
            <Row gutter={[8, 8]} align="middle">
              <Col xs={24} sm={8}>
                <Input
                  aria-label={t('pages.smartDns.dynAuthDdnsLabelPlaceholder')}
                  placeholder={t('pages.smartDns.dynAuthDdnsLabelPlaceholder')}
                  value={ddnsLabel}
                  onChange={(e) => setDdnsLabel(e.target.value)}
                />
              </Col>
              <Col xs={24} sm={10}>
                <Input
                  dir="ltr"
                  aria-label={t('pages.smartDns.dynAuthDdnsHostPlaceholder')}
                  placeholder={t('pages.smartDns.dynAuthDdnsHostPlaceholder')}
                  value={ddnsHost}
                  onChange={(e) => setDdnsHost(e.target.value)}
                  onPressEnter={() => {
                    if (ddnsHost.trim()) addDdnsMut.mutate();
                  }}
                />
              </Col>
              <Col xs={24} sm={6}>
                <Button
                  type="primary"
                  icon={<PlusOutlined aria-hidden />}
                  loading={addDdnsMut.isPending}
                  disabled={!ddnsHost.trim()}
                  onClick={() => addDdnsMut.mutate()}
                  block
                >
                  {t('pages.smartDns.dynAuthDdnsAddBtn')}
                </Button>
              </Col>
            </Row>

            <Table
              size="small"
              rowKey="id"
              pagination={false}
              scroll={{ x: 'max-content' }}
              locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
              dataSource={ddnsEntries}
              columns={[
                {
                  title: t('pages.smartDns.dynAuthColLabel'),
                  dataIndex: 'label',
                  render: (v: string) => <Text strong>{v}</Text>,
                },
                {
                  title: t('pages.smartDns.dynAuthDdnsColHost'),
                  dataIndex: 'hostname',
                  render: (v: string) => (
                    <Text code dir="ltr">
                      {v}
                    </Text>
                  ),
                },
                {
                  title: t('pages.smartDns.dynAuthColIp'),
                  dataIndex: 'resolvedIp',
                  render: (ip: string | undefined, row: SmartDnsDdnsEntry) =>
                    ip ? (
                      <Tag color="success" dir="ltr">
                        {ip}
                      </Tag>
                    ) : (
                      <Tag color="error">{row.lastError || 'Unresolved'}</Tag>
                    ),
                },
                {
                  title: t('pages.smartDns.dynAuthColLastSeen'),
                  dataIndex: 'lastResolved',
                  render: (ts: number | undefined) => (
                    <Text type="secondary" style={{ fontSize: 12 }}>
                      {formatTs(ts)}
                    </Text>
                  ),
                },
                {
                  title: '',
                  key: 'actions',
                  render: (_: unknown, row: SmartDnsDdnsEntry) => (
                    <Popconfirm
                      title={t('pages.smartDns.dynAuthConfirmDelete')}
                      onConfirm={() => deleteDdnsMut.mutate(row.id)}
                    >
                      <Button
                        size="small"
                        danger
                        icon={<DeleteOutlined aria-hidden />}
                        aria-label={t('pages.smartDns.dynAuthConfirmDelete')}
                      />
                    </Popconfirm>
                  ),
                },
              ]}
            />
          </Space>
        </Card>
      </Space>
    </Card>
  );
}
