import { useMemo, useState } from 'react';
import {
  Button,
  Card,
  Col,
  Empty,
  Input,
  Popconfirm,
  Row,
  Segmented,
  Select,
  Space,
  Switch,
  Table,
  Tag,
  Tooltip,
  Typography,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  ClockCircleOutlined,
  DeleteOutlined,
  DownloadOutlined,
  PauseCircleOutlined,
  PlayCircleOutlined,
  ReloadOutlined,
  SearchOutlined,
  TableOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';

const { Text } = Typography;

export interface DomainAppSummary {
  app: string;
  category: string;
  hits: number;
  blockedHits: number;
  uniqueClients: number;
  lastSeen: number;
  topDomains: string[];
}

export interface DomainHitSummary {
  domain: string;
  app: string;
  category: string;
  hits: number;
  blocked: boolean;
  clients: string[];
  lastSeen: number;
}

export interface DomainActivityEvent {
  timestamp: number;
  clientEmail: string;
  clientIp?: string;
  domain: string;
  app: string;
  category: string;
  source: string;
  node?: string;
  blocked?: boolean;
}

export interface DomainActivityNodeStatus {
  name: string;
  online: boolean;
  events: number;
  local?: boolean;
}

export interface DomainActivityResponse {
  enabled: boolean;
  hours: number;
  totalEvents: number;
  clients: string[];
  apps: DomainAppSummary[];
  domains: DomainHitSummary[];
  recent?: DomainActivityEvent[];
  nodes?: DomainActivityNodeStatus[];
}

interface SmartDnsActivityTabProps {
  running: boolean;
  isFa: boolean;
  isMobile: boolean;
  activityEnabled: boolean;
  savingToggle: boolean;
  mutatingRules: boolean;
  data?: DomainActivityResponse;
  loading: boolean;
  client: string;
  hours: number;
  paused: boolean;
  onTogglePaused: () => void;
  onRefresh: () => void;
  onClientChange: (c: string) => void;
  onHoursChange: (h: number) => void;
  onToggleEnabled: (checked: boolean) => void;
  onClearActivity: () => Promise<void>;
  onQuickBlock: (domain: string) => Promise<void>;
  onQuickUnblock: (domain: string) => Promise<void>;
  onJumpToQueryLog: (domain: string) => void;
}

const CATEGORY_ORDER = [
  'video',
  'social',
  'messaging',
  'gaming',
  'ai',
  'music',
  'web',
  'dev',
  'ads',
  'system',
  'cloud',
  'finance',
  'adult',
  'probe',
  'other',
] as const;

export default function SmartDnsActivityTab({
  running,
  isFa,
  isMobile,
  activityEnabled,
  savingToggle,
  mutatingRules,
  data,
  loading,
  client,
  hours,
  paused,
  onTogglePaused,
  onRefresh,
  onClientChange,
  onHoursChange,
  onToggleEnabled,
  onClearActivity,
  onQuickBlock,
  onQuickUnblock,
  onJumpToQueryLog,
}: SmartDnsActivityTabProps) {
  const { t } = useTranslation();
  const [viewMode, setViewMode] = useState<'domains' | 'timeline'>('domains');
  const [search, setSearch] = useState('');
  const [appFilter, setAppFilter] = useState('');
  const [categoryFilter, setCategoryFilter] = useState('all');
  const [hideProbes, setHideProbes] = useState(false);
  const [pageSize, setPageSize] = useState(20);
  const [clearing, setClearing] = useState(false);

  const formatExactTime = (unixSec?: number) => {
    if (!unixSec) return '—';
    try {
      return new Date(unixSec * 1000).toLocaleString(isFa ? 'fa-IR' : 'en-US', {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
      });
    } catch {
      return '—';
    }
  };

  const formatShortTime = (unixSec?: number) => {
    if (!unixSec) return '—';
    const diffSec = Math.max(0, Math.floor(Date.now() / 1000) - unixSec);
    if (diffSec < 60) return t('pages.smartDns.justNow');
    if (diffSec < 3600) {
      return t('pages.smartDns.minsAgo', { count: Math.floor(diffSec / 60) });
    }
    if (diffSec < 86400) {
      return t('pages.smartDns.hoursAgo', { count: Math.floor(diffSec / 3600) });
    }
    return formatExactTime(unixSec);
  };

  const formatCategory = (cat: string) => t(`pages.smartDns.actCat_${cat}`, { defaultValue: cat });

  const visibleApps = useMemo(() => {
    const apps = data?.apps ?? [];
    return apps.filter((a) => {
      if (hideProbes && a.category === 'probe') return false;
      if (categoryFilter !== 'all' && a.category !== categoryFilter) return false;
      return true;
    });
  }, [data?.apps, hideProbes, categoryFilter]);

  const filteredDomains = useMemo(() => {
    const rows = data?.domains ?? [];
    const needle = search.trim().toLowerCase();
    return rows.filter((r) => {
      if (hideProbes && r.category === 'probe') return false;
      if (categoryFilter !== 'all' && r.category !== categoryFilter) return false;
      if (appFilter && r.app !== appFilter) return false;
      if (!needle) return true;
      return (
        r.domain.toLowerCase().includes(needle) ||
        r.app.toLowerCase().includes(needle) ||
        r.clients.some((c) => c.toLowerCase().includes(needle))
      );
    });
  }, [data?.domains, hideProbes, categoryFilter, appFilter, search]);

  const filteredRecent = useMemo(() => {
    const rows = data?.recent ?? [];
    const needle = search.trim().toLowerCase();
    return rows.filter((r) => {
      if (hideProbes && r.category === 'probe') return false;
      if (categoryFilter !== 'all' && r.category !== categoryFilter) return false;
      if (appFilter && r.app !== appFilter) return false;
      if (!needle) return true;
      return (
        r.domain.toLowerCase().includes(needle) ||
        r.app.toLowerCase().includes(needle) ||
        (r.clientEmail || '').toLowerCase().includes(needle) ||
        (r.clientIp || '').toLowerCase().includes(needle) ||
        (r.node || '').toLowerCase().includes(needle)
      );
    });
  }, [data?.recent, hideProbes, categoryFilter, appFilter, search]);

  const kpiBlockedCount = useMemo(
    () => filteredDomains.reduce((acc, d) => acc + (d.blocked ? d.hits : 0), 0),
    [filteredDomains],
  );

  const handleExportCsv = () => {
    const header =
      viewMode === 'timeline'
        ? [
            'timestamp',
            'client',
            'clientIp',
            'domain',
            'app',
            'category',
            'node',
            'source',
            'blocked',
          ]
        : ['domain', 'app', 'category', 'hits', 'blocked', 'clients', 'lastSeen'];
    const lines = [header.join(',')];
    const esc = (v: unknown) => `"${String(v ?? '').replace(/"/g, '""')}"`;
    if (viewMode === 'timeline') {
      for (const r of filteredRecent) {
        lines.push(
          [
            new Date(r.timestamp * 1000).toISOString(),
            r.clientEmail || r.clientIp || '',
            r.clientIp || '',
            r.domain,
            r.app,
            r.category,
            r.node || 'Master',
            r.source,
            r.blocked ? 'true' : 'false',
          ]
            .map(esc)
            .join(','),
        );
      }
    } else {
      for (const r of filteredDomains) {
        lines.push(
          [
            r.domain,
            r.app,
            r.category,
            r.hits,
            r.blocked ? 'true' : 'false',
            r.clients.join('; '),
            new Date(r.lastSeen * 1000).toISOString(),
          ]
            .map(esc)
            .join(','),
        );
      }
    }
    const blob = new Blob([lines.join('\n')], { type: 'text/csv;charset=utf-8;' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `mikrozia-activity-${viewMode}-${hours}h.csv`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const domainCols: ColumnsType<DomainHitSummary> = [
    {
      title: t('pages.smartDns.colDomain'),
      dataIndex: 'domain',
      key: 'domain',
      sorter: (a, b) => a.domain.localeCompare(b.domain),
      render: (d: string) => (
        <Button
          type="link"
          size="small"
          style={{ padding: 0, height: 'auto' }}
          onClick={() => onJumpToQueryLog(d)}
        >
          <Text code>
            <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
              {d}
            </span>
          </Text>
        </Button>
      ),
    },
    {
      title: t('pages.smartDns.colApp'),
      dataIndex: 'app',
      key: 'app',
      render: (app: string, rec) => (
        <Space size={4} wrap>
          <Tag
            color={appFilter === app ? 'blue' : 'processing'}
            style={{ cursor: 'pointer', marginInlineEnd: 0 }}
            onClick={() => setAppFilter(appFilter === app ? '' : app)}
          >
            <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
              {app}
            </span>
          </Tag>
          {rec.category === 'ads' && (
            <Tag color="volcano" style={{ marginInlineEnd: 0 }}>
              {formatCategory(rec.category)}
            </Tag>
          )}
        </Space>
      ),
    },
    {
      title: t('pages.smartDns.colClients'),
      dataIndex: 'clients',
      key: 'clients',
      render: (clients: string[]) => (
        <Space size={4} wrap>
          {clients.slice(0, 5).map((c) => (
            <Tag
              key={c}
              color={client === c ? 'geekblue' : undefined}
              style={{ cursor: 'pointer', marginInlineEnd: 0 }}
              onClick={() => onClientChange(client === c ? 'all' : c)}
            >
              <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                {c}
              </span>
            </Tag>
          ))}
        </Space>
      ),
    },
    {
      title: t('pages.smartDns.colHits'),
      dataIndex: 'hits',
      key: 'hits',
      width: 90,
      sorter: (a, b) => a.hits - b.hits,
      render: (n: number) => (
        <span dir="ltr" style={{ unicodeBidi: 'isolate', fontWeight: 600 }}>
          {n.toLocaleString()}
        </span>
      ),
    },
    {
      title: t('pages.smartDns.colLastSeen'),
      dataIndex: 'lastSeen',
      key: 'lastSeen',
      width: 130,
      defaultSortOrder: 'descend',
      sorter: (a, b) => a.lastSeen - b.lastSeen,
      render: (ts: number) => (
        <Tooltip title={formatExactTime(ts)}>
          <Text type="secondary">{formatShortTime(ts)}</Text>
        </Tooltip>
      ),
    },
    {
      title: t('pages.smartDns.colAction'),
      key: 'action',
      width: 185,
      render: (_, rec) =>
        rec.blocked ? (
          <Space size={4}>
            <Tag color="red" style={{ marginInlineEnd: 0 }}>
              {t('pages.smartDns.blockedBadge')}
            </Tag>
            <Button
              size="small"
              disabled={!running || mutatingRules}
              onClick={() => void onQuickUnblock(rec.domain)}
            >
              {t('pages.smartDns.unblockBtn')}
            </Button>
          </Space>
        ) : (
          <Button
            size="small"
            danger
            disabled={!running || mutatingRules}
            onClick={() => void onQuickBlock(rec.domain)}
          >
            {t('pages.smartDns.blockBtn')}
          </Button>
        ),
    },
  ];

  const timelineCols: ColumnsType<DomainActivityEvent> = [
    {
      title: t('pages.smartDns.colTime'),
      dataIndex: 'timestamp',
      key: 'timestamp',
      width: 130,
      render: (ts: number) => (
        <Tooltip title={formatExactTime(ts)}>
          <Text type="secondary">{formatShortTime(ts)}</Text>
        </Tooltip>
      ),
    },
    {
      title: t('pages.smartDns.colClient'),
      key: 'client',
      width: 140,
      render: (_, rec) => (
        <Space size={4} wrap>
          <Tag
            color={client === rec.clientEmail ? 'geekblue' : 'default'}
            style={{ cursor: rec.clientEmail ? 'pointer' : undefined, marginInlineEnd: 0 }}
            onClick={() =>
              rec.clientEmail &&
              onClientChange(client === rec.clientEmail ? 'all' : rec.clientEmail)
            }
          >
            <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
              {rec.clientEmail || rec.clientIp || '—'}
            </span>
          </Tag>
          {rec.node && (
            <Tag color="purple" style={{ marginInlineEnd: 0, fontSize: 11 }}>
              <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                {rec.node}
              </span>
            </Tag>
          )}
        </Space>
      ),
    },
    {
      title: t('pages.smartDns.colDomain'),
      dataIndex: 'domain',
      key: 'domain',
      render: (d: string) => (
        <Button
          type="link"
          size="small"
          style={{ padding: 0, height: 'auto' }}
          onClick={() => onJumpToQueryLog(d)}
        >
          <Text code>
            <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
              {d}
            </span>
          </Text>
        </Button>
      ),
    },
    {
      title: t('pages.smartDns.colApp'),
      dataIndex: 'app',
      key: 'app',
      render: (app: string, rec) => (
        <Space size={4}>
          <Tag color="processing" style={{ marginInlineEnd: 0 }}>
            <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
              {app}
            </span>
          </Tag>
          {rec.blocked && (
            <Tag color="red" style={{ marginInlineEnd: 0 }}>
              {t('pages.smartDns.blockedBadge')}
            </Tag>
          )}
        </Space>
      ),
    },
    {
      title: t('pages.smartDns.colAction'),
      key: 'action',
      width: 130,
      render: (_, rec) =>
        rec.blocked ? (
          <Button
            size="small"
            disabled={!running || mutatingRules}
            onClick={() => void onQuickUnblock(rec.domain)}
          >
            {t('pages.smartDns.unblockBtn')}
          </Button>
        ) : (
          <Button
            size="small"
            danger
            disabled={!running || mutatingRules}
            onClick={() => void onQuickBlock(rec.domain)}
          >
            {t('pages.smartDns.blockBtn')}
          </Button>
        ),
    },
  ];

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      <Card size="small">
        <div
          style={{
            display: 'flex',
            flexWrap: 'wrap',
            justifyContent: 'space-between',
            alignItems: 'center',
            gap: 12,
          }}
        >
          <Space wrap>
            <Switch
              aria-label={t('pages.smartDns.activityToggleLabel')}
              checked={activityEnabled}
              loading={savingToggle}
              onChange={onToggleEnabled}
            />
            <Text strong>{t('pages.smartDns.activityToggleLabel')}</Text>
            <Tag color="cyan" style={{ marginInlineEnd: 0 }}>
              {t('pages.smartDns.ramOnlyBadge')}
            </Tag>
          </Space>

          <Space wrap size={8}>
            <Select
              style={{ minWidth: 165 }}
              aria-label={t('pages.smartDns.allClients')}
              value={client}
              onChange={onClientChange}
              options={[
                { label: t('pages.smartDns.allClients'), value: 'all' },
                ...(data?.clients ?? []).map((c) => ({ label: c, value: c })),
              ]}
            />
            <Segmented
              value={hours}
              onChange={(v) => onHoursChange(Number(v))}
              options={[
                { label: '1h', value: 1 },
                { label: '6h', value: 6 },
                { label: '24h', value: 24 },
                { label: '7d', value: 168 },
              ]}
            />
            <Button
              size="small"
              icon={
                paused ? <PlayCircleOutlined aria-hidden /> : <PauseCircleOutlined aria-hidden />
              }
              onClick={onTogglePaused}
            >
              {paused ? t('pages.smartDns.resumeLive') : t('pages.smartDns.pauseLive')}
            </Button>
            <Button
              size="small"
              icon={<ReloadOutlined aria-hidden />}
              loading={loading}
              onClick={onRefresh}
            />
            <Button
              size="small"
              icon={<DownloadOutlined aria-hidden />}
              disabled={filteredDomains.length === 0 && filteredRecent.length === 0}
              onClick={handleExportCsv}
            >
              CSV
            </Button>
            <Popconfirm
              title={t('pages.smartDns.confirmClearActivity')}
              onConfirm={async () => {
                setClearing(true);
                try {
                  await onClearActivity();
                } finally {
                  setClearing(false);
                }
              }}
            >
              <Button size="small" danger loading={clearing} icon={<DeleteOutlined aria-hidden />}>
                {t('pages.smartDns.clearActivity')}
              </Button>
            </Popconfirm>
          </Space>
        </div>

        {(data?.nodes?.length ?? 0) > 0 && (
          <div
            style={{
              display: 'flex',
              flexWrap: 'wrap',
              alignItems: 'center',
              gap: 6,
              marginTop: 10,
            }}
          >
            <Text type="secondary" style={{ fontSize: 12 }}>
              {t('pages.smartDns.activityNodesLabel')}:
            </Text>
            {data?.nodes?.map((n) => (
              <Tag
                key={n.name}
                color={!n.online ? 'red' : n.events > 0 ? 'green' : 'gold'}
                style={{ marginInlineEnd: 0 }}
              >
                <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                  {n.name}
                </span>{' '}
                ·{' '}
                {!n.online
                  ? t('pages.smartDns.nodeOfflineBadge')
                  : `${n.events.toLocaleString()} ${t('pages.smartDns.eventsUnit')}`}
              </Tag>
            ))}
          </div>
        )}

        <div style={{ fontSize: 12, opacity: 0.72, marginTop: 8 }}>
          {t('pages.smartDns.activityPrivacyHint')}
        </div>
      </Card>

      <Row gutter={[12, 12]}>
        <Col xs={12} md={6}>
          <Card size="small" style={{ height: '100%' }}>
            <div style={{ opacity: 0.65, fontSize: 12 }}>
              {t('pages.smartDns.kpiActivityEvents')}
            </div>
            <div style={{ fontSize: 22, fontWeight: 700 }}>
              <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                {(data?.totalEvents ?? 0).toLocaleString()}
              </span>
            </div>
          </Card>
        </Col>
        <Col xs={12} md={6}>
          <Card size="small" style={{ height: '100%' }}>
            <div style={{ opacity: 0.65, fontSize: 12 }}>
              {t('pages.smartDns.kpiActiveClients')}
            </div>
            <div style={{ fontSize: 22, fontWeight: 700, color: '#3b82f6' }}>
              <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                {(client !== 'all'
                  ? filteredDomains.length > 0 || filteredRecent.length > 0
                    ? 1
                    : 0
                  : (data?.clients?.length ?? 0)
                ).toLocaleString()}
              </span>
            </div>
          </Card>
        </Col>
        <Col xs={12} md={6}>
          <Card size="small" style={{ height: '100%' }}>
            <div style={{ opacity: 0.65, fontSize: 12 }}>
              {t('pages.smartDns.kpiUniqueDomains')}
            </div>
            <div style={{ fontSize: 22, fontWeight: 700, color: '#10b981' }}>
              <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                {filteredDomains.length.toLocaleString()}
              </span>
            </div>
          </Card>
        </Col>
        <Col xs={12} md={6}>
          <Card size="small" style={{ height: '100%' }}>
            <div style={{ opacity: 0.65, fontSize: 12 }}>
              {t('pages.smartDns.kpiActivityBlocked')}
            </div>
            <div style={{ fontSize: 22, fontWeight: 700, color: '#ef4444' }}>
              <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                {kpiBlockedCount.toLocaleString()}
              </span>
            </div>
          </Card>
        </Col>
      </Row>

      {visibleApps.length > 0 && (
        <Card
          size="small"
          title={
            <Space size={8}>
              <span>{t('pages.smartDns.detectedAppsTitle')}</span>
              {appFilter && (
                <Tag
                  closable
                  color="blue"
                  onClose={(e) => {
                    e.preventDefault();
                    setAppFilter('');
                  }}
                >
                  <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                    {appFilter}
                  </span>
                </Tag>
              )}
            </Space>
          }
        >
          <Space size={[8, 8]} wrap>
            {visibleApps.map((a) => {
              const selected = appFilter === a.app;
              return (
                <Tag
                  key={a.app}
                  color={selected ? 'blue' : a.blockedHits > 0 ? 'volcano' : 'processing'}
                  style={{
                    padding: '4px 10px',
                    fontSize: 13,
                    cursor: 'pointer',
                    fontWeight: selected ? 600 : undefined,
                    marginInlineEnd: 0,
                  }}
                  onClick={() => setAppFilter(selected ? '' : a.app)}
                >
                  <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                    <strong>{a.app}</strong> · {a.hits.toLocaleString()}
                  </span>{' '}
                  <span>
                    ({a.uniqueClients} {t('pages.smartDns.clientsUnit')})
                  </span>
                  {a.blockedHits > 0 && (
                    <span style={{ color: '#ef4444', marginInlineStart: 4 }}>
                      · {a.blockedHits} ⛔
                    </span>
                  )}
                </Tag>
              );
            })}
          </Space>
        </Card>
      )}

      <Card
        size="small"
        title={
          <Space wrap size={8}>
            <Segmented
              size="small"
              value={viewMode}
              onChange={(v) => setViewMode(v as 'domains' | 'timeline')}
              options={[
                {
                  label: (
                    <span>
                      <TableOutlined aria-hidden /> {t('pages.smartDns.viewSummary')}
                    </span>
                  ),
                  value: 'domains',
                },
                {
                  label: (
                    <span>
                      <ClockCircleOutlined aria-hidden /> {t('pages.smartDns.viewTimeline')}
                    </span>
                  ),
                  value: 'timeline',
                },
              ]}
            />
            <Space size={6}>
              <Switch
                size="small"
                aria-label={t('pages.smartDns.hideProbesLabel')}
                checked={hideProbes}
                onChange={setHideProbes}
              />
              <Text type="secondary" style={{ fontSize: 12 }}>
                {t('pages.smartDns.hideProbesLabel')}
              </Text>
            </Space>
          </Space>
        }
        extra={
          <Space wrap size={8}>
            <Select
              size="small"
              style={{ width: 145 }}
              aria-label={t('pages.smartDns.categoryFilterLabel')}
              value={categoryFilter}
              onChange={setCategoryFilter}
              options={[
                { label: t('pages.smartDns.allCategories'), value: 'all' },
                ...CATEGORY_ORDER.map((c) => ({ label: formatCategory(c), value: c })),
              ]}
            />
            <Input
              allowClear
              size="small"
              prefix={<SearchOutlined aria-hidden />}
              aria-label={t('pages.smartDns.activitySearchPlaceholder')}
              placeholder={t('pages.smartDns.activitySearchPlaceholder')}
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              style={{ width: isMobile ? 200 : 300 }}
            />
          </Space>
        }
      >
        {viewMode === 'domains' ? (
          <Table<DomainHitSummary>
            size="small"
            rowKey="domain"
            loading={loading}
            columns={domainCols}
            dataSource={filteredDomains}
            pagination={{
              pageSize,
              showSizeChanger: true,
              pageSizeOptions: ['20', '50', '100'],
              onShowSizeChange: (_, size) => setPageSize(size),
              showTotal: (total) => `${total.toLocaleString()} ${t('pages.smartDns.domainsUnit')}`,
            }}
            locale={{
              emptyText: (
                <Empty
                  image={Empty.PRESENTED_IMAGE_SIMPLE}
                  description={
                    activityEnabled
                      ? t('pages.smartDns.activityEmpty')
                      : t('pages.smartDns.activityDisabledHint')
                  }
                />
              ),
            }}
          />
        ) : (
          <Table<DomainActivityEvent>
            size="small"
            rowKey={(r, idx) => `${r.timestamp}-${r.clientEmail}-${r.domain}-${idx}`}
            loading={loading}
            columns={timelineCols}
            dataSource={filteredRecent}
            pagination={{
              pageSize,
              showSizeChanger: true,
              pageSizeOptions: ['20', '50', '100'],
              onShowSizeChange: (_, size) => setPageSize(size),
              showTotal: (total) => `${total.toLocaleString()} ${t('pages.smartDns.eventsUnit')}`,
            }}
            locale={{
              emptyText: (
                <Empty
                  image={Empty.PRESENTED_IMAGE_SIMPLE}
                  description={
                    activityEnabled
                      ? t('pages.smartDns.activityEmpty')
                      : t('pages.smartDns.activityDisabledHint')
                  }
                />
              ),
            }}
          />
        )}
      </Card>
    </div>
  );
}
