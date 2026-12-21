import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import {
  Alert,
  Button,
  Card,
  Checkbox,
  Empty,
  Input,
  InputNumber,
  Modal,
  Progress,
  Space,
  Spin,
  Table,
  Tag,
  message,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  AlertOutlined,
  CheckCircleOutlined,
  ExclamationCircleOutlined,
  SafetyOutlined,
  SyncOutlined,
} from '@ant-design/icons';

import { HttpUtil } from '@/utils';

export interface ProbingEntry {
  key: string;
  nodeId: number;
  nodeName: string;
  inboundId: number;
  remark: string;
  protocol: string;
  port: number;
  netProto: string;
  score: number;
  riskLevel: 'high' | 'medium' | 'low';
  recentSamples: number;
  unrepliedBurst: number;
  earlyDropBurst: number;
  unrepliedRate: number;
  earlyDropRate: number;
  baselineFailRate: number;
  affectedIsps: number;
  actionEn: string;
  actionFa: string;
}

export interface IspAlert {
  id: string;
  kind:
    | 'isp_outage'
    | 'path_blocked'
    | 'path_degraded'
    | 'probing'
    | 'udp_whitelist_block'
    | 'throttling';
  severity: 'critical' | 'warning' | 'info';
  asn: number;
  ispName: string;
  ispLabelFa: string;
  nodeName: string;
  inboundRemark: string;
  score: number;
  titleEn: string;
  titleFa: string;
  detailEn: string;
  detailFa: string;
  alternativeEn?: string;
  alternativeFa?: string;
  detectedAt?: number;
}

export interface NodeLinkHealth {
  nodeId: number;
  nodeName: string;
  address: string;
  status: string;
  latencyMs: number;
  lastHeartbeat: number;
  xrayState?: string;
}

export interface GatewayPingResult {
  target: string;
  sent: number;
  received: number;
  packetLossPct: number;
  avgRttMs: number;
  state: 'ok' | 'degraded' | 'unreachable';
  checkedAt: number;
}

export interface IspAlertsResponse {
  hours: number;
  alerts: IspAlert[];
  probing: ProbingEntry[];
  nodeLinks?: NodeLinkHealth[];
  gatewayPing?: GatewayPingResult;
}

