import { useEffect, useMemo, useState } from 'react';
import {
  Button,
  Card,
  Descriptions,
  Empty,
  Input,
  Popconfirm,
  Select,
  Space,
  Table,
  Tag,
  Tooltip,
  Typography,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  DeleteOutlined,
  PauseCircleOutlined,
  PlayCircleOutlined,
  ReloadOutlined,
  SearchOutlined,
} from '@ant-design/icons';
import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { HttpUtil } from '@/utils';

const { Text } = Typography;

interface QueryLogAnswer {
  type?: string;
  value?: string;
  ttl?: number;
}

interface QueryLogClientInfo {
  name?: string;
  whois?: Record<string, string>;
}

interface QueryLogRule {
  filter_list_id?: number;
  text?: string;
}

interface QueryLogItem {
  time: string;
  question?: {
    name?: string;
    type?: string;
    class?: string;
  };
  answer?: QueryLogAnswer[];
  original_answer?: QueryLogAnswer[];
  answer_dnssec?: boolean;
  client?: string;
  client_proto?: string;
  client_info?: QueryLogClientInfo;
  status?: string;
  reason?: string;
  cached?: boolean;
  elapsedMs?: string;
  upstream?: string;
  rule?: string;
  filterId?: number;
  rules?: QueryLogRule[];
  service_name?: string;
}

interface QueryLogResponse {
  data?: QueryLogItem[];
}

interface FilterListSummary {
  id: number;
  name: string;
}

interface FilteringSummaryResponse {
  filters?: FilterListSummary[];
  whitelist_filters?: FilterListSummary[];
}

interface SmartDnsQueryLogTabProps {
  running: boolean;
  active: boolean;
  isFa: boolean;
  isMobile: boolean;
  mutatingRules: boolean;
  search: string;
  onSearchChange: (val: string) => void;
  onQuickBlock: (domain: string) => Promise<void>;
  onQuickUnblock: (domain: string) => Promise<void>;
  onClearLog: () => Promise<void>;
}

const ltrSpanStyle: React.CSSProperties = {
  direction: 'ltr',
  unicodeBidi: 'isolate',
};

