import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { Alert, Empty, Modal, Space, Spin, Table, Tag, Tooltip } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { WarningOutlined } from '@ant-design/icons';

import { HttpUtil, SizeFormatter } from '@/utils';
import type { IspHealthCell, IspHealthColumn, IspHealthRow } from './IspHealthPage';

interface IspHourlyPoint {
  bucketHour: number;
  score: number;
  samples: number;
  passRate: number;
  unrepliedRate: number;
  earlyDropRate: number;
  bytesTotal: number;
  avgBytesPerSample: number;
}

interface ConnectionEvent {
  timestamp: number;
  nodeId: number;
  nodeName: string;
  inboundId: number;
  port: number;
  protocol: string;
  asn: number;
  ispName: string;
  clientEmail?: string;
  clientIp: string;
  clientApp?: string;
  province?: string;
  signal:
    | 'healthy'
    | 'unreplied'
    | 'early_drop'
    | 'throttled'
    | 'switch_away'
    | 'sub_retry'
    | 'sub_bypass'
    | 'client_probe'
    | 'user_report';
  detail?: string;
  bytes?: number;
}

interface IspCellDetailResponse {
  hours: number;
  cell?: IspHealthCell;
  hourly: IspHourlyPoint[];
  events: ConnectionEvent[];
  throttledCount: number;
  subRetryCount: number;
}

interface IspCellDetailModalProps {
  selected: {
    row: IspHealthRow;
    col: IspHealthColumn;
    cell: IspHealthCell;
  } | null;
  hours: number;
  ispDisplayName: (row: IspHealthRow) => string;
  betterAlt?: { remark: string; score: number } | null;
  onClose: () => void;
}

function HourlyTrendChart({ points }: { points: IspHourlyPoint[] }) {
  if (points.length === 0) return null;
  const w = 560;
  const h = 110;
  const padX = 16;
  const padY = 14;
  const innerW = w - padX * 2;
  const innerH = h - padY * 2;

  const coords = points.map((pt, idx) => {
    const x = points.length === 1 ? w / 2 : padX + (idx / (points.length - 1)) * innerW;
    const y = padY + innerH - (Math.max(0, Math.min(100, pt.score)) / 100) * innerH;
    return { x, y, pt };
  });

  const polyline = coords.map((c) => `${c.x.toFixed(1)},${c.y.toFixed(1)}`).join(' ');
  const areaPath =
    coords.length > 1
      ? `M ${coords[0].x.toFixed(1)},${(padY + innerH).toFixed(1)} ` +
        coords.map((c) => `L ${c.x.toFixed(1)},${c.y.toFixed(1)}`).join(' ') +
        ` L ${coords[coords.length - 1].x.toFixed(1)},${(padY + innerH).toFixed(1)} Z`
      : '';

  const colorFor = (score: number) =>
    score >= 75 ? '#10b981' : score >= 45 ? '#f59e0b' : '#ef4444';

  return (
    <div style={{ width: '100%', overflowX: 'auto' }}>
      <svg
        viewBox={`0 0 ${w} ${h}`}
        style={{ width: '100%', height: 110, display: 'block' }}
        role="img"
        aria-label="Hourly health score trend"
      >
        {[0, 50, 100].map((v) => {
          const y = padY + innerH - (v / 100) * innerH;
          return (
            <line
              key={v}
              x1={padX}
              x2={w - padX}
              y1={y}
              y2={y}
              stroke="currentColor"
              strokeOpacity={0.14}
              strokeDasharray="3 3"
            />
          );
        })}
        {areaPath && <path d={areaPath} fill="#10b981" fillOpacity={0.12} />}
        {coords.length > 1 && (
          <polyline fill="none" stroke="#10b981" strokeWidth={2.2} points={polyline} />
        )}
        {coords.map((c, idx) => {
          const dt = new Date(c.pt.bucketHour * 1000);
          const label = `${String(dt.getHours()).padStart(2, '0')}:00 — ${c.pt.score}/100 (${c.pt.samples})`;
          return (
            <Tooltip key={idx} title={label}>
              <circle
                cx={c.x}
                cy={c.y}
                r={4}
                fill={colorFor(c.pt.score)}
                stroke="#fff"
                strokeWidth={1.2}
              />
            </Tooltip>
          );
        })}
      </svg>
    </div>
  );
}

