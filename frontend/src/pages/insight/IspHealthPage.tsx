import { useEffect, useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import {
  Alert,
  Button,
  Checkbox,
  ConfigProvider,
  Empty,
  Input,
  Layout,
  Popconfirm,
  Popover,
  Segmented,
  Select,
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
  CompressOutlined,
  CopyOutlined,
  DeleteOutlined,
  DownloadOutlined,
  EnvironmentOutlined,
  ExpandOutlined,
  EyeOutlined,
  MobileOutlined,
  RadarChartOutlined,
  ReloadOutlined,
  SafetyOutlined,
  SearchOutlined,
  SlidersOutlined,
  SortAscendingOutlined,
  StopOutlined,
  ThunderboltOutlined,
  UserOutlined,
} from '@ant-design/icons';

import { useMediaQuery } from '@/hooks/useMediaQuery';
import { useTheme } from '@/hooks/useTheme';
import AppSidebar from '@/layouts/AppSidebar';
import { HttpUtil } from '@/utils';
import { setMessageInstance } from '@/utils/messageBus';
import IspAlertsTab from './IspAlertsTab';
import IspBlueprintsTab from './IspBlueprintsTab';
import IspCellDetailModal from './IspCellDetailModal';
import IspProfilesModal from './IspProfilesModal';
import IspSubPreviewModal from './IspSubPreviewModal';
import IspUserLookupModal from './IspUserLookupModal';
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
  scoreDelta?: number;
  hasDelta?: boolean;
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
  provinces?: string[];
  provincesFa?: string[];
  clientApps?: string[];
  cells: Record<string, IspHealthCell>;
}

export interface IspHourlyTimelinePoint {
  bucketHour: number;
  score: number;
  samples: number;
  passRate: number;
}

export interface IspClientAppStat {
  app: string;
  uniqueUsers: number;
  sharePct: number;
  samples: number;
  healthy: number;
  issues: number;
  switchAways: number;
  score: number;
  passRate: number;
  status: 'healthy' | 'degraded' | 'blocked' | 'insufficient';
  mostUsed?: boolean;
  mostStable?: boolean;
}