export default function IspAlertsTab() {
  const { t, i18n } = useTranslation();
  const isFa = i18n.language.startsWith('fa');
  const queryClient = useQueryClient();
  const [messageApi, messageContextHolder] = message.useMessage();
  const [rotateTarget, setRotateTarget] = useState<ProbingEntry | null>(null);
  const [rotatePort, setRotatePort] = useState<number>(0);
  const [rotateSni, setRotateSni] = useState<string>('');
  const [rotateClearHistory, setRotateClearHistory] = useState<boolean>(true);

  const rotateMutation = useMutation({
    mutationFn: async () => {
      if (!rotateTarget) throw new Error('No target');
      const res = await HttpUtil.post(
        '/panel/api/insight/rotate-inbound',
        {
          inboundId: rotateTarget.inboundId,
          newPort: rotatePort,
          newSni: rotateSni,
          clearHistory: rotateClearHistory,
        },
        { headers: { 'Content-Type': 'application/json' } },
      );
      if (!res.success) {
        throw new Error(res.msg || 'Rotate failed');
      }
      return res;
    },
    onSuccess: () => {
      void messageApi.success(t('pages.insight.rotateSuccess'), 4);
      setRotateTarget(null);
      void queryClient.invalidateQueries({ queryKey: ['insight-alerts'] });
      void queryClient.invalidateQueries({ queryKey: ['insight-matrix'] });
      void queryClient.invalidateQueries({ queryKey: ['inbounds'] });
    },
    onError: (err) => {
      const detail = err instanceof Error && err.message ? err.message : '';
      void messageApi.error(detail || t('pages.insight.rotateFailed'), 5);
    },
  });

  const { data, isLoading } = useQuery<IspAlertsResponse>({
    queryKey: ['insight-alerts'],
    queryFn: async () => {
      const res = await HttpUtil.get<IspAlertsResponse>('/panel/api/insight/alerts?hours=6');
      if (!res.success || !res.obj) {
        throw new Error(res.msg || 'Failed to load alerts');
      }
      return res.obj;
    },
    refetchInterval: 30_000,
  });

  if (isLoading) {
    return (
      <div style={{ padding: 48, textAlign: 'center' }}>
        <Spin size="large" />
      </div>
    );
  }

  const alerts = data?.alerts ?? [];
  const probing = data?.probing ?? [];
  const nodeLinks = data?.nodeLinks ?? [];
  const gatewayPing = data?.gatewayPing;

  const kindTag = (kind: IspAlert['kind']) => {
    switch (kind) {
      case 'isp_outage':
        return <Tag color="magenta">{t('pages.insight.alertKindOutage')}</Tag>;
      case 'path_blocked':
        return <Tag color="red">{t('pages.insight.alertKindBlocked')}</Tag>;
      case 'path_degraded':
        return <Tag color="orange">{t('pages.insight.alertKindDegraded')}</Tag>;
      case 'probing':
        return <Tag color="volcano">{t('pages.insight.alertKindProbing')}</Tag>;
      case 'udp_whitelist_block':
        return <Tag color="purple">{t('pages.insight.alertKindUdpWhitelist')}</Tag>;
      case 'throttling':
        return <Tag color="gold">{t('pages.insight.alertKindThrottling')}</Tag>;
    }
  };

  const columns: ColumnsType<ProbingEntry> = [
    {
      title: t('pages.insight.colNodeInbound'),
      key: 'inbound',
      render: (_, rec) => (
        <Space orientation="vertical" size={2}>
          <span style={{ fontWeight: 700 }}>{rec.remark}</span>
          <Space size={4}>
            <Tag style={{ margin: 0, fontSize: 11 }}>{rec.nodeName}</Tag>
            <span dir="ltr" style={{ fontSize: 11.5, opacity: 0.78 }}>
              {rec.protocol.toUpperCase()} · {rec.port}/{rec.netProto.toUpperCase()}
            </span>
          </Space>
        </Space>
      ),
    },
    {
      title: t('pages.insight.colProbeScore'),
      dataIndex: 'score',
      key: 'score',
      width: 170,
      render: (score: number, rec) => (
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <Progress
            percent={score}
            size="small"
            showInfo={false}
            style={{ flex: 1, marginBottom: 0 }}
            strokeColor={
              rec.riskLevel === 'high'
                ? '#ef4444'
                : rec.riskLevel === 'medium'
                  ? '#f59e0b'
                  : '#10b981'
            }
          />
          <span
            dir="ltr"
            style={{
              fontWeight: 600,
              fontSize: 12,
              whiteSpace: 'nowrap',
              unicodeBidi: 'isolate',
            }}
          >
            {`${score} / 100`}
          </span>
        </div>
      ),
    },
    {
      title: t('pages.insight.unrepliedRate'),
      key: 'unreplied',
      render: (_, rec) => (
        <span dir="ltr">
          {rec.unrepliedRate}% ({rec.unrepliedBurst})
        </span>
      ),
    },
    {
      title: t('pages.insight.earlyDropRate'),
      key: 'earlyDrop',
      render: (_, rec) => (
        <span dir="ltr">
          {rec.earlyDropRate}% ({rec.earlyDropBurst})
        </span>
      ),
    },
    {
      title: t('pages.insight.colAffectedIsps'),
      dataIndex: 'affectedIsps',
      key: 'affectedIsps',
      width: 110,
    },
    {
      title: t('pages.insight.colRecommendation'),
      key: 'action',
      render: (_, rec) => (
        <Space wrap size={8}>
          <span style={{ fontSize: 12.5 }}>{isFa ? rec.actionFa : rec.actionEn}</span>
          {rec.nodeId === 0 && rec.inboundId > 0 && (
            <Button
              size="small"
              icon={<SyncOutlined aria-hidden />}
              onClick={() => {
                setRotateTarget(rec);
                setRotatePort(20000 + Math.floor(Math.random() * 35000));
                setRotateSni('');
                setRotateClearHistory(true);
              }}
            >
              {t('pages.insight.rotateBtn')}
            </Button>
          )}
        </Space>
      ),
    },
  ];

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      {messageContextHolder}
      <Alert
        type="info"
        showIcon
        icon={<SafetyOutlined aria-hidden />}
        title={t('pages.insight.alertsHint')}
      />

      <Card
        size="small"
        title={
          <Space>
            <AlertOutlined aria-hidden />
            <span>{t('pages.insight.activeAlertsTitle')}</span>
            <Tag color={alerts.length > 0 ? 'red' : 'green'}>{alerts.length}</Tag>
          </Space>
        }
      >
        {alerts.length === 0 ? (
          <Alert
            type="success"
            showIcon
            icon={<CheckCircleOutlined aria-hidden />}
            title={t('pages.insight.noActiveAlerts')}
          />
        ) : (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
            {alerts.map((al) => {
              const title = isFa ? al.titleFa : al.titleEn;
              const detail = isFa ? al.detailFa : al.detailEn;
              const alt = isFa ? al.alternativeFa : al.alternativeEn;
              return (
                <Alert
                  key={al.id}
                  type={al.severity === 'critical' ? 'error' : 'warning'}
                  showIcon
                  icon={<ExclamationCircleOutlined aria-hidden />}
                  title={
                    <Space wrap>
                      {kindTag(al.kind)}
                      <strong>{title}</strong>
                      {al.detectedAt && al.detectedAt > 0 && (
                        <Tag style={{ margin: 0, fontSize: 11 }}>
                          <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                            {new Date(al.detectedAt * 1000).toLocaleTimeString(
                              isFa ? 'fa-IR' : 'en-US',
                              {
                                hour: '2-digit',
                                minute: '2-digit',
                              },
                            )}
                          </span>
                        </Tag>
                      )}
                    </Space>
                  }
                  description={
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                      <div>{detail}</div>
                      {alt && <div style={{ fontWeight: 600, color: '#059669' }}>✓ {alt}</div>}
                    </div>
                  }
                />
              );
            })}
          </div>
        )}
      </Card>

      {(nodeLinks.length > 0 || gatewayPing) && (
        <Card size="small" title={t('pages.insight.nodeLinksTitle')}>
          <Space wrap size={10}>
            {gatewayPing && (
              <Tag
                color={
                  gatewayPing.state === 'ok'
                    ? 'green'
                    : gatewayPing.state === 'degraded'
                      ? 'orange'
                      : 'red'
                }
                style={{ padding: '4px 10px', fontSize: 12.5 }}
              >
                <span dir="ltr">
                  MikroTik Gateway → {gatewayPing.target} · {gatewayPing.state.toUpperCase()} ·{' '}
                  {gatewayPing.avgRttMs} ms ({gatewayPing.packetLossPct}% loss)
                </span>
              </Tag>
            )}
            {nodeLinks.map((nl) => (
              <Tag
                key={nl.nodeId}
                color={nl.status === 'online' ? 'green' : 'red'}
                style={{ padding: '4px 10px', fontSize: 12.5 }}
              >
                <span dir="ltr">
                  {nl.nodeName} ({nl.address}) · {nl.status.toUpperCase()}
                  {nl.latencyMs > 0 ? ` · ${nl.latencyMs} ms` : ''}
                </span>
              </Tag>
            ))}
          </Space>
        </Card>
      )}

      <Card size="small" title={t('pages.insight.probingRadarTitle')}>
        {probing.length === 0 ? (
          <Empty description={t('pages.insight.emptyProbing')} />
        ) : (
          <Table<ProbingEntry>
            rowKey="key"
            size="small"
            pagination={false}
            scroll={{ x: 760 }}
            columns={columns}
            dataSource={probing}
          />
        )}
      </Card>

      <Modal
        open={rotateTarget !== null}
        onCancel={() => setRotateTarget(null)}
        title={
          rotateTarget
            ? `${t('pages.insight.rotateModalTitle')}: ${rotateTarget.remark}`
            : t('pages.insight.rotateModalTitle')
        }
        okText={t('pages.insight.rotateConfirmBtn')}
        confirmLoading={rotateMutation.isPending}
        onOk={() => rotateMutation.mutate()}
      >
        <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
          <div>
            <div style={{ marginBottom: 4, fontWeight: 600 }}>
              {t('pages.insight.newPortLabel')}
            </div>
            <InputNumber
              aria-label={t('pages.insight.newPortLabel')}
              dir="ltr"
              min={1}
              max={65535}
              style={{ width: '100%' }}
              value={rotatePort}
              onChange={(val) => setRotatePort(typeof val === 'number' ? val : 0)}
            />
          </div>
          <div>
            <div style={{ marginBottom: 4, fontWeight: 600 }}>{t('pages.insight.newSniLabel')}</div>
            <Input
              aria-label={t('pages.insight.newSniLabel')}
              dir="ltr"
              placeholder="www.cloudflare.com"
              value={rotateSni}
              onChange={(e) => setRotateSni(e.target.value)}
            />
          </div>
          <Checkbox
            checked={rotateClearHistory}
            onChange={(e) => setRotateClearHistory(e.target.checked)}
          >
            {t('pages.insight.clearOldTelemetryCheck')}
          </Checkbox>
        </div>
      </Modal>
    </div>
  );
}
