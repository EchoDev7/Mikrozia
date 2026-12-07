import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { Alert, Card, Empty, Progress, Space, Spin, Table, Tag } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  AlertOutlined,
  CheckCircleOutlined,
  ExclamationCircleOutlined,
  SafetyOutlined,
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
  kind: 'isp_outage' | 'path_blocked' | 'path_degraded' | 'probing';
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
}

export interface IspAlertsResponse {
  hours: number;
  alerts: IspAlert[];
  probing: ProbingEntry[];
}

export default function IspAlertsTab() {
  const { t, i18n } = useTranslation();
  const isFa = i18n.language.startsWith('fa');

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
    }
  };

  const columns: ColumnsType<ProbingEntry> = [
    {
      title: t('pages.insight.colNodeInbound'),
      key: 'inbound',
      render: (_, rec) => (
        <Space direction="vertical" size={2}>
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
        <div>
          <Progress
            percent={score}
            size="small"
            strokeColor={
              rec.riskLevel === 'high'
                ? '#ef4444'
                : rec.riskLevel === 'medium'
                  ? '#f59e0b'
                  : '#10b981'
            }
          />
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
        <span style={{ fontSize: 12.5 }}>{isFa ? rec.actionFa : rec.actionEn}</span>
      ),
    },
  ];

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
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
    </div>
  );
}
