import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import {
  Alert,
  Card,
  Empty,
  Input,
  Modal,
  Segmented,
  Space,
  Spin,
  Table,
  Tag,
  Typography,
} from 'antd';
import {
  EnvironmentOutlined,
  MobileOutlined,
  SearchOutlined,
  UserOutlined,
} from '@ant-design/icons';

import { HttpUtil } from '@/utils';

const { Text } = Typography;

interface UserLookupISP {
  asn: number;
  ispName: string;
  ispLabelFa: string;
  country: string;
  provinces?: string[];
  provincesFa?: string[];
}

interface UserLookupInbound {
  nodeId: number;
  nodeName: string;
  inboundId: number;
  remark?: string;
  port: number;
  protocol: string;
  samples: number;
  healthy: number;
  issues: number;
  bytes: number;
  lastSeen: number;
}

interface UserLookupEvent {
  timestamp: number;
  nodeName: string;
  port: number;
  protocol: string;
  ispName: string;
  clientIp: string;
  clientApp?: string;
  province?: string;
  signal: string;
  detail?: string;
  bytes?: number;
}

interface UserLookupDevice {
  app?: string;
  deviceModel?: string;
  deviceOs?: string;
  osVersion?: string;
  lastSeen: number;
  blocked?: boolean;
}

interface UserHealthSummary {
  email: string;
  totalEvents: number;
  healthyCount: number;
  issueCount: number;
  switchAwayCount: number;
  subRetryCount: number;
  totalBytes: number;
  lastSeen: number;
  clientApps?: string[];
  clientIps?: string[];
  devices?: UserLookupDevice[];
  isps: UserLookupISP[];
  inbounds: UserLookupInbound[];
  recentEvents: UserLookupEvent[];
}

interface UserLookupResponse {
  query: string;
  hours: number;
  users: UserHealthSummary[];
}

interface Props {
  open: boolean;
  hours: number;
  onClose: () => void;
}