export default function IspCellDetailModal({
  selected,
  hours,
  ispDisplayName,
  betterAlt,
  onClose,
}: IspCellDetailModalProps) {
  const { t, i18n } = useTranslation();
  const isFa = i18n.language.startsWith('fa');

  const provFaMap = new Map<string, string>();
  if (selected) {
    const enList = selected.row.provinces ?? [];
    const faList = selected.row.provincesFa ?? [];
    for (let i = 0; i < enList.length; i++) {
      if (enList[i] && faList[i]) {
        provFaMap.set(enList[i], faList[i]);
      }
    }
  }

  const { data: detail, isLoading } = useQuery<IspCellDetailResponse>({
    queryKey: [
      'insight-cell-detail',
      selected?.col.nodeId,
      selected?.col.inboundId,
      selected?.row.asn,
      selected?.row.ispName,
      hours,
    ],
    enabled: selected !== null,
    queryFn: async () => {
      if (!selected) {
        return { hours, hourly: [], events: [], throttledCount: 0, subRetryCount: 0 };
      }
      const params = new URLSearchParams({
        nodeId: String(selected.col.nodeId),
        inboundId: String(selected.col.inboundId),
        asn: String(selected.row.asn),
        ispName: selected.row.ispName,
        hours: String(hours),
      });
      const res = await HttpUtil.get<IspCellDetailResponse>(
        `/panel/api/insight/cell-detail?${params.toString()}`,
      );
      if (!res.success || !res.obj) {
        return { hours, hourly: [], events: [], throttledCount: 0, subRetryCount: 0 };
      }
      return res.obj;
    },
  });

  const signalTag = (sig: ConnectionEvent['signal']) => {
    switch (sig) {
      case 'healthy':
        return <Tag color="green">{t('pages.insight.sigHealthy')}</Tag>;
      case 'unreplied':
        return <Tag color="red">{t('pages.insight.sigUnreplied')}</Tag>;
      case 'early_drop':
        return <Tag color="volcano">{t('pages.insight.sigEarlyDrop')}</Tag>;
      case 'throttled':
        return <Tag color="gold">{t('pages.insight.sigThrottled')}</Tag>;
      case 'switch_away':
        return <Tag color="orange">{t('pages.insight.sigSwitchAway')}</Tag>;
      case 'sub_retry':
        return <Tag color="purple">{t('pages.insight.sigSubRetry')}</Tag>;
      case 'sub_bypass':
        return <Tag color="magenta">{t('pages.insight.sigSubBypass')}</Tag>;
      case 'client_probe':
        return <Tag color="cyan">{t('pages.insight.sigClientProbe')}</Tag>;
      case 'user_report':
        return <Tag color="magenta">{t('pages.insight.sigUserReport')}</Tag>;
    }
  };

  const eventCols: ColumnsType<ConnectionEvent> = [
    {
      title: t('pages.smartDns.colTime'),
      dataIndex: 'timestamp',
      key: 'timestamp',
      width: 90,
      render: (ts: number) =>
        ts > 0 ? (
          <span dir="ltr" style={{ fontSize: 11.5, opacity: 0.78, unicodeBidi: 'isolate' }}>
            {new Date(ts * 1000).toLocaleTimeString(isFa ? 'fa-IR' : 'en-US', {
              hour: '2-digit',
              minute: '2-digit',
              second: '2-digit',
            })}
          </span>
        ) : (
          '—'
        ),
    },
    {
      title: t('pages.insight.colUserIp'),
      key: 'user',
      render: (_, rec) => (
        <div style={{ fontSize: 12 }}>
          {rec.clientEmail && <div style={{ fontWeight: 600 }}>{rec.clientEmail}</div>}
          <Space size={4} wrap>
            <span dir="ltr" style={{ opacity: 0.78 }}>
              {rec.clientIp}
            </span>
            {rec.province && (
              <Tag color="geekblue" style={{ margin: 0, fontSize: 10.5 }}>
                {isFa ? (provFaMap.get(rec.province) ?? rec.province) : rec.province}
              </Tag>
            )}
          </Space>
        </div>
      ),
    },
    {
      title: t('pages.insight.colApp'),
      dataIndex: 'clientApp',
      key: 'app',
      width: 100,
      render: (app?: string) => (app ? <Tag dir="ltr">{app}</Tag> : '—'),
    },
    {
      title: t('pages.insight.colSignal'),
      dataIndex: 'signal',
      key: 'signal',
      width: 120,
      render: (sig: ConnectionEvent['signal']) => signalTag(sig),
    },
    {
      title: t('pages.insight.colDetail'),
      key: 'detail',
      render: (_, rec) => (
        <span style={{ fontSize: 12 }}>
          {rec.detail || '—'}
          {rec.bytes && rec.bytes > 0 ? (
            <>
              {' '}
              <span dir="ltr">({SizeFormatter.sizeFormat(rec.bytes)})</span>
            </>
          ) : null}
        </span>
      ),
    },
  ];

  const liveCell = detail?.cell ?? selected?.cell;

  return (
    <Modal
      open={selected !== null}
      onCancel={onClose}
      footer={null}
      width={680}
      title={
        selected ? (
          <Space size={6} wrap>
            <span>{ispDisplayName(selected.row)}</span>
            <span aria-hidden>{isFa ? '←' : '→'}</span>
            <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
              {selected.col.remark} ({selected.col.nodeName})
            </span>
          </Space>
        ) : (
          ''
        )
      }
    >
      {selected && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          <Space wrap>
            <Tag color="blue">
              <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                {selected.col.protocol.toUpperCase()} / {selected.col.transport.toUpperCase()}
              </span>
            </Tag>
            <Tag>
              <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                {selected.col.port}/{selected.col.netProto.toUpperCase()}
              </span>
            </Tag>
            {selected.col.security && (
              <Tag color="geekblue" dir="ltr">
                {selected.col.security.toUpperCase()}
              </Tag>
            )}
            {selected.col.sni && <Tag dir="ltr">SNI: {selected.col.sni}</Tag>}
            {detail && detail.throttledCount > 0 && (
              <Tag color="gold">
                {t('pages.insight.throttledFlows')}: {detail.throttledCount}
              </Tag>
            )}
            {detail && detail.subRetryCount > 0 && (
              <Tag color="purple">
                {t('pages.insight.subRetries')}: {detail.subRetryCount}
              </Tag>
            )}
          </Space>

          {liveCell && (
            <div className="isp-detail-grid">
              <div className="isp-detail-box">
                <div className="isp-detail-label">{t('pages.insight.healthScore')}</div>
                <div className="isp-detail-val">
                  {liveCell.score}/100 ({liveCell.confidence}% {t('pages.insight.confidence')})
                </div>
              </div>
              <div className="isp-detail-box">
                <div className="isp-detail-label">{t('pages.insight.passRate')}</div>
                <div className="isp-detail-val">{liveCell.passRate}%</div>
              </div>
              <div className="isp-detail-box">
                <div className="isp-detail-label">{t('pages.insight.unrepliedRate')}</div>
                <div className="isp-detail-val">
                  {liveCell.unrepliedRate}% ({liveCell.unrepliedSamples})
                </div>
              </div>
              <div className="isp-detail-box">
                <div className="isp-detail-label">{t('pages.insight.earlyDropRate')}</div>
                <div className="isp-detail-val">
                  {liveCell.earlyDropRate}% ({liveCell.earlyDropSamples})
                </div>
              </div>
              <div className="isp-detail-box">
                <div className="isp-detail-label">{t('pages.insight.switchAwayCount')}</div>
                <div className="isp-detail-val">{liveCell.switchAwayCount}</div>
              </div>
              <div className="isp-detail-box">
                <div className="isp-detail-label">{t('pages.insight.trafficObserved')}</div>
                <div className="isp-detail-val" dir="ltr">
                  {SizeFormatter.sizeFormat(liveCell.bytesTotal)}
                </div>
              </div>
            </div>
          )}

          {betterAlt && (
            <Alert
              type="warning"
              showIcon
              icon={<WarningOutlined aria-hidden />}
              title={t('pages.insight.betterAlternative', {
                name: betterAlt.remark,
                score: betterAlt.score,
              })}
            />
          )}

          <div>
            <div style={{ fontWeight: 600, fontSize: 13, marginBottom: 6 }}>
              {t('pages.insight.hourlyTrendTitle')}
            </div>
            {isLoading ? (
              <Spin size="small" />
            ) : detail && detail.hourly.length > 0 ? (
              <HourlyTrendChart points={detail.hourly} />
            ) : (
              <Empty
                image={Empty.PRESENTED_IMAGE_SIMPLE}
                description={t('pages.insight.noTrend')}
              />
            )}
          </div>

          <div>
            <div style={{ fontWeight: 600, fontSize: 13, marginBottom: 6 }}>
              {t('pages.insight.recentEventsTitle')}
            </div>
            {isLoading ? (
              <Spin size="small" />
            ) : detail && detail.events.length > 0 ? (
              <Table<ConnectionEvent>
                rowKey={(r, i) => `${r.timestamp}-${r.clientIp}-${r.signal}-${i}`}
                size="small"
                pagination={{ pageSize: 5, hideOnSinglePage: true }}
                columns={eventCols}
                dataSource={detail.events}
              />
            ) : (
              <Empty
                image={Empty.PRESENTED_IMAGE_SIMPLE}
                description={
                  (liveCell?.samples ?? 0) > 0
                    ? t('pages.insight.noRecentEventsAggregated', {
                        count: liveCell?.samples ?? 0,
                      })
                    : t('pages.insight.noRecentEvents')
                }
              />
            )}
          </div>
        </div>
      )}
    </Modal>
  );
}