export interface IspHealthMatrixResponse {
  summary: {
    hours: number;
    totalIsps: number;
    scannerIspsHidden?: number;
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
  hourlyTimeline?: IspHourlyTimelinePoint[];
  appStats?: IspClientAppStat[];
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
  subBestBadge?: boolean;
  subJsonAutoBalancer?: boolean;
  subProbeEnable?: boolean;
  subHideOfflineNodes?: boolean;
  subNotifyUntil?: number;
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

function buildIspHealthExportJson(payload: {
  hours: number;
  summary: IspHealthMatrixResponse['summary'] | undefined;
  columns: IspHealthColumn[];
  rows: IspHealthRow[];
  hourlyTimeline: IspHourlyTimelinePoint[];
}): string {
  return JSON.stringify(
    {
      exportedAt: new Date().toISOString(),
      ...payload,
    },
    null,
    2,
  );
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
  const [userLookupOpen, setUserLookupOpen] = useState<boolean>(false);
  const [ispProfilesOpen, setIspProfilesOpen] = useState<boolean>(false);
  const [lastScanBanner, setLastScanBanner] = useState<string | null>(null);
  const [includeScanners, setIncludeScanners] = useState<boolean>(false);
  const [nodeFilter, setNodeFilter] = useState<string>('all');
  const [provinceFilter, setProvinceFilter] = useState<string>('all');
  const [appFilter, setAppFilter] = useState<string>('all');
  const [searchQuery, setSearchQuery] = useState<string>('');
  const [hideEmptyCols, setHideEmptyCols] = useState<boolean>(false);
  const [hideDatacenters, setHideDatacenters] = useState<boolean>(true);
  const [isFullscreen, setIsFullscreen] = useState<boolean>(false);

  useEffect(() => {
    if (!isFullscreen) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setIsFullscreen(false);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [isFullscreen]);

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
    mutationFn: async (next: {
      tgAlertsEnabled: boolean;
      autoQuarantine: boolean;
      ispHealthSortEnabled?: boolean;
      subBestBadge?: boolean;
      subJsonAutoBalancer?: boolean;
      subProbeEnable?: boolean;
      subHideOfflineNodes?: boolean;
    }) => {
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

  const notifySubMutation = useMutation({
    mutationFn: async () => {
      const res = await HttpUtil.post<{ subNotifyUntil: number }>(
        '/panel/api/insight/notify-sub-update',
        {},
        { headers: { 'Content-Type': 'application/json' } },
      );
      if (!res.success) {
        throw new Error(res.msg || 'Notify failed');
      }
      return res.obj;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['insight-settings'] });
      void messageApi.success(t('pages.insight.notifySubSent'), 4);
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
      void queryClient.invalidateQueries({ queryKey: ['insight-user-lookup'] });
      void queryClient.invalidateQueries({ queryKey: ['insight-cell-detail'] });
      void queryClient.invalidateQueries({ queryKey: ['insight-sub-preview'] });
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

  const exportJsonReport = () => {
    const json = buildIspHealthExportJson({
      hours,
      summary,
      columns: visibleColumns,
      rows: visibleRows,
      hourlyTimeline,
    });
    const blob = new Blob([json], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `mikrozia-isp-health-${hours}h.json`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
    void messageApi.success(t('pages.insight.reportExported'), 3);
  };

  const queryKey = useMemo(
    () => ['insight-matrix', hours, transport, country, includeScanners],
    [hours, transport, country, includeScanners],
  );

  const { data, isLoading, isFetching } = useQuery<IspHealthMatrixResponse>({
    queryKey,
    queryFn: async () => {
      const res = await HttpUtil.get<IspHealthMatrixResponse>(
        `/panel/api/insight/matrix?hours=${hours}&transport=${transport}&country=${country}&includeScanners=${includeScanners}`,
      );
      if (!res.success || !res.obj) {
        throw new Error(res.msg || 'Failed to load ISP health matrix');
      }
      return res.obj;
    },
    refetchInterval:
      activeTab === 'matrix' && !selected && !subPreviewOpen && !userLookupOpen && !ispProfilesOpen
        ? 30_000
        : false,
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
  const hourlyTimeline = data?.hourlyTimeline ?? [];
  const appStats = data?.appStats ?? [];
  const appStatByName = new Map<string, IspClientAppStat>(appStats.map((st) => [st.app, st]));
  const columnByKey = new Map<string, IspHealthColumn>(columns.map((col) => [col.key, col]));

  const nodeNames = Array.from(new Set(columns.map((c) => c.nodeName).filter(Boolean)));
  const scopeRows = hideDatacenters ? rows.filter((r) => r.lineType !== 'datacenter') : rows;
  const allProvinces = Array.from(
    new Set(
      scopeRows.flatMap((r) => (isFa ? (r.provincesFa ?? r.provinces ?? []) : (r.provinces ?? []))),
    ),
  ).sort();
  const allApps = Array.from(
    new Set([...appStats.map((st) => st.app), ...scopeRows.flatMap((r) => r.clientApps ?? [])]),
  );

  const datacenterCount = rows.filter((r) => r.lineType === 'datacenter').length;
  const searchLower = searchQuery.trim().toLowerCase();
  const visibleRows = rows.filter((r) => {
    if (hideDatacenters && r.lineType === 'datacenter') {
      return false;
    }
    const provList = isFa ? (r.provincesFa ?? r.provinces ?? []) : (r.provinces ?? []);
    if (provinceFilter !== 'all' && !provList.includes(provinceFilter)) {
      return false;
    }
    const appList = r.clientApps ?? [];
    if (appFilter !== 'all' && !appList.includes(appFilter)) {
      return false;
    }
    if (searchLower !== '') {
      const hay =
        `${r.ispName} ${r.ispLabelFa} AS${r.asn} ${provList.join(' ')} ${appList.join(' ')}`.toLowerCase();
      if (!hay.includes(searchLower)) return false;
    }
    return true;
  });

  const visibleColumns = columns.filter((col) => {
    if (nodeFilter !== 'all' && col.nodeName !== nodeFilter) return false;
    if (hideEmptyCols) {
      return visibleRows.some((r) => (r.cells[col.key]?.samples ?? 0) > 0);
    }
    return true;
  });

  // Compute displayed KPI totals from the currently visible rows & columns so
  // toggling "Hide Datacenter / VPS" or any filter immediately reflects accurate counts.
  const displayedSummary = (() => {
    let healthyPaths = 0;
    let degradedPaths = 0;
    let blockedPaths = 0;
    for (const row of visibleRows) {
      for (const col of visibleColumns) {
        const cell = row.cells[col.key];
        if (!cell) continue;
        if (cell.status === 'healthy') healthyPaths++;
        else if (cell.status === 'degraded') degradedPaths++;
        else if (cell.status === 'blocked') blockedPaths++;
      }
    }
    return {
      totalIsps: visibleRows.length,
      healthyPaths,
      degradedPaths,
      blockedPaths,
    };
  })();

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
                    <SortAscendingOutlined aria-hidden />
                    <Tooltip title={t('pages.insight.ispSortHint')}>
                      <span style={{ fontSize: 13 }}>{t('pages.insight.ispSortToggle')}</span>
                    </Tooltip>
                    <Switch
                      size="small"
                      aria-label={t('pages.insight.ispSortToggle')}
                      checked={Boolean(insightSettings?.ispHealthSortEnabled)}
                      loading={saveSettingsMutation.isPending}
                      onChange={(checked) =>
                        saveSettingsMutation.mutate({
                          tgAlertsEnabled: Boolean(insightSettings?.tgAlertsEnabled),
                          autoQuarantine: Boolean(insightSettings?.autoQuarantine),
                          ispHealthSortEnabled: checked,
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
                  <Popover
                    trigger="click"
                    placement="bottom"
                    title={t('pages.insight.smartSubOptionsTitle')}
                    content={
                      <div
                        style={{ display: 'flex', flexDirection: 'column', gap: 10, maxWidth: 320 }}
                      >
                        <div
                          style={{
                            display: 'flex',
                            justifyContent: 'space-between',
                            alignItems: 'center',
                            gap: 12,
                          }}
                        >
                          <div>
                            <div style={{ fontSize: 12.5, fontWeight: 600 }}>
                              {t('pages.insight.subBestBadgeLabel')}
                            </div>
                            <div style={{ fontSize: 11.5, opacity: 0.72 }}>
                              {t('pages.insight.subBestBadgeTip')}
                            </div>
                          </div>
                          <Switch
                            size="small"
                            aria-label={t('pages.insight.subBestBadgeLabel')}
                            checked={insightSettings?.subBestBadge ?? false}
                            loading={saveSettingsMutation.isPending}
                            onChange={(checked) =>
                              saveSettingsMutation.mutate({
                                tgAlertsEnabled: insightSettings?.tgAlertsEnabled ?? false,
                                autoQuarantine: insightSettings?.autoQuarantine ?? false,
                                subBestBadge: checked,
                              })
                            }
                          />
                        </div>
                        <div
                          style={{
                            display: 'flex',
                            justifyContent: 'space-between',
                            alignItems: 'center',
                            gap: 12,
                          }}
                        >
                          <div>
                            <div style={{ fontSize: 12.5, fontWeight: 600 }}>
                              {t('pages.insight.subJsonAutoBalancerLabel')}
                            </div>
                            <div style={{ fontSize: 11.5, opacity: 0.72 }}>
                              {t('pages.insight.subJsonAutoBalancerTip')}
                            </div>
                          </div>
                          <Switch
                            size="small"
                            aria-label={t('pages.insight.subJsonAutoBalancerLabel')}
                            checked={insightSettings?.subJsonAutoBalancer ?? false}
                            loading={saveSettingsMutation.isPending}
                            onChange={(checked) =>
                              saveSettingsMutation.mutate({
                                tgAlertsEnabled: insightSettings?.tgAlertsEnabled ?? false,
                                autoQuarantine: insightSettings?.autoQuarantine ?? false,
                                subJsonAutoBalancer: checked,
                              })
                            }
                          />
                        </div>
                        <div
                          style={{
                            display: 'flex',
                            justifyContent: 'space-between',
                            alignItems: 'center',
                            gap: 12,
                          }}
                        >
                          <div>
                            <div style={{ fontSize: 12.5, fontWeight: 600 }}>
                              {t('pages.insight.subProbeEnableLabel')}
                            </div>
                            <div style={{ fontSize: 11.5, opacity: 0.72 }}>
                              {t('pages.insight.subProbeEnableTip')}
                            </div>
                          </div>
                          <Switch
                            size="small"
                            aria-label={t('pages.insight.subProbeEnableLabel')}
                            checked={insightSettings?.subProbeEnable ?? false}
                            loading={saveSettingsMutation.isPending}
                            onChange={(checked) =>
                              saveSettingsMutation.mutate({
                                tgAlertsEnabled: insightSettings?.tgAlertsEnabled ?? false,
                                autoQuarantine: insightSettings?.autoQuarantine ?? false,
                                subProbeEnable: checked,
                              })
                            }
                          />
                        </div>
                        <div
                          style={{
                            display: 'flex',
                            justifyContent: 'space-between',
                            alignItems: 'center',
                            gap: 12,
                          }}
                        >
                          <div>
                            <div style={{ fontSize: 12.5, fontWeight: 600 }}>
                              {t('pages.insight.subHideOfflineNodesLabel')}
                            </div>
                            <div style={{ fontSize: 11.5, opacity: 0.72 }}>
                              {t('pages.insight.subHideOfflineNodesTip')}
                            </div>
                          </div>
                          <Switch
                            size="small"
                            aria-label={t('pages.insight.subHideOfflineNodesLabel')}
                            checked={insightSettings?.subHideOfflineNodes ?? false}
                            loading={saveSettingsMutation.isPending}
                            onChange={(checked) =>
                              saveSettingsMutation.mutate({
                                tgAlertsEnabled: insightSettings?.tgAlertsEnabled ?? false,
                                autoQuarantine: insightSettings?.autoQuarantine ?? false,
                                subHideOfflineNodes: checked,
                              })
                            }
                          />
                        </div>
                      </div>
                    }
                  >
                    <Button size="small" icon={<ThunderboltOutlined aria-hidden />}>
                      {t('pages.insight.smartSubOptionsBtn')}
                    </Button>
                  </Popover>
                  <Tooltip title={t('pages.insight.ispProfiles.buttonTip')}>
                    <Button
                      size="small"
                      icon={<SlidersOutlined aria-hidden />}
                      onClick={() => setIspProfilesOpen(true)}
                    >
                      {t('pages.insight.ispProfiles.buttonLabel')}
                    </Button>
                  </Tooltip>
                  <Tooltip title={t('pages.insight.notifySubTip')}>
                    <Button
                      size="small"
                      type={(insightSettings?.subNotifyUntil ?? 0) > 0 ? 'primary' : 'default'}
                      ghost={(insightSettings?.subNotifyUntil ?? 0) > 0}
                      icon={<BellOutlined aria-hidden />}
                      loading={notifySubMutation.isPending}
                      onClick={() => notifySubMutation.mutate()}
                    >
                      {t('pages.insight.notifySubBtn')}
                    </Button>
                  </Tooltip>
                  <Button
                    size="small"
                    icon={<UserOutlined aria-hidden />}
                    onClick={() => setUserLookupOpen(true)}
                  >
                    {t('pages.insight.userLookupBtn')}
                  </Button>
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
                  <Button
                    size="small"
                    icon={<DownloadOutlined aria-hidden />}
                    disabled={rows.length === 0}
                    onClick={exportJsonReport}
                  >
                    {t('pages.insight.exportJsonBtn')}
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
                      <div className="isp-kpi-value">{displayedSummary.totalIsps}</div>
                    </div>
                    <div className="isp-kpi-card">
                      <div className="isp-kpi-label">{t('pages.insight.healthyPaths')}</div>
                      <div className="isp-kpi-value" style={{ color: '#059669' }}>
                        {displayedSummary.healthyPaths}
                      </div>
                    </div>
                    <div className="isp-kpi-card">
                      <div className="isp-kpi-label">{t('pages.insight.degradedPaths')}</div>
                      <div className="isp-kpi-value" style={{ color: '#d97706' }}>
                        {displayedSummary.degradedPaths}
                      </div>
                    </div>
                    <div className="isp-kpi-card">
                      <div className="isp-kpi-label">{t('pages.insight.blockedPaths')}</div>
                      <div className="isp-kpi-value" style={{ color: '#dc2626' }}>
                        {displayedSummary.blockedPaths}
                      </div>
                    </div>
                  </div>

                  {hourlyTimeline.length > 0 && (
                    <div className="isp-hourly-bar">
                      <span style={{ fontSize: 12, fontWeight: 600, whiteSpace: 'nowrap' }}>
                        {t('pages.insight.hourlyBarLabel', {
                          window: hours === 168 ? '7d' : `${hours}h`,
                        })}
                      </span>
                      <div className="isp-hourly-pills">
                        {hourlyTimeline.slice(-24).map((pt) => {
                          const dt = new Date(pt.bucketHour * 1000);
                          const hh = `${String(dt.getHours()).padStart(2, '0')}:00`;
                          const bg =
                            pt.score >= 75 ? '#10b981' : pt.score >= 45 ? '#f59e0b' : '#ef4444';
                          const hPx = Math.max(6, Math.round((pt.score / 100) * 24));
                          return (
                            <Tooltip
                              key={pt.bucketHour}
                              title={`${hh} — ${pt.score}/100 (${pt.samples} ${t('pages.insight.samplesUnit')})`}
                            >
                              <div
                                className="isp-hourly-pill"
                                style={{ height: hPx, background: bg }}
                              />
                            </Tooltip>
                          );
                        })}
                      </div>
                    </div>
                  )}

                  {appStats.length > 0 && (
                    <div className="isp-apps-strip">
                      <div className="isp-apps-strip-head">
                        <span style={{ fontSize: 12.5, fontWeight: 600 }}>
                          <MobileOutlined aria-hidden style={{ marginInlineEnd: 6 }} />
                          {t('pages.insight.appStatsTitle')}
                        </span>
                        {appFilter !== 'all' && (
                          <Button size="small" type="link" onClick={() => setAppFilter('all')}>
                            {t('pages.insight.filterAllApps')}
                          </Button>
                        )}
                      </div>
                      <div className="isp-apps-grid">
                        {appStats.map((st) => {
                          const active = appFilter === st.app;
                          const scoreColor =
                            st.status === 'insufficient'
                              ? 'default'
                              : st.score >= 75
                                ? 'green'
                                : st.score >= 45
                                  ? 'orange'
                                  : 'red';
                          return (
                            <button
                              key={st.app}
                              type="button"
                              className={`isp-app-card${active ? ' isp-app-card--active' : ''}`}
                              onClick={() => setAppFilter(active ? 'all' : st.app)}
                            >
                              <div className="isp-app-card-top">
                                <span dir="ltr" className="isp-app-name">
                                  {st.app}
                                </span>
                                <Tag color={scoreColor} style={{ margin: 0, fontWeight: 700 }}>
                                  {st.status === 'insufficient' ? '—' : `${st.score}%`}
                                </Tag>
                              </div>
                              <div className="isp-app-card-meta">
                                <span>
                                  {st.uniqueUsers} {t('pages.insight.usersUnit')} ({st.sharePct}%)
                                </span>
                                <span>·</span>
                                <span>
                                  {st.samples} {t('pages.insight.samplesUnit')}
                                </span>
                              </div>
                              {(st.mostUsed || st.mostStable) && (
                                <div className="isp-app-card-badges">
                                  {st.mostUsed && (
                                    <Tag color="blue" style={{ margin: 0, fontSize: 10.5 }}>
                                      {t('pages.insight.appMostUsed')}
                                    </Tag>
                                  )}
                                  {st.mostStable && (
                                    <Tag color="green" style={{ margin: 0, fontSize: 10.5 }}>
                                      {t('pages.insight.appMostStable')}
                                    </Tag>
                                  )}
                                </div>
                              )}
                            </button>
                          );
                        })}
                      </div>
                    </div>
                  )}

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
                      {nodeNames.length > 1 && (
                        <Select
                          size="small"
                          aria-label={t('pages.insight.filterAllNodes')}
                          style={{ minWidth: 130 }}
                          value={nodeFilter}
                          onChange={setNodeFilter}
                          options={[
                            { label: t('pages.insight.filterAllNodes'), value: 'all' },
                            ...nodeNames.map((n) => ({ label: n, value: n })),
                          ]}
                        />
                      )}
                      {allProvinces.length > 0 && (
                        <Select
                          size="small"
                          showSearch
                          aria-label={t('pages.insight.filterAllProvinces')}
                          style={{ minWidth: 135 }}
                          value={provinceFilter}
                          onChange={setProvinceFilter}
                          options={[
                            { label: t('pages.insight.filterAllProvinces'), value: 'all' },
                            ...allProvinces.map((p) => ({ label: p, value: p })),
                          ]}
                        />
                      )}
                      {allApps.length > 0 && (
                        <Select
                          size="small"
                          showSearch
                          aria-label={t('pages.insight.filterAllApps')}
                          style={{ minWidth: 165 }}
                          value={appFilter}
                          onChange={setAppFilter}
                          options={[
                            { label: t('pages.insight.filterAllApps'), value: 'all' },
                            ...allApps.map((app) => {
                              const st = appStatByName.get(app);
                              return {
                                value: app,
                                label: st
                                  ? `${app} · ${st.uniqueUsers} ${t('pages.insight.usersUnit')} · ${st.score}%`
                                  : app,
                              };
                            }),
                          ]}
                        />
                      )}
                      <Input
                        size="small"
                        allowClear
                        aria-label={t('pages.insight.searchIspPlaceholder')}
                        prefix={<SearchOutlined aria-hidden />}
                        placeholder={t('pages.insight.searchIspPlaceholder')}
                        style={{ width: 175 }}
                        value={searchQuery}
                        onChange={(e) => setSearchQuery(e.target.value)}
                      />
                    </div>
                    <Space wrap size={10}>
                      <Checkbox
                        checked={hideEmptyCols}
                        onChange={(e) => setHideEmptyCols(e.target.checked)}
                      >
                        <span style={{ fontSize: 12.5 }}>{t('pages.insight.hideEmptyCols')}</span>
                      </Checkbox>
                      {datacenterCount > 0 && (
                        <Checkbox
                          checked={hideDatacenters}
                          onChange={(e) => setHideDatacenters(e.target.checked)}
                        >
                          <span style={{ fontSize: 12.5 }}>
                            {t('pages.insight.hideDatacenters', { count: datacenterCount })}
                          </span>
                        </Checkbox>
                      )}
                      {(summary?.scannerIspsHidden ?? 0) > 0 && (
                        <Checkbox
                          checked={includeScanners}
                          onChange={(e) => setIncludeScanners(e.target.checked)}
                        >
                          <span style={{ fontSize: 12.5 }}>
                            {t('pages.insight.showScanners', {
                              count: summary?.scannerIspsHidden ?? 0,
                            })}
                          </span>
                        </Checkbox>
                      )}
                      <Button
                        size="small"
                        icon={
                          isFullscreen ? (
                            <CompressOutlined aria-hidden />
                          ) : (
                            <ExpandOutlined aria-hidden />
                          )
                        }
                        onClick={() => setIsFullscreen((v) => !v)}
                      >
                        {isFullscreen
                          ? t('pages.insight.exitFullscreen')
                          : t('pages.insight.expandMatrix')}
                      </Button>
                    </Space>
                  </div>

                  {isLoading ? (
                    <div style={{ padding: 48, textAlign: 'center' }}>
                      <Spin size="large" />
                    </div>
                  ) : visibleRows.length === 0 ? (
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
                    <div
                      className={`isp-matrix-wrap${isFullscreen ? ' isp-matrix-wrap--fullscreen' : ''}`}
                    >
                      {isFullscreen && (
                        <div
                          style={{
                            display: 'flex',
                            justifyContent: 'flex-end',
                            padding: '8px 12px',
                            borderBottom:
                              '1px solid var(--ant-color-border-secondary, rgba(148,163,184,0.22))',
                          }}
                        >
                          <Button
                            size="small"
                            icon={<CompressOutlined aria-hidden />}
                            onClick={() => setIsFullscreen(false)}
                          >
                            {t('pages.insight.exitFullscreen')}
                          </Button>
                        </div>
                      )}
                      <table className="isp-matrix-table">
                        <thead>
                          <tr>
                            <th className="isp-matrix-sticky">{t('pages.insight.colIsp')}</th>
                            {visibleColumns.map((col) => (
                              <th key={col.key} scope="col" aria-label={col.remark || col.tag}>
                                <div className="isp-col-head">
                                  <span
                                    className="isp-col-remark"
                                    dir="ltr"
                                    title={col.remark || col.tag}
                                  >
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
                          {visibleRows.map((row) => {
                            const bestCol = row.bestColumnKey
                              ? columnByKey.get(row.bestColumnKey)
                              : undefined;
                            const provList = isFa
                              ? (row.provincesFa ?? row.provinces ?? [])
                              : (row.provinces ?? []);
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
                                  {provList.length > 0 && (
                                    <div
                                      style={{
                                        marginTop: 3,
                                        fontSize: 11,
                                        opacity: 0.82,
                                        display: 'flex',
                                        alignItems: 'center',
                                        gap: 4,
                                        flexWrap: 'wrap',
                                      }}
                                    >
                                      <EnvironmentOutlined aria-hidden />
                                      <span>{provList.slice(0, 3).join(' · ')}</span>
                                    </div>
                                  )}
                                  {(row.clientApps?.length ?? 0) > 0 && (
                                    <div
                                      style={{
                                        marginTop: 3,
                                        fontSize: 11,
                                        opacity: 0.82,
                                        display: 'flex',
                                        alignItems: 'center',
                                        gap: 4,
                                        flexWrap: 'wrap',
                                      }}
                                    >
                                      <MobileOutlined aria-hidden />
                                      <span dir="ltr">
                                        {(row.clientApps ?? []).slice(0, 4).join(' · ')}
                                      </span>
                                    </div>
                                  )}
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
                                {visibleColumns.map((col) => {
                                  const cell = row.cells[col.key];
                                  if (!cell || cell.samples === 0) {
                                    return (
                                      <td key={col.key} className="isp-cell-empty">
                                        —
                                      </td>
                                    );
                                  }
                                  const isBest = row.bestColumnKey === col.key;
                                  const delta = cell.scoreDelta ?? 0;
                                  const showDelta = Boolean(cell.hasDelta) && Math.abs(delta) >= 3;
                                  const deltaClass =
                                    delta > 0
                                      ? 'isp-delta--up'
                                      : delta <= -10
                                        ? 'isp-delta--down-crit'
                                        : 'isp-delta--down-warn';
                                  const deltaTooltip = showDelta
                                    ? ` · ${t('pages.insight.trendDeltaLabel')}: ${delta > 0 ? `+${delta}` : delta}`
                                    : '';
                                  return (
                                    <td
                                      key={col.key}
                                      aria-label={`${ispDisplayName(row)} ${col.remark || col.tag} ${cell.score}%`}
                                    >
                                      <Tooltip
                                        title={`${t('pages.insight.passRate')}: ${cell.passRate}% · ${t('pages.insight.unrepliedRate')}: ${cell.unrepliedRate}% · ${t('pages.insight.samplesUnit')}: ${cell.samples}${deltaTooltip}`}
                                      >
                                        <button
                                          type="button"
                                          className={`isp-cell-btn isp-cell--${cell.status}`}
                                          onClick={() => setSelected({ row, col, cell })}
                                        >
                                          <div className="isp-cell-score">
                                            {isBest ? '★ ' : ''}
                                            {cell.score}%
                                            {showDelta && (
                                              <span
                                                className={`isp-cell-delta ${deltaClass}`}
                                                dir="ltr"
                                              >
                                                {delta > 0 ? `▲+${delta}` : `▼${delta}`}
                                              </span>
                                            )}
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
                      selected.cell.score < 98 &&
                      selected.row.bestScore > selected.cell.score &&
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
                </>
              )}

              <IspSubPreviewModal
                open={subPreviewOpen}
                rows={rows}
                hours={hours}
                ispDisplayName={ispDisplayName}
                onClose={() => setSubPreviewOpen(false)}
              />
              <IspUserLookupModal
                open={userLookupOpen}
                hours={hours}
                onClose={() => setUserLookupOpen(false)}
              />
              <IspProfilesModal
                open={ispProfilesOpen}
                observedIsps={rows
                  .filter((r) => r.asn > 0)
                  .map((r) => ({ asn: r.asn, name: ispDisplayName(r) }))}
                onClose={() => setIspProfilesOpen(false)}
              />
            </div>
          </Layout.Content>
        </Layout>
      </Layout>
    </ConfigProvider>
  );
}