export default function SmartDnsQueryLogTab({
  running,
  active,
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
  const [paused, setPaused] = useState(false);
  const [debouncedSearch, setDebouncedSearch] = useState(search);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setDebouncedSearch(search);
    }, 350);
    return () => window.clearTimeout(timer);
  }, [search]);

  const filteringNamesQuery = useQuery({
    queryKey: ['smart-dns-filtering-names'],
    enabled: running && active,
    staleTime: 60000,
    queryFn: async () => {
      const res = await HttpUtil.get<FilteringSummaryResponse>('/panel/api/smart-dns/filtering');
      return res.obj ?? {};
    },
  });

  const filterNameById = useMemo(() => {
    const map = new Map<number, string>();
    for (const f of filteringNamesQuery.data?.filters ?? []) {
      map.set(f.id, f.name);
    }
    for (const f of filteringNamesQuery.data?.whitelist_filters ?? []) {
      map.set(f.id, f.name);
    }
    return map;
  }, [filteringNamesQuery.data]);

  const queryLogQuery = useQuery({
    queryKey: ['smart-dns-querylog', debouncedSearch, statusFilter, limit],
    enabled: running && active,
    refetchInterval: running && active && !paused ? 10000 : false,
    queryFn: async () => {
      const params = new URLSearchParams({
        limit: String(limit),
        status: statusFilter,
      });
      if (debouncedSearch.trim()) params.set('search', debouncedSearch.trim());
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
    if (r === 'FilteredSafeSearch') {
      return <Tag color="purple">{t('pages.smartDns.safeSearchLabel')}</Tag>;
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

  const resolveFilterName = (rec: QueryLogItem): string | undefined => {
    const id = rec.rules?.[0]?.filter_list_id ?? rec.filterId;
    if (typeof id !== 'number') return undefined;
    if (id === 0) return t('pages.smartDns.customRulesTitle');
    return filterNameById.get(id);
  };

  const columns: ColumnsType<QueryLogItem> = [
    {
      title: t('pages.smartDns.colTime'),
      dataIndex: 'time',
      width: 95,
      render: (v: string) => (
        <span dir="ltr" style={{ ...ltrSpanStyle, opacity: 0.72, fontSize: 12 }}>
          {formatTime(v)}
        </span>
      ),
    },
    {
      title: t('pages.smartDns.colDomain'),
      key: 'domain',
      render: (_, rec) => (
        <Space size={6} wrap>
          <Text code>
            <span dir="ltr" style={ltrSpanStyle}>
              {rec.question?.name ?? '—'}
            </span>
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
          const listName = resolveFilterName(rec);
          return (
            <Space size={4} wrap>
              <Text code style={{ fontSize: 12 }}>
                <span dir="ltr" style={ltrSpanStyle}>
                  {matchedRule}
                </span>
              </Text>
              {listName && <Tag style={{ fontSize: 11, marginInlineEnd: 0 }}>{listName}</Tag>}
            </Space>
          );
        }
        const answers = (rec.answer ?? []).filter((a) => Boolean(a.value));
        if (answers.length === 0) {
          return (
            <span dir="ltr" style={{ ...ltrSpanStyle, opacity: 0.65, fontSize: 12 }}>
              {rec.status || '—'}
            </span>
          );
        }
        // Prefer displaying resolved A/AAAA IPs first when CNAMEs precede them.
        const ipAnswers = answers.filter((a) => a.type === 'A' || a.type === 'AAAA');
        const primary = ipAnswers.length > 0 ? ipAnswers : answers;
        const shown = primary.slice(0, 2).map((a) => a.value);
        const hiddenCount = answers.length - shown.length;
        return (
          <Space size={4} wrap>
            <span dir="ltr" style={{ ...ltrSpanStyle, opacity: 0.78, fontSize: 12 }}>
              {shown.join(', ')}
            </span>
            {hiddenCount > 0 && (
              <Tag style={{ fontSize: 11, marginInlineEnd: 0 }}>
                <span dir="ltr" style={ltrSpanStyle}>
                  +{hiddenCount}
                </span>
              </Tag>
            )}
          </Space>
        );
      },
    },
    {
      title: t('pages.smartDns.colClient'),
      dataIndex: 'client',
      width: 155,
      render: (v: string | undefined, rec) => {
        const ip = v || '—';
        const isLoopback = ip === '127.0.0.1' || ip === '::1';
        const friendly = rec.client_info?.name;
        return (
          <Space size={4} wrap>
            <span dir="ltr" style={{ ...ltrSpanStyle, fontSize: 12 }}>
              {ip}
            </span>
            {isLoopback ? (
              <Tag color="geekblue" style={{ fontSize: 11, marginInlineEnd: 0 }}>
                {t('pages.smartDns.xrayShortLabel')}
              </Tag>
            ) : friendly ? (
              <Tag color="cyan" style={{ fontSize: 11, marginInlineEnd: 0 }}>
                {friendly}
              </Tag>
            ) : null}
          </Space>
        );
      },
    },
    {
      title: t('pages.smartDns.colLatency'),
      dataIndex: 'elapsedMs',
      width: 90,
      render: (v?: string) => {
        const n = Number(v ?? 0);
        return (
          <span dir="ltr" style={{ ...ltrSpanStyle, opacity: 0.78, fontSize: 12 }}>
            {Number.isFinite(n) ? `${n.toFixed(1)} ms` : '—'}
          </span>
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
            onClick={(e) => {
              e.stopPropagation();
              void onQuickUnblock(dom);
            }}
          >
            {t('pages.smartDns.unblockBtn')}
          </Button>
        ) : (
          <Button
            size="small"
            danger
            disabled={!running || mutatingRules}
            onClick={(e) => {
              e.stopPropagation();
              void onQuickBlock(dom);
            }}
          >
            {t('pages.smartDns.blockBtn')}
          </Button>
        );
      },
    },
  ];

  const renderExpandedRow = (rec: QueryLogItem) => {
    const listName = resolveFilterName(rec);
    const answers = rec.answer ?? [];
    return (
      <Descriptions size="small" column={isMobile ? 1 : 3} bordered>
        <Descriptions.Item label={t('pages.smartDns.detailUpstream')}>
          <span dir="ltr" style={ltrSpanStyle}>
            {rec.upstream || (rec.cached ? t('pages.smartDns.statusCached') : '—')}
          </span>
        </Descriptions.Item>
        <Descriptions.Item label={t('pages.smartDns.detailRcode')}>
          <Space size={4}>
            <Tag style={{ marginInlineEnd: 0 }}>{rec.status || 'NOERROR'}</Tag>
            {rec.answer_dnssec && <Tag color="green">DNSSEC</Tag>}
            {rec.cached && <Tag color="cyan">{t('pages.smartDns.statusCached')}</Tag>}
          </Space>
        </Descriptions.Item>
        <Descriptions.Item label={t('pages.smartDns.detailProto')}>
          <span dir="ltr" style={ltrSpanStyle}>
            {(rec.client_proto || 'UDP').toUpperCase()}
          </span>
        </Descriptions.Item>
        {listName && (
          <Descriptions.Item label={t('pages.smartDns.detailFilterList')} span={isMobile ? 1 : 3}>
            <Space size={6} wrap>
              <Tag color="red">{listName}</Tag>
              {(rec.rules?.[0]?.text || rec.rule) && (
                <Text code>
                  <span dir="ltr" style={ltrSpanStyle}>
                    {rec.rules?.[0]?.text || rec.rule}
                  </span>
                </Text>
              )}
            </Space>
          </Descriptions.Item>
        )}
        <Descriptions.Item label={t('pages.smartDns.detailAnswers')} span={isMobile ? 1 : 3}>
          {answers.length === 0 ? (
            <Text type="secondary">—</Text>
          ) : (
            <Space direction="vertical" size={2} style={{ width: '100%' }}>
              {answers.map((a, idx) => (
                <div key={`${a.type}-${a.value}-${idx}`} dir="ltr" style={ltrSpanStyle}>
                  <Tag style={{ fontSize: 11 }}>{a.type || 'A'}</Tag>
                  <Text code style={{ fontSize: 12 }}>
                    {a.value}
                  </Text>
                  {typeof a.ttl === 'number' && (
                    <Text type="secondary" style={{ fontSize: 11, marginInlineStart: 8 }}>
                      TTL {a.ttl}s
                    </Text>
                  )}
                </div>
              ))}
            </Space>
          )}
        </Descriptions.Item>
      </Descriptions>
    );
  };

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
            style={{ minWidth: 165 }}
            aria-label={t('pages.smartDns.colStatus')}
            value={statusFilter}
            onChange={setStatusFilter}
            options={[
              { label: t('pages.smartDns.filterAll'), value: 'all' },
              { label: t('pages.smartDns.filterBlocked'), value: 'blocked' },
              { label: t('pages.smartDns.filterFiltered'), value: 'filtered' },
              { label: t('pages.smartDns.filterSafeBrowsing'), value: 'blocked_safebrowsing' },
              { label: t('pages.smartDns.filterParental'), value: 'blocked_parental' },
              { label: t('pages.smartDns.filterBlockedServices'), value: 'blocked_services' },
              { label: t('pages.smartDns.filterSafeSearch'), value: 'safe_search' },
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
          <Tooltip
            title={paused ? t('pages.smartDns.resumeLiveLog') : t('pages.smartDns.pauseLiveLog')}
          >
            <Button
              size="small"
              type={paused ? 'primary' : 'default'}
              icon={
                paused ? <PlayCircleOutlined aria-hidden /> : <PauseCircleOutlined aria-hidden />
              }
              aria-label={
                paused ? t('pages.smartDns.resumeLiveLog') : t('pages.smartDns.pauseLiveLog')
              }
              disabled={!running}
              onClick={() => setPaused((p) => !p)}
            />
          </Tooltip>
          <Tooltip title={t('pages.smartDns.refreshLogBtn')}>
            <Button
              size="small"
              icon={<ReloadOutlined aria-hidden />}
              aria-label={t('pages.smartDns.refreshLogBtn')}
              loading={queryLogQuery.isFetching}
              disabled={!running}
              onClick={() => void queryLogQuery.refetch()}
            />
          </Tooltip>
          <Popconfirm
            title={t('pages.smartDns.confirmClearQueryLog')}
            onConfirm={async () => {
              await onClearLog();
              void queryLogQuery.refetch();
            }}
          >
            <Button size="small" danger icon={<DeleteOutlined aria-hidden />} disabled={!running}>
              {t('pages.smartDns.clearActivity')}
            </Button>
          </Popconfirm>
        </Space>
      }
    >
      <Table<QueryLogItem>
        size="small"
        rowKey={(r, idx) => `${r.time}-${r.question?.name ?? ''}-${idx ?? 0}`}
        columns={columns}
        dataSource={queryLogQuery.data ?? []}
        loading={queryLogQuery.isLoading}
        expandable={{
          expandedRowRender: renderExpandedRow,
          expandRowByClick: true,
        }}
        pagination={{ pageSize: 20, hideOnSinglePage: true }}
        scroll={{ x: 780 }}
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
