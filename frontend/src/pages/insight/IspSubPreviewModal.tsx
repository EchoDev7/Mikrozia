import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import {
  Alert,
  Button,
  Modal,
  Select,
  Space,
  Spin,
  Table,
  Tabs,
  Tag,
  Typography,
  message,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { CheckCircleOutlined, CopyOutlined, StopOutlined } from '@ant-design/icons';

import { ClipboardManager, HttpUtil } from '@/utils';
import type { IspHealthRow } from './IspHealthPage';

interface SubInspectResponse {
  asn: number;
  ispName: string;
  effectiveInterval: string;
  notifyActive: boolean;
  degraded: boolean;
  matchedProfile?: { id: string; asn: number; name: string } | null;
  activeFeatures: string[];
  headers: Record<string, string>;
  injectedJsonBlock: string;
  injectedLinkExtra: string;
  injectedClashHint: string;
}

interface SubPreviewItem {
  rank: number;
  nodeId: number;
  nodeName: string;
  inboundId: number;
  remark: string;
  protocol: string;
  port: number;
  netProto: string;
  score: number;
  samples: number;
  confidence: number;
  status: string;
  recommended: boolean;
  quarantined: boolean;
}

interface IspSubPreviewResponse {
  asn: number;
  ispName: string;
  ispLabelFa: string;
  ispHealthSortEnabled: boolean;
  autoQuarantine: boolean;
  items: SubPreviewItem[];
}

interface IspSubPreviewModalProps {
  open: boolean;
  rows: IspHealthRow[];
  hours: number;
  ispDisplayName: (row: IspHealthRow) => string;
  onClose: () => void;
}

export default function IspSubPreviewModal({
  open,
  rows,
  hours,
  ispDisplayName,
  onClose,
}: IspSubPreviewModalProps) {
  const { t } = useTranslation();
  const [messageApi, messageContextHolder] = message.useMessage();
  const [selectedKey, setSelectedKey] = useState<string>('');
  const [activeTab, setActiveTab] = useState<string>('ranking');
  const activeRow = rows.find((r) => r.key === selectedKey) ?? rows[0];

  const { data: inspectData, isLoading: inspectLoading } = useQuery<SubInspectResponse>({
    queryKey: ['insight-sub-inspect', activeRow?.asn, activeRow?.ispName, hours],
    enabled: open && activeTab === 'inspector' && Boolean(activeRow),
    queryFn: async () => {
      const params = new URLSearchParams({
        asn: String(activeRow?.asn ?? 0),
        ispName: activeRow?.ispName ?? '',
        hours: String(hours),
      });
      const res = await HttpUtil.get<SubInspectResponse>(
        `/panel/api/insight/sub-inspect?${params.toString()}`,
      );
      if (!res.success || !res.obj) {
        throw new Error(res.msg || 'Failed to inspect sub output');
      }
      return res.obj;
    },
  });

  const copyText = async (val: string) => {
    if (!val) return;
    const ok = await ClipboardManager.copyText(val);
    if (ok) messageApi.success(t('copied'));
  };

  const { data, isLoading } = useQuery<IspSubPreviewResponse>({
    queryKey: ['insight-sub-preview', activeRow?.asn, activeRow?.ispName, hours],
    enabled: open && Boolean(activeRow),
    queryFn: async () => {
      const params = new URLSearchParams({
        asn: String(activeRow?.asn ?? 0),
        ispName: activeRow?.ispName ?? '',
        hours: String(hours),
      });
      const res = await HttpUtil.get<IspSubPreviewResponse>(
        `/panel/api/insight/sub-preview?${params.toString()}`,
      );
      if (!res.success || !res.obj) {
        throw new Error(res.msg || 'Failed to load sub preview');
      }
      return res.obj;
    },
  });

  const cols: ColumnsType<SubPreviewItem> = [
    {
      title: '#',
      key: 'rank',
      width: 64,
      render: (_, rec) =>
        rec.quarantined ? (
          <Tag color="red" icon={<StopOutlined aria-hidden />} style={{ margin: 0 }}>
            —
          </Tag>
        ) : (
          <span style={{ fontWeight: 700 }}>#{rec.rank}</span>
        ),
    },
    {
      title: t('pages.insight.colNodeInbound'),
      key: 'inbound',
      render: (_, rec) => (
        <Space wrap size={4}>
          <span style={{ fontWeight: 600 }}>{rec.remark}</span>
          <Tag style={{ margin: 0 }}>{rec.nodeName}</Tag>
          <span dir="ltr" style={{ fontSize: 12, opacity: 0.78 }}>
            {rec.protocol.toUpperCase()} · {rec.port}/{rec.netProto.toUpperCase()}
          </span>
        </Space>
      ),
    },
    {
      title: t('pages.insight.healthScore'),
      key: 'score',
      width: 235,
      render: (_, rec) => {
        if (rec.quarantined) {
          return <Tag color="red">{t('pages.insight.quarantinedBadge')}</Tag>;
        }
        if (rec.status === 'insufficient') {
          return <Tag>{t('pages.insight.waitingTraffic')}</Tag>;
        }
        return (
          <Space wrap size={4}>
            <Tag
              color={rec.score >= 75 ? 'green' : rec.score >= 45 ? 'orange' : 'red'}
              style={{ margin: 0 }}
            >
              {rec.score}/100
            </Tag>
            <span style={{ fontSize: 11.5, opacity: 0.72, whiteSpace: 'nowrap' }}>
              ({rec.samples} {t('pages.insight.samplesUnit')} · {rec.confidence}%)
            </span>
            {rec.recommended && (
              <Tag color="green" icon={<CheckCircleOutlined aria-hidden />} style={{ margin: 0 }}>
                {t('pages.insight.bestInbound')}
              </Tag>
            )}
          </Space>
        );
      },
    },
  ];

  return (
    <>
      {messageContextHolder}
      <Modal
        open={open}
        onCancel={onClose}
        footer={null}
        width={720}
        title={t('pages.insight.subPreviewTitle')}
      >
        <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
          <Space wrap>
            <span>{t('pages.insight.selectIspLabel')}:</span>
            <Select
              aria-label={t('pages.insight.selectIspLabel')}
              style={{ minWidth: 240 }}
              value={activeRow?.key}
              onChange={setSelectedKey}
              options={rows.map((r) => ({
                value: r.key,
                label: `${ispDisplayName(r)}${r.asn > 0 ? ` (AS${r.asn})` : ''}`,
              }))}
            />
          </Space>

          {data && !data.ispHealthSortEnabled && (
            <Alert type="info" showIcon title={t('pages.insight.subSortNotActiveHint')} />
          )}

          <Tabs
            activeKey={activeTab}
            onChange={setActiveTab}
            items={[
              {
                key: 'ranking',
                label: t('pages.insight.subInspector.tabRanking'),
                children: isLoading ? (
                  <div style={{ padding: 24, textAlign: 'center' }}>
                    <Spin />
                  </div>
                ) : (
                  <Table<SubPreviewItem>
                    rowKey={(r) => `${r.nodeId}-${r.inboundId}`}
                    size="small"
                    pagination={false}
                    columns={cols}
                    dataSource={data?.items ?? []}
                  />
                ),
              },
              {
                key: 'inspector',
                label: t('pages.insight.subInspector.tabInspector'),
                children:
                  inspectLoading || !inspectData ? (
                    <div style={{ padding: 24, textAlign: 'center' }}>
                      <Spin />
                    </div>
                  ) : (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
                      <div>
                        <Typography.Text strong style={{ display: 'block', marginBottom: 6 }}>
                          {t('pages.insight.subInspector.headersTitle')}
                        </Typography.Text>
                        <Space wrap size={[6, 6]}>
                          {Object.entries(inspectData.headers || {}).map(([k, v]) => (
                            <Tag key={k} color="blue" style={{ direction: 'ltr' }}>
                              {k}: {v}
                            </Tag>
                          ))}
                        </Space>
                      </div>
                      {inspectData.activeFeatures?.length > 0 && (
                        <div>
                          <Typography.Text strong style={{ display: 'block', marginBottom: 6 }}>
                            {t('pages.insight.subInspector.featuresTitle')}
                          </Typography.Text>
                          <Space wrap size={[6, 6]}>
                            {inspectData.activeFeatures.map((f) => (
                              <Tag key={f} color="green">
                                {f}
                              </Tag>
                            ))}
                          </Space>
                        </div>
                      )}
                      {inspectData.matchedProfile ? (
                        <>
                          {inspectData.injectedJsonBlock && (
                            <div>
                              <Space
                                style={{
                                  justifyContent: 'space-between',
                                  width: '100%',
                                  marginBottom: 4,
                                }}
                              >
                                <Typography.Text strong>
                                  Xray JSON ({inspectData.matchedProfile.name})
                                </Typography.Text>
                                <Button
                                  size="small"
                                  icon={<CopyOutlined aria-hidden />}
                                  onClick={() => void copyText(inspectData.injectedJsonBlock)}
                                >
                                  {t('copy')}
                                </Button>
                              </Space>
                              <pre
                                dir="ltr"
                                style={{
                                  margin: 0,
                                  padding: 10,
                                  borderRadius: 8,
                                  background: 'rgba(15,23,42,0.06)',
                                  maxHeight: 220,
                                  overflow: 'auto',
                                  fontSize: 12,
                                }}
                              >
                                {inspectData.injectedJsonBlock}
                              </pre>
                            </div>
                          )}
                          {inspectData.injectedLinkExtra && (
                            <div>
                              <Typography.Text strong style={{ display: 'block', marginBottom: 4 }}>
                                Base64 URI (XHTTP XMUX)
                              </Typography.Text>
                              <pre
                                dir="ltr"
                                style={{
                                  margin: 0,
                                  padding: 8,
                                  borderRadius: 8,
                                  background: 'rgba(15,23,42,0.06)',
                                  overflow: 'auto',
                                  fontSize: 12,
                                }}
                              >
                                {inspectData.injectedLinkExtra}
                              </pre>
                            </div>
                          )}
                          {inspectData.injectedClashHint && (
                            <div>
                              <Typography.Text strong style={{ display: 'block', marginBottom: 4 }}>
                                Clash / Mihomo
                              </Typography.Text>
                              <pre
                                dir="ltr"
                                style={{
                                  margin: 0,
                                  padding: 8,
                                  borderRadius: 8,
                                  background: 'rgba(15,23,42,0.06)',
                                  overflow: 'auto',
                                  fontSize: 12,
                                }}
                              >
                                {inspectData.injectedClashHint}
                              </pre>
                            </div>
                          )}
                        </>
                      ) : (
                        <Alert
                          type="info"
                          showIcon
                          title={t('pages.insight.subInspector.noProfileMatched')}
                        />
                      )}
                    </div>
                  ),
              },
            ]}
          />
        </div>
      </Modal>
    </>
  );
}
