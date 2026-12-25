import { useState } from 'react';
import {
  Alert,
  Button,
  Card,
  Col,
  Input,
  InputNumber,
  Row,
  Select,
  Space,
  Switch,
  Tag,
  Typography,
  message,
} from 'antd';
import {
  ApiOutlined,
  CheckCircleOutlined,
  CopyOutlined,
  PlayCircleOutlined,
  SafetyCertificateOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import { useMutation } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { HttpUtil } from '@/utils';

const { Text } = Typography;

export interface SniProxyConflict {
  inboundId: number;
  tag: string;
  protocol: string;
  port: number;
}

export interface SniProxyStatus {
  enabled: boolean;
  running: boolean;
  requestedMode: 'auto' | 'direct' | 'shared_443';
  effectiveMode: 'direct' | 'shared_443' | 'stopped';
  httpListen?: string;
  httpsListen?: string;
  fallbackAddr?: string;
  conflictInbound?: SniProxyConflict | null;
  allowedDomainsCount: number;
  allowedClientsCount: number;
  activeConns: number;
  totalProxied: number;
  totalFallback: number;
  totalRejectedClient: number;
  totalRejectedDomain: number;
  totalErrors: number;
  lastError?: string;
}

interface SniProxyTestResult {
  domain: string;
  rewriteMatched: boolean;
  rewriteAnswer?: string;
  resolvedIp?: string;
  dnsLatencyMs: number;
  upstreamOk: boolean;
  tcpLatencyMs: number;
  error?: string;
}

export interface SniProxySettingsPatch {
  sniProxyEnabled: boolean;
  sniProxyMode: 'auto' | 'direct' | 'shared_443';
  sniProxyHttpPort: number;
  sniProxyHttpsPort: number;
  sniProxyFallbackAddr: string;
  sniProxyPublicIp: string;
}

interface Props {
  smartDnsRunning: boolean;
  containerIp?: string;
  dnsPort: number;
  settings: SniProxySettingsPatch;
  sniProxy?: SniProxyStatus | null;
  saving: boolean;
  onSave: (patch: SniProxySettingsPatch) => void;
}

export default function SmartDnsSniProxyCard({
  smartDnsRunning,
  containerIp,
  dnsPort,
  settings,
  sniProxy,
  saving,
  onSave,
}: Props) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [draft, setDraft] = useState<SniProxySettingsPatch | null>(null);
  const [testDomain, setTestDomain] = useState('store.playstation.com');
  const [testResult, setTestResult] = useState<SniProxyTestResult | null>(null);

  const cur = draft ?? settings;
  const conflict = sniProxy?.conflictInbound ?? null;
  const effectiveIsShared =
    cur.sniProxyMode === 'shared_443' || (cur.sniProxyMode === 'auto' && Boolean(conflict));
  const targetIp = containerIp || '172.16.10.2';
  const httpsToPort = effectiveIsShared && conflict ? 4443 : cur.sniProxyHttpsPort || 443;

  const routerOsSnippet = [
    `/ip/firewall/nat add chain=dstnat protocol=udp dst-port=53 action=dst-nat to-addresses=${targetIp} to-ports=${dnsPort} comment="mikrozia-console-dns"`,
    cur.sniProxyHttpPort > 0
      ? `/ip/firewall/nat add chain=dstnat protocol=tcp dst-port=80 action=dst-nat to-addresses=${targetIp} to-ports=${cur.sniProxyHttpPort} comment="mikrozia-sni-http"`
      : '',
    effectiveIsShared && conflict
      ? `/ip/firewall/nat add place-before=0 chain=dstnat protocol=tcp dst-port=${cur.sniProxyHttpsPort || 443} action=dst-nat to-addresses=${targetIp} to-ports=${httpsToPort} comment="mikrozia-sni-https-demux"`
      : `/ip/firewall/nat add chain=dstnat protocol=tcp dst-port=${cur.sniProxyHttpsPort || 443} action=dst-nat to-addresses=${targetIp} to-ports=${httpsToPort} comment="mikrozia-sni-https"`,
  ]
    .filter(Boolean)
    .join('\n');

  const testMut = useMutation({
    mutationFn: async (domain: string) => {
      const res = await HttpUtil.post<SniProxyTestResult>(
        '/panel/api/smart-dns/sni-proxy/test',
        { domain },
        { headers: { 'Content-Type': 'application/json' } },
      );
      if (!res.success || !res.obj) throw new Error(res.msg || 'Test failed');
      return res.obj;
    },
    onSuccess: (res) => setTestResult(res),
    onError: (err: Error) => messageApi.error(err.message),
  });

  const updateField = <K extends keyof SniProxySettingsPatch>(
    key: K,
    value: SniProxySettingsPatch[K],
  ) => {
    setDraft({ ...cur, [key]: value });
  };

  const handleCopySnippet = async () => {
    try {
      await navigator.clipboard.writeText(routerOsSnippet);
      messageApi.success(t('pages.smartDns.copied'));
    } catch {
      messageApi.error(t('pages.smartDns.copyFailed'));
    }
  };

  return (
    <Card
      size="small"
      title={
        <Space wrap>
          <ThunderboltOutlined aria-hidden />
          <span>{t('pages.smartDns.sniProxyTitle')}</span>
          {sniProxy?.running ? (
            <Tag color="success" icon={<CheckCircleOutlined aria-hidden />}>
              {sniProxy.effectiveMode === 'shared_443'
                ? t('pages.smartDns.sniProxyRunningShared')
                : t('pages.smartDns.sniProxyRunningDirect')}
            </Tag>
          ) : (
            <Tag>{t('pages.smartDns.sniProxyStopped')}</Tag>
          )}
        </Space>
      }
      extra={
        <Space>
          <Switch
            aria-label={t('pages.smartDns.sniProxyTitle')}
            checked={cur.sniProxyEnabled}
            disabled={!smartDnsRunning}
            onChange={(checked) => {
              const next = { ...cur, sniProxyEnabled: checked };
              setDraft(null);
              onSave(next);
            }}
          />
        </Space>
      }
    >
      {contextHolder}
      <Space direction="vertical" style={{ width: '100%' }} size={12}>
        <Text type="secondary" style={{ fontSize: 12 }}>
          {t('pages.smartDns.sniProxyDesc')}
        </Text>

        {sniProxy?.lastError && <Alert type="error" showIcon message={sniProxy.lastError} />}

        {conflict ? (
          <Alert
            type="info"
            showIcon
            icon={<ApiOutlined aria-hidden />}
            message={t('pages.smartDns.sniProxyConflictTitle', {
              tag: conflict.tag || `#${conflict.inboundId}`,
              port: conflict.port,
            })}
            description={t('pages.smartDns.sniProxyConflictDesc')}
          />
        ) : (
          <Alert
            type="success"
            showIcon
            icon={<SafetyCertificateOutlined aria-hidden />}
            message={t('pages.smartDns.sniProxyDirectReadyTitle')}
            description={t('pages.smartDns.sniProxyDirectReadyDesc')}
          />
        )}

        <Row gutter={[12, 12]}>
          <Col xs={24} md={8}>
            <Text strong style={{ display: 'block', marginBottom: 4, fontSize: 12 }}>
              {t('pages.smartDns.sniProxyModeLabel')}
            </Text>
            <Select
              aria-label={t('pages.smartDns.sniProxyModeLabel')}
              style={{ width: '100%' }}
              value={cur.sniProxyMode}
              onChange={(v) => updateField('sniProxyMode', v)}
              options={[
                { value: 'auto', label: t('pages.smartDns.sniProxyModeAuto') },
                { value: 'direct', label: t('pages.smartDns.sniProxyModeDirect') },
                { value: 'shared_443', label: t('pages.smartDns.sniProxyModeShared') },
              ]}
            />
          </Col>
          <Col xs={12} md={4}>
            <Text strong style={{ display: 'block', marginBottom: 4, fontSize: 12 }}>
              {t('pages.smartDns.sniProxyHttpsPortLabel')}
            </Text>
            <InputNumber
              aria-label={t('pages.smartDns.sniProxyHttpsPortLabel')}
              dir="ltr"
              min={1}
              max={65535}
              style={{ width: '100%' }}
              value={cur.sniProxyHttpsPort}
              onChange={(v) => updateField('sniProxyHttpsPort', Number(v || 443))}
            />
          </Col>
          <Col xs={12} md={4}>
            <Text strong style={{ display: 'block', marginBottom: 4, fontSize: 12 }}>
              {t('pages.smartDns.sniProxyHttpPortLabel')}
            </Text>
            <InputNumber
              aria-label={t('pages.smartDns.sniProxyHttpPortLabel')}
              dir="ltr"
              min={0}
              max={65535}
              style={{ width: '100%' }}
              value={cur.sniProxyHttpPort}
              onChange={(v) => updateField('sniProxyHttpPort', Number(v ?? 80))}
            />
          </Col>
          <Col xs={24} md={8}>
            <Text strong style={{ display: 'block', marginBottom: 4, fontSize: 12 }}>
              {t('pages.smartDns.sniProxyPublicIpLabel')}
            </Text>
            <Input
              aria-label={t('pages.smartDns.sniProxyPublicIpLabel')}
              dir="ltr"
              placeholder="13.49.5.18"
              value={cur.sniProxyPublicIp}
              onChange={(e) => updateField('sniProxyPublicIp', e.target.value)}
            />
          </Col>
          {effectiveIsShared && (
            <Col xs={24} md={12}>
              <Text strong style={{ display: 'block', marginBottom: 4, fontSize: 12 }}>
                {t('pages.smartDns.sniProxyFallbackLabel')}
              </Text>
              <Input
                aria-label={t('pages.smartDns.sniProxyFallbackLabel')}
                dir="ltr"
                placeholder={`127.0.0.1:${conflict?.port || 443}`}
                value={cur.sniProxyFallbackAddr}
                onChange={(e) => updateField('sniProxyFallbackAddr', e.target.value)}
              />
            </Col>
          )}
        </Row>

        <Space wrap>
          <Button
            type="primary"
            size="small"
            loading={saving}
            disabled={!smartDnsRunning}
            onClick={() => {
              const next = { ...cur };
              setDraft(null);
              onSave(next);
            }}
          >
            {t('pages.smartDns.saveSniProxyBtn')}
          </Button>
          {sniProxy?.running && (
            <>
              <Tag color="blue" dir="ltr">
                HTTPS: {sniProxy.httpsListen}
              </Tag>
              {sniProxy.httpListen && (
                <Tag color="cyan" dir="ltr">
                  HTTP: {sniProxy.httpListen}
                </Tag>
              )}
              <Tag>
                {t('pages.smartDns.sniProxyDomainsStat', { count: sniProxy.allowedDomainsCount })}
              </Tag>
              <Tag>{t('pages.smartDns.sniProxyProxiedStat', { count: sniProxy.totalProxied })}</Tag>
              {sniProxy.effectiveMode === 'shared_443' && (
                <Tag>
                  {t('pages.smartDns.sniProxyFallbackStat', { count: sniProxy.totalFallback })}
                </Tag>
              )}
              {(sniProxy.totalRejectedClient > 0 || sniProxy.totalRejectedDomain > 0) && (
                <Tag color="warning">
                  {t('pages.smartDns.sniProxyRejectedStat', {
                    count: sniProxy.totalRejectedClient + sniProxy.totalRejectedDomain,
                  })}
                </Tag>
              )}
            </>
          )}
        </Space>

        <Card size="small" type="inner" title={t('pages.smartDns.sniProxyTestTitle')}>
          <Space direction="vertical" style={{ width: '100%' }} size={8}>
            <Space.Compact style={{ width: '100%', maxWidth: 460 }}>
              <Input
                aria-label={t('pages.smartDns.sniProxyTestTitle')}
                dir="ltr"
                value={testDomain}
                placeholder="store.playstation.com"
                onChange={(e) => setTestDomain(e.target.value)}
                onPressEnter={() => {
                  if (testDomain.trim()) testMut.mutate(testDomain.trim());
                }}
              />
              <Button
                icon={<PlayCircleOutlined aria-hidden />}
                loading={testMut.isPending}
                disabled={!smartDnsRunning || !testDomain.trim()}
                onClick={() => testMut.mutate(testDomain.trim())}
              >
                {t('pages.smartDns.sniProxyTestBtn')}
              </Button>
            </Space.Compact>

            {testResult && (
              <Space wrap size={6}>
                <Tag color={testResult.rewriteMatched ? 'success' : 'warning'}>
                  {testResult.rewriteMatched
                    ? t('pages.smartDns.sniProxyTestRewriteOk', {
                        ip: testResult.rewriteAnswer || 'matched',
                      })
                    : t('pages.smartDns.sniProxyTestRewriteMissing')}
                </Tag>
                {testResult.resolvedIp && (
                  <Tag dir="ltr">
                    DNS: {testResult.resolvedIp} ({testResult.dnsLatencyMs} ms)
                  </Tag>
                )}
                <Tag color={testResult.upstreamOk ? 'success' : 'error'}>
                  {testResult.upstreamOk
                    ? t('pages.smartDns.sniProxyTestUpstreamOk', { ms: testResult.tcpLatencyMs })
                    : testResult.error || t('pages.smartDns.sniProxyTestUpstreamFail')}
                </Tag>
              </Space>
            )}
          </Space>
        </Card>

        <Card
          size="small"
          type="inner"
          title={t('pages.smartDns.sniProxyRouterosNatTitle')}
          extra={
            <Button
              size="small"
              icon={<CopyOutlined aria-hidden />}
              onClick={() => void handleCopySnippet()}
            >
              {t('pages.smartDns.copyBtn')}
            </Button>
          }
        >
          <pre
            dir="ltr"
            style={{
              margin: 0,
              fontSize: 11,
              textAlign: 'left',
              whiteSpace: 'pre-wrap',
              wordBreak: 'break-all',
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace',
            }}
          >
            {routerOsSnippet}
          </pre>
        </Card>
      </Space>
    </Card>
  );
}
