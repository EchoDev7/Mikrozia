import { useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import {
  Alert,
  Button,
  Empty,
  Modal,
  Segmented,
  Space,
  Spin,
  Tabs,
  Tag,
  Tooltip,
  message,
} from 'antd';
import {
  AlertOutlined,
  BulbOutlined,
  CheckCircleOutlined,
  ClusterOutlined,
  RadarChartOutlined,
  ReloadOutlined,
  SafetyOutlined,
  ThunderboltOutlined,
  WarningOutlined,
} from '@ant-design/icons';

import { HttpUtil, SizeFormatter } from '@/utils';
import IspAlertsTab from './IspAlertsTab';
import IspBlueprintsTab from './IspBlueprintsTab';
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

export default function IspHealthPage() {
  const { t, i18n } = useTranslation();
  const isFa = i18n.language.startsWith('fa');
  const queryClient = useQueryClient();

  const [activeTab, setActiveTab] = useState<string>('matrix');
  const [hours, setHours] = useState<number>(24);
  const [transport, setTransport] = useState<string>('all');
  const [country, setCountry] = useState<string>('all');
  const [selected, setSelected] = useState<SelectedCell | null>(null);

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
      void message.success(
        t('pages.insight.scanDone', {
          conntrack: res.conntrackSamples,
          xray: res.xraySamples,
          nodes: res.nodesSynced,
        }),
      );
      void queryClient.invalidateQueries({ queryKey: ['insight-matrix'] });
    },
    onError: () => {
      void message.error(t('pages.insight.loadFailed'));
    },
  });

  const summary = data?.summary;
  const columns = useMemo(() => data?.columns ?? [], [data?.columns]);
  const rows = data?.rows ?? [];

  const columnByKey = useMemo(() => {
    const map = new Map<string, IspHealthColumn>();
    for (const col of columns) {
      map.set(col.key, col);
    }
    return map;
  }, [columns]);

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
            icon={<ReloadOutlined aria-hidden spin={collectMutation.isPending || isFetching} />}
            loading={collectMutation.isPending}
            onClick={() => collectMutation.mutate()}
          >
            {t('pages.insight.scanNow')}
          </Button>
        </Space>
      </div>

      <Alert type="info" showIcon title={t('pages.insight.telemetryNote')} />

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
            <Empty description={t('pages.insight.emptyMatrix')} style={{ padding: '48px 16px' }}>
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
                              {col.protocol.toUpperCase()} · {col.port}/{col.netProto.toUpperCase()}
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

          <Modal
            open={selected !== null}
            onCancel={() => setSelected(null)}
            footer={null}
            title={
              selected
                ? `${ispDisplayName(selected.row)} → ${selected.col.remark} (${selected.col.nodeName})`
                : ''
            }
          >
            {selected && (
              <div>
                <Space wrap style={{ marginBottom: 8 }}>
                  <Tag color="blue" dir="ltr">
                    {selected.col.protocol.toUpperCase()} / {selected.col.transport.toUpperCase()}
                  </Tag>
                  <Tag dir="ltr">
                    {selected.col.port}/{selected.col.netProto.toUpperCase()}
                  </Tag>
                  {selected.col.security && (
                    <Tag color="geekblue" dir="ltr">
                      {selected.col.security.toUpperCase()}
                    </Tag>
                  )}
                  {selected.col.sni && <Tag dir="ltr">SNI: {selected.col.sni}</Tag>}
                </Space>

                <div className="isp-detail-grid">
                  <div className="isp-detail-box">
                    <div className="isp-detail-label">{t('pages.insight.healthScore')}</div>
                    <div className="isp-detail-val">
                      {selected.cell.score}/100 ({selected.cell.confidence}%{' '}
                      {t('pages.insight.confidence')})
                    </div>
                  </div>
                  <div className="isp-detail-box">
                    <div className="isp-detail-label">{t('pages.insight.passRate')}</div>
                    <div className="isp-detail-val">{selected.cell.passRate}%</div>
                  </div>
                  <div className="isp-detail-box">
                    <div className="isp-detail-label">{t('pages.insight.unrepliedRate')}</div>
                    <div className="isp-detail-val">
                      {selected.cell.unrepliedRate}% ({selected.cell.unrepliedSamples})
                    </div>
                  </div>
                  <div className="isp-detail-box">
                    <div className="isp-detail-label">{t('pages.insight.earlyDropRate')}</div>
                    <div className="isp-detail-val">
                      {selected.cell.earlyDropRate}% ({selected.cell.earlyDropSamples})
                    </div>
                  </div>
                  <div className="isp-detail-box">
                    <div className="isp-detail-label">{t('pages.insight.switchAwayCount')}</div>
                    <div className="isp-detail-val">{selected.cell.switchAwayCount}</div>
                  </div>
                  <div className="isp-detail-box">
                    <div className="isp-detail-label">{t('pages.insight.trafficObserved')}</div>
                    <div className="isp-detail-val">
                      {SizeFormatter.sizeFormat(selected.cell.bytesTotal)}
                    </div>
                  </div>
                </div>

                {selected.row.bestColumnKey &&
                  selected.row.bestColumnKey !== selected.col.key &&
                  columnByKey.has(selected.row.bestColumnKey) && (
                    <Alert
                      style={{ marginTop: 14 }}
                      type="warning"
                      showIcon
                      icon={<WarningOutlined aria-hidden />}
                      title={t('pages.insight.betterAlternative', {
                        name: columnByKey.get(selected.row.bestColumnKey)?.remark ?? '',
                        score: selected.row.bestScore,
                      })}
                    />
                  )}
              </div>
            )}
          </Modal>
        </>
      )}
    </div>
  );
}
