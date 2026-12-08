import { useEffect, useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import {
  Alert,
  Button,
  ConfigProvider,
  Empty,
  Layout,
  Popconfirm,
  Segmented,
  Space,
  Spin,
  Switch,
  Tabs,
  Tag,
  Tooltip,
  message,
} from 'antd';
import {
  AlertOutlined,
  BellOutlined,
  BulbOutlined,
  CheckCircleOutlined,
  ClusterOutlined,
  CopyOutlined,
  DeleteOutlined,
  EyeOutlined,
  RadarChartOutlined,
  ReloadOutlined,
  SafetyOutlined,
  StopOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';

import { useMediaQuery } from '@/hooks/useMediaQuery';
import { useTheme } from '@/hooks/useTheme';
import AppSidebar from '@/layouts/AppSidebar';
import { HttpUtil } from '@/utils';
import { setMessageInstance } from '@/utils/messageBus';
import IspAlertsTab from './IspAlertsTab';
import IspBlueprintsTab from './IspBlueprintsTab';
import IspCellDetailModal from './IspCellDetailModal';
import IspSubPreviewModal from './IspSubPreviewModal';
import './IspHealthPage.css';

export interface IspHealthColumn {
  key: string;
  nodeId: number;
  nodeName: string;
  inboundId: number;
  tag: string;
  remark: string;
  protocol: string;
  transport: string;
  security: string;
  port: number;
  sni: string;
  netProto: string;
}

export interface IspHealthCell {
  score: number;
  confidence: number;
  status: 'healthy' | 'degraded' | 'blocked' | 'insufficient';
  passRate: number;
  unrepliedRate: number;
  earlyDropRate: number;
  samples: number;
  healthySamples: number;
  unrepliedSamples: number;
  earlyDropSamples: number;
  switchAwayCount: number;
  uniqueUsers: number;
  bytesTotal: number;
  avgRttMs: number;
  sourceMask: number;
}

export interface IspHealthRow {
  key: string;
  asn: number;
  ispName: string;
  ispLabelFa: string;
  country: string;
  lineType: string;
  totalSamples: number;
  bestColumnKey: string;
  bestScore: number;
  cells: Record<string, IspHealthCell>;
}

export interface IspHealthMatrixResponse {
  summary: {
    hours: number;
    totalIsps: number;
    totalPaths: number;
    healthyPaths: number;
    degradedPaths: number;
    blockedPaths: number;
    insufficientPaths: number;
    xrayActive: boolean;
    conntrackActive: boolean;
    multiNodeActive: boolean;
    privateIpOnlyCount?: number;
    lastCollectedAt: number;
  };
  columns: IspHealthColumn[];
  rows: IspHealthRow[];
}

interface CollectResult {
  xraySamples: number;
  conntrackSamples: number;
  switchAways: number;
  nodesSynced: number;
  collectedAt: number;
}

interface SelectedCell {
  row: IspHealthRow;
  col: IspHealthColumn;
  cell: IspHealthCell;
}

interface InsightSettings {
  tgAlertsEnabled: boolean;
  autoQuarantine: boolean;
  ispHealthSortEnabled: boolean;
  externalAsnLoaded: boolean;
  asnRangeCount: number;
}

const FILTER_STORAGE_KEY = 'mikrozia:insight:filters';

function loadSavedFilters(): { tab: string; hours: number; transport: string; country: string } {
  try {
    const raw = localStorage.getItem(FILTER_STORAGE_KEY);
    if (!raw) return { tab: 'matrix', hours: 24, transport: 'all', country: 'all' };
    const parsed = JSON.parse(raw) as Partial<{
      tab: string;
      hours: number;
      transport: string;
      country: string;
    }>;
    return {
      tab: parsed.tab === 'blueprints' || parsed.tab === 'alerts' ? parsed.tab : 'matrix',
      hours: [1, 6, 24, 168].includes(Number(parsed.hours)) ? Number(parsed.hours) : 24,
      transport:
        parsed.transport === 'tcp' || parsed.transport === 'udp' ? parsed.transport : 'all',
      country: parsed.country === 'IR' || parsed.country === 'OTHER' ? parsed.country : 'all',
    };
  } catch {
    return { tab: 'matrix', hours: 24, transport: 'all', country: 'all' };
  }
}

export default function IspHealthPage() {
  const { t, i18n } = useTranslation();
  const { isDark, isUltra, antdThemeConfig } = useTheme();
  const { isMobile } = useMediaQuery();
  const [messageApi, messageContextHolder] = message.useMessage();
  useEffect(() => {
    setMessageInstance(messageApi);
  }, [messageApi]);

  const isFa = i18n.language.startsWith('fa');
  const queryClient = useQueryClient();

  const initialFilters = useMemo(() => loadSavedFilters(), []);
  const [activeTab, setActiveTab] = useState<string>(initialFilters.tab);
  const [hours, setHours] = useState<number>(initialFilters.hours);
  const [transport, setTransport] = useState<string>(initialFilters.transport);
  const [country, setCountry] = useState<string>(initialFilters.country);
  const [selected, setSelected] = useState<SelectedCell | null>(null);
  const [subPreviewOpen, setSubPreviewOpen] = useState<boolean>(false);
  const [lastScanBanner, setLastScanBanner] = useState<string | null>(null);

  useEffect(() => {
    try {
      localStorage.setItem(
        FILTER_STORAGE_KEY,
        JSON.stringify({ tab: activeTab, hours, transport, country }),
      );
    } catch {
      // Ignore storage quota / private mode failures.
    }
  }, [activeTab, hours, transport, country]);

  const { data: insightSettings } = useQuery<InsightSettings>({
    queryKey: ['insight-settings'],
    queryFn: async () => {
      const res = await HttpUtil.get<InsightSettings>('/panel/api/insight/settings');
      if (!res.success || !res.obj) {
        return {
          tgAlertsEnabled: false,
          autoQuarantine: false,
          ispHealthSortEnabled: false,
          externalAsnLoaded: false,
          asnRangeCount: 0,
        };
      }
      return res.obj;
    },
  });

  const saveSettingsMutation = useMutation({
    mutationFn: async (next: { tgAlertsEnabled: boolean; autoQuarantine: boolean }) => {
      const res = await HttpUtil.post<InsightSettings>('/panel/api/insight/settings', next, {
        headers: { 'Content-Type': 'application/json' },
      });
      if (!res.success || !res.obj) {
        throw new Error(res.msg || 'Failed to save settings');
      }
      return res.obj;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['insight-settings'] });
      void queryClient.invalidateQueries({ queryKey: ['insight-sub-preview'] });
      void messageApi.success(t('pages.insight.settingsSaved'), 3);
    },
    onError: () => {
      void messageApi.error(t('pages.insight.loadFailed'), 4);
    },
  });

  const resetHistoryMutation = useMutation({
    mutationFn: async () => {
      const res = await HttpUtil.post(
        '/panel/api/insight/reset-telemetry',
        { inboundId: 0 },
        { headers: { 'Content-Type': 'application/json' } },
      );
      if (!res.success) {
        throw new Error(res.msg || 'Reset failed');
      }
      return res;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['insight-matrix'] });
      void queryClient.invalidateQueries({ queryKey: ['insight-blueprints'] });
      void queryClient.invalidateQueries({ queryKey: ['insight-alerts'] });
      void messageApi.success(t('pages.insight.resetDone'), 4);
    },
    onError: () => {
      void messageApi.error(t('pages.insight.loadFailed'), 4);
    },
  });

  const copyReport = async () => {
    const lines: string[] = [
      `Mikrozia Insight Report (${hours}h)`,
      `ISPs: ${summary?.totalIsps ?? 0} | Healthy: ${summary?.healthyPaths ?? 0} | Degraded: ${summary?.degradedPaths ?? 0} | Blocked: ${summary?.blockedPaths ?? 0}`,
      '',
    ];
    for (const r of rows) {
      const best = r.bestColumnKey ? columnByKey.get(r.bestColumnKey) : undefined;
      const parts = columns
        .map((c) => {
          const cell = r.cells[c.key];
          return cell && cell.samples > 0 ? `${c.remark}: ${cell.score}%` : null;
        })
        .filter(Boolean);
      lines.push(
        `• ${ispDisplayName(r)}${r.asn > 0 ? ` (AS${r.asn})` : ''} → Best: ${best ? `${best.remark} (${r.bestScore}%)` : '—'} | ${parts.join(', ')}`,
      );
    }
    try {
      await navigator.clipboard.writeText(lines.join('\n'));
      void messageApi.success(t('pages.insight.reportCopied'), 3);
    } catch {
      void messageApi.error(t('pages.insight.loadFailed'), 3);
    }
  };

  const queryKey = useMemo(
    () => ['insight-matrix', hours, transport, country],
    [hours, transport, country],
  );

  const { data, isLoading, isFetching } = useQuery<IspHealthMatrixResponse>({
    queryKey,
    queryFn: async () => {
      const res = await HttpUtil.get<IspHealthMatrixResponse>(
        `/panel/api/insight/matrix?hours=${hours}&transport=${transport}&country=${country}`,
      );
      if (!res.success || !res.obj) {
        throw new Error(res.msg || 'Failed to load ISP health matrix');
      }
      return res.obj;
    },
    refetchInterval: 30_000,
  });

  const collectMutation = useMutation({
    mutationFn: async () => {
      const res = await HttpUtil.post<CollectResult>('/panel/api/insight/collect');
      if (!res.success || !res.obj) {
        throw new Error(res.msg || 'Collect failed');
      }
      return res.obj;
    },
    onSuccess: (res) => {
      const summaryText = t('pages.insight.scanDone', {
        conntrack: res.conntrackSamples,
        xray: res.xraySamples,
        nodes: res.nodesSynced,
      });
      setLastScanBanner(summaryText);
      void messageApi.success(summaryText, 5);
      void queryClient.invalidateQueries({ queryKey: ['insight-matrix'] });
      void queryClient.invalidateQueries({ queryKey: ['insight-blueprints'] });
      void queryClient.invalidateQueries({ queryKey: ['insight-alerts'] });
    },
    onError: () => {
      void messageApi.error(t('pages.insight.loadFailed'), 5);
    },
  });

  const summary = data?.summary;
  const columns = data?.columns ?? [];
  const rows = data?.rows ?? [];
  const columnByKey = new Map<string, IspHealthColumn>(columns.map((col) => [col.key, col]));

  const ispDisplayName = (row: IspHealthRow) =>
    isFa && row.ispLabelFa ? row.ispLabelFa : row.ispName;

  const lineTypeTag = (lineType: string) => {
    switch (lineType) {
      case 'mobile':
        return <Tag color="blue">{t('pages.insight.lineMobile')}</Tag>;
      case 'fixed':
        return <Tag color="cyan">{t('pages.insight.lineFixed')}</Tag>;
      case 'datacenter':
        return <Tag color="purple">{t('pages.insight.lineDatacenter')}</Tag>;
      default:
        return null;
    }
  };

  return (
    <ConfigProvider theme={antdThemeConfig}>
      {messageContextHolder}
      <Layout
        hasSider
        style={{ minHeight: '100vh' }}
        className={isDark ? (isUltra ? 'dark ultra' : 'dark') : ''}
      >
        <AppSidebar />
        <Layout>
          <Layout.Content style={{ padding: isMobile ? 12 : 24 }}>
            <div className="isp-health-page">
              <div className="isp-health-header">
                <div>
                  <h1 className="isp-health-title">
                    <RadarChartOutlined aria-hidden style={{ marginInlineEnd: 8 }} />
                    {t('pages.insight.title')}
                  </h1>
                  <p className="isp-health-subtitle">{t('pages.insight.subtitle')}</p>
                </div>

                <Space wrap>
                  <Tag
                    color={summary?.conntrackActive ? 'green' : 'default'}
                    icon={<SafetyOutlined aria-hidden />}
                  >
                    {t('pages.insight.sourceConntrack')}
                  </Tag>
                  <Tag
                    color={summary?.xrayActive ? 'blue' : 'default'}
                    icon={<ThunderboltOutlined aria-hidden />}
                  >
                    {t('pages.insight.sourceXray')}
                  </Tag>
                  <Tag
                    color={summary?.multiNodeActive ? 'purple' : 'default'}
                    icon={<ClusterOutlined aria-hidden />}
                  >
                    {t('pages.insight.sourceMultiNode')}
                  </Tag>
                  <Button
                    type="primary"
                    icon={
                      <ReloadOutlined aria-hidden spin={collectMutation.isPending || isFetching} />
                    }
                    loading={collectMutation.isPending}
                    onClick={() => collectMutation.mutate()}
                  >
                    {t('pages.insight.scanNow')}
                  </Button>
                </Space>
              </div>

              <Alert type="info" showIcon title={t('pages.insight.telemetryNote')} />

              {summary && (summary.privateIpOnlyCount ?? 0) > 0 && (
                <Alert
                  type="warning"
                  showIcon
                  title={t('pages.insight.privateIpMasqueradeTitle', {
                    count: summary.privateIpOnlyCount ?? 0,
                  })}
                  description={t('pages.insight.privateIpMasqueradeDesc')}
                />
              )}

              <div
                style={{
                  display: 'flex',
                  flexWrap: 'wrap',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 12,
                  padding: '10px 14px',
                  borderRadius: 10,
                  border: '1px solid var(--ant-color-border-secondary, rgba(148,163,184,0.22))',
                }}
              >
                <Space wrap size={16}>
                  <Space size={6}>
                    <BellOutlined aria-hidden />
                    <span style={{ fontSize: 13 }}>{t('pages.insight.tgAlertsToggle')}</span>
                    <Switch
                      size="small"
                      aria-label={t('pages.insight.tgAlertsToggle')}
                      checked={Boolean(insightSettings?.tgAlertsEnabled)}
                      loading={saveSettingsMutation.isPending}
                      onChange={(checked) =>
                        saveSettingsMutation.mutate({
                          tgAlertsEnabled: checked,
                          autoQuarantine: Boolean(insightSettings?.autoQuarantine),
                        })
                      }
                    />
                  </Space>
                  <Space size={6}>
                    <StopOutlined aria-hidden />
                    <Tooltip title={t('pages.insight.autoQuarantineHint')}>
                      <span style={{ fontSize: 13 }}>
                        {t('pages.insight.autoQuarantineToggle')}
                      </span>
                    </Tooltip>
                    <Switch
                      size="small"
                      aria-label={t('pages.insight.autoQuarantineToggle')}
                      checked={Boolean(insightSettings?.autoQuarantine)}
                      loading={saveSettingsMutation.isPending}
                      onChange={(checked) =>
                        saveSettingsMutation.mutate({
                          tgAlertsEnabled: Boolean(insightSettings?.tgAlertsEnabled),
                          autoQuarantine: checked,
                        })
                      }
                    />
                  </Space>
                  {insightSettings && insightSettings.asnRangeCount > 0 && (
                    <Tag color={insightSettings.externalAsnLoaded ? 'green' : 'blue'} dir="ltr">
                      ASN DB: {insightSettings.asnRangeCount.toLocaleString()}
                    </Tag>
                  )}
                </Space>
                <Space wrap size={8}>
                  <Button
                    size="small"
                    icon={<EyeOutlined aria-hidden />}
                    disabled={rows.length === 0}
                    onClick={() => setSubPreviewOpen(true)}
                  >
                    {t('pages.insight.previewSubBtn')}
                  </Button>
                  <Button
                    size="small"
                    icon={<CopyOutlined aria-hidden />}
                    disabled={rows.length === 0}
                    onClick={() => void copyReport()}
                  >
                    {t('pages.insight.copyReportBtn')}
                  </Button>
                  <Popconfirm
                    title={t('pages.insight.resetConfirmTitle')}
                    onConfirm={() => resetHistoryMutation.mutate()}
                  >
                    <Button
                      size="small"
                      danger
                      icon={<DeleteOutlined aria-hidden />}
                      loading={resetHistoryMutation.isPending}
                    >
                      {t('pages.insight.resetHistoryBtn')}
                    </Button>
                  </Popconfirm>
                </Space>
              </div>

              {lastScanBanner && (
                <Alert
                  type="success"
                  showIcon
                  closable
                  onClose={() => setLastScanBanner(null)}
                  title={lastScanBanner}
                />
              )}

              <Tabs
                activeKey={activeTab}
                onChange={setActiveTab}
                items={[
                  {
                    key: 'matrix',
                    label: (
                      <span>
                        <RadarChartOutlined aria-hidden style={{ marginInlineEnd: 6 }} />
                        {t('pages.insight.tabMatrix')}
                      </span>
                    ),
                  },
                  {
                    key: 'blueprints',
                    label: (
                      <span>
                        <BulbOutlined aria-hidden style={{ marginInlineEnd: 6 }} />
                        {t('pages.insight.tabBlueprints')}
                      </span>
                    ),
                  },
                  {
                    key: 'alerts',
                    label: (
                      <span>
                        <AlertOutlined aria-hidden style={{ marginInlineEnd: 6 }} />
                        {t('pages.insight.tabAlerts')}
                      </span>
                    ),
                  },
                ]}
              />

              {activeTab === 'blueprints' ? (
                <IspBlueprintsTab hours={hours} />
              ) : activeTab === 'alerts' ? (
                <IspAlertsTab />
              ) : (
                <>
                  <div className="isp-health-kpis">
                    <div className="isp-kpi-card">
                      <div className="isp-kpi-label">{t('pages.insight.totalIsps')}</div>
                      <div className="isp-kpi-value">{summary?.totalIsps ?? 0}</div>
                    </div>
                    <div className="isp-kpi-card">
                      <div className="isp-kpi-label">{t('pages.insight.healthyPaths')}</div>
                      <div className="isp-kpi-value" style={{ color: '#059669' }}>
                        {summary?.healthyPaths ?? 0}
                      </div>
                    </div>
                    <div className="isp-kpi-card">
                      <div className="isp-kpi-label">{t('pages.insight.degradedPaths')}</div>
                      <div className="isp-kpi-value" style={{ color: '#d97706' }}>
                        {summary?.degradedPaths ?? 0}
                      </div>
                    </div>
                    <div className="isp-kpi-card">
                      <div className="isp-kpi-label">{t('pages.insight.blockedPaths')}</div>
                      <div className="isp-kpi-value" style={{ color: '#dc2626' }}>
                        {summary?.blockedPaths ?? 0}
                      </div>
                    </div>
                  </div>

                  <div className="isp-health-toolbar">
                    <div className="isp-health-filters">
                      <Segmented
                        value={hours}
                        onChange={(val) => setHours(Number(val))}
                        options={[
                          { label: '1h', value: 1 },
                          { label: '6h', value: 6 },
                          { label: '24h', value: 24 },
                          { label: '7d', value: 168 },
                        ]}
                      />
                      <Segmented
                        value={transport}
                        onChange={(val) => setTransport(String(val))}
                        options={[
                          { label: t('pages.insight.filterAll'), value: 'all' },
                          { label: 'TCP', value: 'tcp' },
                          { label: 'UDP', value: 'udp' },
                        ]}
                      />
                      <Segmented
                        value={country}
                        onChange={(val) => setCountry(String(val))}
                        options={[
                          { label: t('pages.insight.countryAll'), value: 'all' },
                          { label: t('pages.insight.countryIr'), value: 'IR' },
                          { label: t('pages.insight.countryOther'), value: 'OTHER' },
                        ]}
                      />
                    </div>
                  </div>

                  {isLoading ? (
                    <div style={{ padding: 48, textAlign: 'center' }}>
                      <Spin size="large" />
                    </div>
                  ) : rows.length === 0 ? (
                    <Empty
                      description={t('pages.insight.emptyMatrix')}
                      style={{ padding: '48px 16px' }}
                    >
                      <Button
                        type="primary"
                        icon={<ReloadOutlined aria-hidden />}
                        loading={collectMutation.isPending}
                        onClick={() => collectMutation.mutate()}
                      >
                        {t('pages.insight.scanNow')}
                      </Button>
                    </Empty>
                  ) : (
                    <div className="isp-matrix-wrap">
                      <table className="isp-matrix-table">
                        <thead>
                          <tr>
                            <th className="isp-matrix-sticky">{t('pages.insight.colIsp')}</th>
                            {columns.map((col) => (
                              <th key={col.key} scope="col" aria-label={col.remark || col.tag}>
                                <div className="isp-col-head">
                                  <span className="isp-col-remark" title={col.remark}>
                                    {col.remark || col.tag}
                                  </span>
                                  <div className="isp-col-meta">
                                    <Tag style={{ margin: 0, fontSize: 10.5, lineHeight: '16px' }}>
                                      {col.nodeName}
                                    </Tag>
                                    <span dir="ltr">
                                      {col.protocol.toUpperCase()} · {col.port}/
                                      {col.netProto.toUpperCase()}
                                    </span>
                                  </div>
                                </div>
                              </th>
                            ))}
                          </tr>
                        </thead>
                        <tbody>
                          {rows.map((row) => {
                            const bestCol = row.bestColumnKey
                              ? columnByKey.get(row.bestColumnKey)
                              : undefined;
                            return (
                              <tr key={row.key}>
                                <td className="isp-matrix-sticky">
                                  <div className="isp-row-name">{ispDisplayName(row)}</div>
                                  <div className="isp-row-sub">
                                    {row.asn > 0 && <span dir="ltr">AS{row.asn}</span>}
                                    {lineTypeTag(row.lineType)}
                                    <span>
                                      {row.totalSamples} {t('pages.insight.samplesUnit')}
                                    </span>
                                  </div>
                                  {bestCol && (
                                    <div style={{ marginTop: 4 }}>
                                      <Tag
                                        color="green"
                                        icon={<CheckCircleOutlined aria-hidden />}
                                        style={{ fontSize: 11 }}
                                      >
                                        {t('pages.insight.bestInbound')}: {bestCol.remark}
                                      </Tag>
                                    </div>
                                  )}
                                </td>
                                {columns.map((col) => {
                                  const cell = row.cells[col.key];
                                  if (!cell || cell.samples === 0) {
                                    return (
                                      <td key={col.key} className="isp-cell-empty">
                                        —
                                      </td>
                                    );
                                  }
                                  const isBest = row.bestColumnKey === col.key;
                                  return (
                                    <td
                                      key={col.key}
                                      aria-label={`${ispDisplayName(row)} ${col.remark || col.tag} ${cell.score}%`}
                                    >
                                      <Tooltip
                                        title={`${t('pages.insight.passRate')}: ${cell.passRate}% · ${t('pages.insight.unrepliedRate')}: ${cell.unrepliedRate}% · ${t('pages.insight.samplesUnit')}: ${cell.samples}`}
                                      >
                                        <button
                                          type="button"
                                          className={`isp-cell-btn isp-cell--${cell.status}`}
                                          onClick={() => setSelected({ row, col, cell })}
                                        >
                                          <div className="isp-cell-score">
                                            {isBest ? '★ ' : ''}
                                            {cell.score}%
                                          </div>
                                          <div className="isp-cell-meta">
                                            {cell.samples} {t('pages.insight.samplesUnit')}
                                          </div>
                                        </button>
                                      </Tooltip>
                                    </td>
                                  );
                                })}
                              </tr>
                            );
                          })}
                        </tbody>
                      </table>
                    </div>
                  )}

                  <IspCellDetailModal
                    selected={selected}
                    hours={hours}
                    ispDisplayName={ispDisplayName}
                    betterAlt={
                      selected &&
                      selected.row.bestColumnKey &&
                      selected.row.bestColumnKey !== selected.col.key &&
                      columnByKey.has(selected.row.bestColumnKey)
                        ? {
                            remark: columnByKey.get(selected.row.bestColumnKey)?.remark ?? '',
                            score: selected.row.bestScore,
                          }
                        : null
                    }
                    onClose={() => setSelected(null)}
                  />

                  <IspSubPreviewModal
                    open={subPreviewOpen}
                    rows={rows}
                    hours={hours}
                    ispDisplayName={ispDisplayName}
                    onClose={() => setSubPreviewOpen(false)}
                  />
                </>
              )}
            </div>
          </Layout.Content>
        </Layout>
      </Layout>
    </ConfigProvider>
  );
}
