import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { Alert, Modal, Select, Space, Spin, Table, Tag } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { CheckCircleOutlined, StopOutlined } from '@ant-design/icons';

import { HttpUtil } from '@/utils';
import type { IspHealthRow } from './IspHealthPage';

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
  const [selectedKey, setSelectedKey] = useState<string>('');
  const activeRow = rows.find((r) => r.key === selectedKey) ?? rows[0];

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
    <Modal
      open={open}
      onCancel={onClose}
      footer={null}
      width={660}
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

        {isLoading ? (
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
        )}
      </div>
    </Modal>
  );
}