function formatBytes(n: number): string {
  if (!n || n <= 0) return '0 B';
  if (n >= 1024 ** 3) return `${(n / 1024 ** 3).toFixed(2)} GB`;
  if (n >= 1024 ** 2) return `${(n / 1024 ** 2).toFixed(1)} MB`;
  if (n >= 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${n} B`;
}

function signalColor(sig: string): string {
  switch (sig) {
    case 'healthy':
      return 'green';
    case 'throttled':
    case 'switch_away':
    case 'sub_retry':
    case 'sub_bypass':
      return 'orange';
    case 'client_probe':
      return 'cyan';
    case 'user_report':
      return 'magenta';
    case 'unreplied':
    case 'early_drop':
      return 'red';
    default:
      return 'default';
  }
}

function signalLabel(sig: string, t: (key: string) => string): string {
  switch (sig) {
    case 'healthy':
      return t('pages.insight.sigHealthy');
    case 'unreplied':
      return t('pages.insight.sigUnreplied');
    case 'early_drop':
      return t('pages.insight.sigEarlyDrop');
    case 'throttled':
      return t('pages.insight.sigThrottled');
    case 'switch_away':
      return t('pages.insight.sigSwitchAway');
    case 'sub_retry':
      return t('pages.insight.sigSubRetry');
    case 'sub_bypass':
      return t('pages.insight.sigSubBypass');
    case 'client_probe':
      return t('pages.insight.sigClientProbe');
    case 'user_report':
      return t('pages.insight.sigUserReport');
    default:
      return sig;
  }
}

export default function IspUserLookupModal({ open, hours, onClose }: Props) {
  const { t, i18n } = useTranslation();
  const isFa = i18n.language.startsWith('fa');
  const [inputVal, setInputVal] = useState('');
  const [submittedQuery, setSubmittedQuery] = useState('');
  const [windowHours, setWindowHours] = useState<number>(hours === 168 ? 168 : 24);

  const { data, isFetching, error } = useQuery<UserLookupResponse>({
    queryKey: ['insight-user-lookup', submittedQuery, windowHours],
    enabled: open && submittedQuery.trim().length > 0,
    queryFn: async () => {
      const q = encodeURIComponent(submittedQuery.trim());
      const res = await HttpUtil.get<UserLookupResponse>(
        `/panel/api/insight/user-lookup?q=${q}&hours=${windowHours}`,
      );
      if (!res.success || !res.obj) {
        throw new Error(res.msg || 'User lookup failed');
      }
      return res.obj;
    },
  });

  const handleSearch = (val: string) => {
    setSubmittedQuery(val.trim());
  };

  return (
    <Modal
      open={open}
      onCancel={onClose}
      footer={null}
      width={780}
      destroyOnHidden
      title={
        <Space size={8}>
          <UserOutlined aria-hidden />
          <span>{t('pages.insight.userLookupTitle')}</span>
        </Space>
      }
    >
      <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
          <Input.Search
            allowClear
            autoFocus
            aria-label={t('pages.insight.userLookupPlaceholder')}
            enterButton={t('pages.insight.userLookupSearchBtn')}
            prefix={<SearchOutlined aria-hidden />}
            placeholder={t('pages.insight.userLookupPlaceholder')}
            value={inputVal}
            onChange={(e) => setInputVal(e.target.value)}
            onSearch={handleSearch}
            style={{ flex: 1 }}
          />
          <Segmented
            value={windowHours}
            onChange={(v) => setWindowHours(Number(v))}
            options={[
              { label: '24h', value: 24 },
              { label: '7d', value: 168 },
            ]}
          />
        </div>

        {error && <Alert type="error" showIcon title={t('pages.insight.loadFailed')} />}

        {isFetching ? (
          <div style={{ padding: 36, textAlign: 'center' }}>
            <Spin />
          </div>
        ) : !submittedQuery ? (
          <Empty
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            description={t('pages.insight.userLookupHint')}
          />
        ) : (data?.users.length ?? 0) === 0 ? (
          <Empty
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            description={t('pages.insight.userLookupEmpty')}
          />
        ) : (
          <div
            style={{
              display: 'flex',
              flexDirection: 'column',
              gap: 12,
              maxHeight: '62vh',
              overflowY: 'auto',
            }}
          >
            {(data?.users ?? []).map((u) => {
              const provFaMap = new Map<string, string>();
              for (const isp of u.isps ?? []) {
                const enList = isp.provinces ?? [];
                const faList = isp.provincesFa ?? [];
                for (let i = 0; i < enList.length; i++) {
                  if (enList[i] && faList[i]) {
                    provFaMap.set(enList[i], faList[i]);
                  }
                }
              }
              return (
                <Card
                  key={u.email}
                  size="small"
                  title={
                    <Space wrap size={8}>
                      <Text strong dir="ltr">
                        {u.email}
                      </Text>
                      <Tag color="green">
                        {t('pages.insight.sigHealthy')}: {u.healthyCount}
                      </Tag>
                      {u.issueCount > 0 && (
                        <Tag color="red">
                          {t('pages.insight.userLookupIssues')}: {u.issueCount}
                        </Tag>
                      )}
                      {u.switchAwayCount > 0 && (
                        <Tag color="orange">
                          {t('pages.insight.sigSwitchAway')}: {u.switchAwayCount}
                        </Tag>
                      )}
                      {u.totalBytes > 0 && (
                        <Tag>
                          <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                            {formatBytes(u.totalBytes)}
                          </span>
                        </Tag>
                      )}
                    </Space>
                  }
                  extra={
                    u.lastSeen > 0 ? (
                      <Text type="secondary" style={{ fontSize: 12 }}>
                        <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                          {new Date(u.lastSeen * 1000).toLocaleTimeString()}
                        </span>
                      </Text>
                    ) : null
                  }
                >
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                    <Space wrap size={6}>
                      {(u.isps ?? []).map((isp) => {
                        const provs = isFa
                          ? (isp.provincesFa ?? isp.provinces ?? [])
                          : (isp.provinces ?? []);
                        const label = isFa && isp.ispLabelFa ? isp.ispLabelFa : isp.ispName;
                        return (
                          <Tag key={`${isp.asn}:${isp.ispName}`} color="blue">
                            <span>{label}</span>
                            {isp.asn > 0 && <span dir="ltr"> (AS{isp.asn})</span>}
                            {provs.length > 0 && (
                              <span>
                                {' '}
                                · <EnvironmentOutlined aria-hidden /> {provs.slice(0, 3).join(', ')}
                              </span>
                            )}
                          </Tag>
                        );
                      })}
                      {(u.clientApps ?? []).map((app) => (
                        <Tag key={app} color="purple" dir="ltr">
                          {app}
                        </Tag>
                      ))}
                      {(u.clientIps ?? []).slice(0, 3).map((ip) => (
                        <Tag key={ip} dir="ltr">
                          {ip}
                        </Tag>
                      ))}
                      {(u.clientIps?.length ?? 0) > 3 && (
                        <Tag dir="ltr">+{(u.clientIps?.length ?? 0) - 3}</Tag>
                      )}
                    </Space>

                    {(u.devices?.length ?? 0) > 0 && (
                      <Space wrap size={6}>
                        <Text type="secondary" style={{ fontSize: 12 }}>
                          <MobileOutlined aria-hidden style={{ marginInlineEnd: 4 }} />
                          {t('pages.insight.userLookupDevices', { count: u.devices?.length ?? 0 })}:
                        </Text>
                        {(u.devices ?? []).map((dev, idx) => {
                          const label = [
                            dev.app,
                            dev.deviceModel,
                            [dev.deviceOs, dev.osVersion].filter(Boolean).join(' '),
                          ]
                            .filter(Boolean)
                            .join(' · ');
                          return (
                            <Tag
                              key={`${idx}-${dev.lastSeen}`}
                              color={dev.blocked ? 'red' : 'geekblue'}
                            >
                              <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                {label || t('pages.insight.unknownDevice')}
                              </span>
                            </Tag>
                          );
                        })}
                      </Space>
                    )}

                    {(u.inbounds?.length ?? 0) > 0 && (
                      <Table<UserLookupInbound>
                        size="small"
                        pagination={false}
                        rowKey={(r) => `${r.nodeId}:${r.inboundId}:${r.protocol}:${r.port}`}
                        dataSource={u.inbounds ?? []}
                        columns={[
                          {
                            title: t('pages.insight.colNodeInbound'),
                            key: 'inbound',
                            render: (_, r) => (
                              <Space size={6} wrap>
                                <Tag style={{ margin: 0 }}>{r.nodeName}</Tag>
                                <span style={{ fontWeight: 600 }}>
                                  {r.remark || `${r.protocol.toUpperCase()}:${r.port}`}
                                </span>
                                {r.remark && (
                                  <Text type="secondary" style={{ fontSize: 11.5 }} dir="ltr">
                                    ({r.protocol.toUpperCase()}:{r.port})
                                  </Text>
                                )}
                              </Space>
                            ),
                          },
                          {
                            title: t('pages.insight.sigHealthy'),
                            dataIndex: 'healthy',
                            width: 90,
                            render: (v: number) => <Tag color="green">{v}</Tag>,
                          },
                          {
                            title: t('pages.insight.userLookupIssues'),
                            dataIndex: 'issues',
                            width: 90,
                            render: (v: number) =>
                              v > 0 ? <Tag color="red">{v}</Tag> : <Text type="secondary">0</Text>,
                          },
                          {
                            title: t('pages.insight.userLookupTraffic'),
                            dataIndex: 'bytes',
                            width: 110,
                            render: (v: number) => <span dir="ltr">{formatBytes(v)}</span>,
                          },
                        ]}
                      />
                    )}

                    {(u.recentEvents?.length ?? 0) > 0 && (
                      <Table<UserLookupEvent>
                        size="small"
                        pagination={{ pageSize: 5, hideOnSinglePage: true }}
                        rowKey={(r, idx) => `${r.timestamp}-${r.clientIp}-${idx}`}
                        dataSource={u.recentEvents ?? []}
                        columns={[
                          {
                            title: t('pages.smartDns.colTime'),
                            dataIndex: 'timestamp',
                            width: 90,
                            render: (ts: number) =>
                              ts > 0 ? (
                                <span
                                  dir="ltr"
                                  style={{ fontSize: 11.5, opacity: 0.78, unicodeBidi: 'isolate' }}
                                >
                                  {new Date(ts * 1000).toLocaleTimeString(
                                    isFa ? 'fa-IR' : 'en-US',
                                    {
                                      hour: '2-digit',
                                      minute: '2-digit',
                                      second: '2-digit',
                                    },
                                  )}
                                </span>
                              ) : (
                                '—'
                              ),
                          },
                          {
                            title: t('pages.insight.colUserIp'),
                            key: 'ip',
                            render: (_, r) => (
                              <Space size={4} wrap>
                                <span dir="ltr">{r.clientIp}</span>
                                {r.province && (
                                  <Tag style={{ margin: 0 }}>
                                    {isFa ? (provFaMap.get(r.province) ?? r.province) : r.province}
                                  </Tag>
                                )}
                              </Space>
                            ),
                          },
                          {
                            title: t('pages.insight.colNodeInbound'),
                            key: 'path',
                            render: (_, r) => (
                              <span dir="ltr">
                                {r.nodeName || 'Local'} · {r.protocol.toUpperCase()}:{r.port}
                              </span>
                            ),
                          },
                          {
                            title: t('pages.insight.colSignal'),
                            dataIndex: 'signal',
                            render: (sig: string) => (
                              <Tag color={signalColor(sig)}>{signalLabel(sig, t)}</Tag>
                            ),
                          },
                          {
                            title: t('pages.insight.colDetail'),
                            dataIndex: 'detail',
                            ellipsis: true,
                          },
                        ]}
                      />
                    )}
                  </div>
                </Card>
              );
            })}
          </div>
        )}
      </div>
    </Modal>
  );
}
