import { useState } from 'react';
import { Button, Card, Empty, Input, Select, Space, Table, Tag, Typography } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { DeleteOutlined, ReloadOutlined, SearchOutlined } from '@ant-design/icons';
import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { HttpUtil } from '@/utils';

const { Text } = Typography;

interface QueryLogAnswer {
  type?: string;
  value?: string;
  ttl?: number;
}

interface QueryLogItem {
  time: string;
  question?: {
    name?: string;
    type?: string;
  };
  answer?: QueryLogAnswer[];
  client?: string;
  reason?: string;
  cached?: boolean;
  elapsedMs?: string;
  upstream?: string;
  rule?: string;
  rules?: { text?: string }[];
}

interface QueryLogResponse {
  data?: QueryLogItem[];
}

interface SmartDnsQueryLogTabProps {
  running: boolean;
  isFa: boolean;
  isMobile: boolean;
  mutatingRules: boolean;
  search: string;
  onSearchChange: (val: string) => void;
  onQuickBlock: (domain: string) => Promise<void>;
  onQuickUnblock: (domain: string) => Promise<void>;
  onClearLog: () => Promise<void>;
}

export default function SmartDnsQueryLogTab({
  running,
  isFa,
  isMobile,
  mutatingRules,
  search,
  onSearchChange,
  onQuickBlock,
  onQuickUnblock,
  onClearLog,
}: SmartDnsQueryLogTabProps) {
  const { t } = useTranslation();
  const [statusFilter, setStatusFilter] = useState('all');
  const [limit, setLimit] = useState(100);

  const queryLogQuery = useQuery({
    queryKey: ['smart-dns-querylog', search, statusFilter, limit],
    enabled: running,
    refetchInterval: 10000,
    queryFn: async () => {
      const params = new URLSearchParams({
        limit: String(limit),
        status: statusFilter,
      });
      if (search.trim()) params.set('search', search.trim());
      const res = await HttpUtil.get<QueryLogResponse>(
        `/panel/api/smart-dns/querylog?${params.toString()}`,
      );
      return res.obj?.data ?? [];
    },
  });

  const formatTime = (iso?: string) => {
    if (!iso) return '—';
    try {
      return new Date(iso).toLocaleTimeString(isFa ? 'fa-IR' : 'en-US', {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
      });
    } catch {
      return '—';
    }
  };

  const renderStatus = (rec: QueryLogItem) => {
    const r = rec.reason ?? 'NotFilteredNotFound';
    if (r === 'FilteredSafeBrowsing') {
      return <Tag color="volcano">{t('pages.smartDns.statusSafeBrowsing')}</Tag>;
    }
    if (r === 'FilteredParental') {
      return <Tag color="magenta">{t('pages.smartDns.statusParental')}</Tag>;
    }
    if (r === 'FilteredBlockedService') {
      return <Tag color="red">{t('pages.smartDns.statusBlockedService')}</Tag>;
    }
    if (r.startsWith('Filtered')) {
      return <Tag color="red">{t('pages.smartDns.blockedBadge')}</Tag>;
    }
    if (r === 'Rewrite' || r === 'RewriteEtcHosts' || r === 'RewriteRule') {
      return <Tag color="purple">{t('pages.smartDns.statusRewritten')}</Tag>;
    }
    if (r === 'NotFilteredWhiteList') {
      return <Tag color="blue">{t('pages.smartDns.statusWhitelisted')}</Tag>;
    }
    if (rec.cached) {
      return <Tag color="cyan">{t('pages.smartDns.statusCached')}</Tag>;
    }
    return <Tag color="green">{t('pages.smartDns.statusProcessed')}</Tag>;
  };

  const columns: ColumnsType<QueryLogItem> = [
    {
      title: t('pages.smartDns.colTime'),
      dataIndex: 'time',
      width: 95,
      render: (v: string) => (
        <Text type="secondary" dir="ltr">
          {formatTime(v)}
        </Text>
      ),
    },
    {
      title: t('pages.smartDns.colDomain'),
      key: 'domain',
      render: (_, rec) => (
        <Space size={6} wrap>
          <Text code dir="ltr">
            {rec.question?.name ?? '—'}
          </Text>
          {rec.question?.type && (
            <Tag style={{ fontSize: 11, marginInlineEnd: 0 }}>{rec.question.type}</Tag>
          )}
        </Space>
      ),
    },
    {
      title: t('pages.smartDns.colStatus'),
      key: 'status',
      width: 130,
      render: (_, rec) => renderStatus(rec),
    },
    {
      title: t('pages.smartDns.colResponse'),
      key: 'response',
      render: (_, rec) => {
        const matchedRule = rec.rules?.[0]?.text || rec.rule;
        if (matchedRule) {
          return (
            <Text code dir="ltr" style={{ fontSize: 12 }}>
              {matchedRule}
            </Text>
          );
        }
        const vals = (rec.answer ?? [])
          .map((a) => a.value)
          .filter(Boolean)
          .slice(0, 2);
        return vals.length > 0 ? (
          <Text type="secondary" dir="ltr" style={{ fontSize: 12 }}>
            {vals.join(', ')}
          </Text>
        ) : (
          <Text type="secondary">—</Text>
        );
      },
    },
    {
      title: t('pages.smartDns.colClient'),
      dataIndex: 'client',
      width: 120,
      render: (v?: string) => (
        <Text dir="ltr" style={{ fontSize: 12 }}>
          {v || '—'}
        </Text>
      ),
    },
    {
      title: t('pages.smartDns.colLatency'),
      dataIndex: 'elapsedMs',
      width: 85,
      render: (v?: string) => {
        const n = Number(v ?? 0);
        return (
          <Text type="secondary" dir="ltr" style={{ fontSize: 12 }}>
            {Number.isFinite(n) ? `${n.toFixed(1)} ms` : '—'}
          </Text>
        );
      },
    },
    {
      title: t('pages.smartDns.colAction'),
      key: 'action',
      width: 120,
      render: (_, rec) => {
        const dom = rec.question?.name;
        if (!dom) return null;
        const isBlocked = (rec.reason ?? '').startsWith('Filtered');
        return isBlocked ? (
          <Button
            size="small"
            disabled={!running || mutatingRules}
            onClick={() => void onQuickUnblock(dom)}
          >
            {t('pages.smartDns.unblockBtn')}
          </Button>
        ) : (
          <Button
            size="small"
            danger
            disabled={!running || mutatingRules}
            onClick={() => void onQuickBlock(dom)}
          >
            {t('pages.smartDns.blockBtn')}
          </Button>
        );
      },
    },
  ];

  return (
    <Card
      size="small"
      title={t('pages.smartDns.tabQueryLog')}
      extra={
        <Space wrap>
          <Input
            allowClear
            size="small"
            prefix={<SearchOutlined aria-hidden />}
            aria-label={t('pages.smartDns.queryLogSearchPlaceholder')}
            placeholder={t('pages.smartDns.queryLogSearchPlaceholder')}
            value={search}
            onChange={(e) => onSearchChange(e.target.value)}
            style={{ width: isMobile ? 160 : 230 }}
          />
          <Select
            size="small"
            style={{ minWidth: 150 }}
            aria-label={t('pages.smartDns.colStatus')}
            value={statusFilter}
            onChange={setStatusFilter}
            options={[
              { label: t('pages.smartDns.filterAll'), value: 'all' },
              { label: t('pages.smartDns.filterBlocked'), value: 'blocked' },
              { label: t('pages.smartDns.filterFiltered'), value: 'filtered' },
              { label: t('pages.smartDns.filterWhitelisted'), value: 'whitelisted' },
              { label: t('pages.smartDns.filterRewritten'), value: 'rewritten' },
              { label: t('pages.smartDns.filterProcessed'), value: 'processed' },
            ]}
          />
          <Select
            size="small"
            style={{ width: 80 }}
            aria-label="Limit"
            value={limit}
            onChange={setLimit}
            options={[
              { label: '50', value: 50 },
              { label: '100', value: 100 },
              { label: '200', value: 200 },
            ]}
          />
          <Button
            size="small"
            icon={<ReloadOutlined aria-hidden />}
            loading={queryLogQuery.isFetching}
            disabled={!running}
            onClick={() => void queryLogQuery.refetch()}
          />
          <Button
            size="small"
            danger
            icon={<DeleteOutlined aria-hidden />}
            disabled={!running}
            onClick={async () => {
              await onClearLog();
              void queryLogQuery.refetch();
            }}
          >
            {t('pages.smartDns.clearActivity')}
          </Button>
        </Space>
      }
    >
      <Table<QueryLogItem>
        size="small"
        rowKey={(r, idx) => `${r.time}-${r.question?.name ?? ''}-${idx ?? 0}`}
        columns={columns}
        dataSource={queryLogQuery.data ?? []}
        loading={queryLogQuery.isLoading}
        pagination={{ pageSize: 20, hideOnSinglePage: true }}
        scroll={{ x: 760 }}
        locale={{
          emptyText: (
            <Empty
              image={Empty.PRESENTED_IMAGE_SIMPLE}
              description={
                running ? t('pages.smartDns.queryLogEmpty') : t('pages.smartDns.statusStopped')
              }
            />
          ),
        }}
      />
    </Card>
  );
}
