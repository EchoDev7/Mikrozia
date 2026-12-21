import { useState } from 'react';
import {
  Alert,
  Button,
  Card,
  Col,
  Input,
  InputNumber,
  Row,
  Space,
  Switch,
  Tag,
  Typography,
  message,
} from 'antd';
import {
  CheckCircleOutlined,
  DownloadOutlined,
  LockOutlined,
  SafetyCertificateOutlined,
} from '@ant-design/icons';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { HttpUtil } from '@/utils';

const { Text } = Typography;

const postJson = <T = unknown,>(url: string, data: unknown = {}) =>
  HttpUtil.post<T>(url, data, { headers: { 'Content-Type': 'application/json' } });

interface TlsConfig {
  enabled: boolean;
  server_name: string;
  port_https: number;
  port_dns_over_tls: number;
  port_dns_over_quic: number;
  certificate_path: string;
  private_key_path: string;
  valid_cert?: boolean;
  valid_key?: boolean;
  valid_pair?: boolean;
  not_after?: string;
  dns_names?: string[] | null;
  warning_validation?: string;
  panelCertFile?: string;
  panelKeyFile?: string;
}

export default function SmartDnsEncryptionCard({ running }: { running: boolean }) {
  const { t, i18n } = useTranslation();
  const isFa = i18n.language.startsWith('fa');
  const queryClient = useQueryClient();
  const [messageApi, contextHolder] = message.useMessage();
  const [draft, setDraft] = useState<TlsConfig | null>(null);
  const [validationRes, setValidationRes] = useState<TlsConfig | null>(null);

  const tlsQuery = useQuery({
    queryKey: ['smart-dns-tls'],
    enabled: running,
    queryFn: async () => {
      const res = await HttpUtil.get<TlsConfig>('/panel/api/smart-dns/tls');
      return (
        res.obj ?? {
          enabled: false,
          server_name: '',
          port_https: 8443,
          port_dns_over_tls: 853,
          port_dns_over_quic: 853,
          certificate_path: '/root/cert/fullchain.pem',
          private_key_path: '/root/cert/privkey.pem',
        }
      );
    },
  });

  const validateTlsMut = useMutation({
    mutationFn: async (cfg: TlsConfig) => {
      const res = await postJson<TlsConfig>('/panel/api/smart-dns/tls/validate', cfg);
      if (!res.success || !res.obj) throw new Error(res.msg || 'Validation failed');
      return res.obj;
    },
    onSuccess: (res) => setValidationRes(res),
    onError: (err: Error) => messageApi.error(err.message),
  });

  const saveTlsMut = useMutation({
    mutationFn: async (cfg: TlsConfig) => {
      const res = await postJson('/panel/api/smart-dns/tls', cfg);
      if (!res.success) throw new Error(res.msg || 'Failed to update TLS settings');
    },
    onSuccess: () => {
      setDraft(null);
      setValidationRes(null);
      messageApi.success(t('pages.smartDns.actionSuccess'));
      void queryClient.invalidateQueries({ queryKey: ['smart-dns-tls'] });
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const cur = draft ?? tlsQuery.data;
  if (!cur) return null;

  const certInfo = validationRes ?? tlsQuery.data;
  const panelCert = tlsQuery.data?.panelCertFile ?? '';
  const panelKey = tlsQuery.data?.panelKeyFile ?? '';
  const hasPanelCert = Boolean(panelCert && panelKey);
  const host =
    cur.server_name?.trim() || (typeof window !== 'undefined' ? window.location.hostname : '');
  const basePath =
    typeof window !== 'undefined' ? window.location.pathname.replace(/\/panel\/.*$/, '') : '';

  const formatExpiry = (iso?: string) => {
    if (!iso || iso.startsWith('0001-')) return '';
    try {
      return new Date(iso).toLocaleDateString(isFa ? 'fa-IR' : 'en-US', {
        year: 'numeric',
        month: 'short',
        day: 'numeric',
      });
    } catch {
      return '';
    }
  };

  return (
    <>
      {contextHolder}
      <Card
        size="small"
        title={
          <Space>
            <LockOutlined aria-hidden />
            <span>{t('pages.smartDns.encryptionTitle')}</span>
          </Space>
        }
        extra={
          cur.enabled && host ? (
            <Space wrap>
              <Button
                size="small"
                icon={<DownloadOutlined aria-hidden />}
                href={`${basePath}/panel/api/smart-dns/apple-profile?type=doh&host=${encodeURIComponent(host)}`}
              >
                {t('pages.smartDns.downloadAppleDoh')}
              </Button>
              <Button
                size="small"
                icon={<DownloadOutlined aria-hidden />}
                href={`${basePath}/panel/api/smart-dns/apple-profile?type=dot&host=${encodeURIComponent(host)}`}
              >
                {t('pages.smartDns.downloadAppleDot')}
              </Button>
            </Space>
          ) : null
        }
      >
        <Space direction="vertical" style={{ width: '100%' }} size={12}>
          <Alert type="info" showIcon message={t('pages.smartDns.encryptionPortNote')} />
          <Space wrap>
            <Switch
              aria-label={t('pages.smartDns.enableEncryptionLabel')}
              disabled={!running}
              checked={cur.enabled}
              onChange={(checked) =>
                setDraft({
                  ...cur,
                  enabled: checked,
                  // Auto-switch away from 443 when enabling so Xray port 443 is never conflicted.
                  port_https: checked && cur.port_https === 443 ? 8443 : cur.port_https,
                  server_name:
                    checked && !cur.server_name && typeof window !== 'undefined'
                      ? window.location.hostname
                      : cur.server_name,
                })
              }
            />
            <Text strong>{t('pages.smartDns.enableEncryptionLabel')}</Text>
            {cur.enabled && hasPanelCert && (
              <Button
                size="small"
                icon={<SafetyCertificateOutlined aria-hidden />}
                onClick={() =>
                  setDraft({
                    ...cur,
                    certificate_path: panelCert,
                    private_key_path: panelKey,
                  })
                }
              >
                {t('pages.smartDns.usePanelCertBtn')}
              </Button>
            )}
          </Space>

          {cur.enabled && (
            <>
              <Row gutter={[12, 12]}>
                <Col xs={24} md={6}>
                  <div style={{ fontWeight: 600, marginBottom: 4 }}>
                    {t('pages.smartDns.tlsServerNameLabel')}
                  </div>
                  <Input
                    dir="ltr"
                    aria-label={t('pages.smartDns.tlsServerNameLabel')}
                    placeholder="dns.example.com"
                    value={cur.server_name}
                    onChange={(e) => setDraft({ ...cur, server_name: e.target.value })}
                  />
                </Col>
                <Col xs={24} md={6}>
                  <div style={{ fontWeight: 600, marginBottom: 4 }}>DoH Port (HTTPS)</div>
                  <InputNumber
                    min={0}
                    max={65535}
                    style={{ width: '100%' }}
                    aria-label="DoH Port"
                    value={cur.port_https}
                    onChange={(v) => setDraft({ ...cur, port_https: Number(v ?? 8443) })}
                  />
                </Col>
                <Col xs={24} md={6}>
                  <div style={{ fontWeight: 600, marginBottom: 4 }}>DoT Port (TLS)</div>
                  <InputNumber
                    min={0}
                    max={65535}
                    style={{ width: '100%' }}
                    aria-label="DoT Port"
                    value={cur.port_dns_over_tls}
                    onChange={(v) => setDraft({ ...cur, port_dns_over_tls: Number(v ?? 853) })}
                  />
                </Col>
                <Col xs={24} md={6}>
                  <div style={{ fontWeight: 600, marginBottom: 4 }}>DoQ Port (QUIC)</div>
                  <InputNumber
                    min={0}
                    max={65535}
                    style={{ width: '100%' }}
                    aria-label="DoQ Port"
                    value={cur.port_dns_over_quic}
                    onChange={(v) => setDraft({ ...cur, port_dns_over_quic: Number(v ?? 853) })}
                  />
                </Col>
                <Col xs={24} md={12}>
                  <div style={{ fontWeight: 600, marginBottom: 4 }}>
                    {t('pages.smartDns.tlsCertPathLabel')}
                  </div>
                  <Input
                    dir="ltr"
                    aria-label={t('pages.smartDns.tlsCertPathLabel')}
                    placeholder="/root/cert/fullchain.pem"
                    value={cur.certificate_path}
                    onChange={(e) => setDraft({ ...cur, certificate_path: e.target.value })}
                  />
                </Col>
                <Col xs={24} md={12}>
                  <div style={{ fontWeight: 600, marginBottom: 4 }}>
                    {t('pages.smartDns.tlsKeyPathLabel')}
                  </div>
                  <Input
                    dir="ltr"
                    aria-label={t('pages.smartDns.tlsKeyPathLabel')}
                    placeholder="/root/cert/privkey.pem"
                    value={cur.private_key_path}
                    onChange={(e) => setDraft({ ...cur, private_key_path: e.target.value })}
                  />
                </Col>
              </Row>

              {certInfo && (certInfo.valid_cert || certInfo.warning_validation) && (
                <Space wrap size={6}>
                  <Tag
                    color={certInfo.valid_pair ? 'green' : 'red'}
                    icon={certInfo.valid_pair ? <CheckCircleOutlined aria-hidden /> : undefined}
                  >
                    {certInfo.valid_pair
                      ? t('pages.smartDns.tlsCertValid')
                      : t('pages.smartDns.tlsCertInvalid')}
                  </Tag>
                  {formatExpiry(certInfo.not_after) && (
                    <Tag color="blue">
                      {t('pages.smartDns.tlsCertExpiry')}: {formatExpiry(certInfo.not_after)}
                    </Tag>
                  )}
                  {(certInfo.dns_names ?? []).slice(0, 3).map((d) => (
                    <Tag key={d}>
                      <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                        {d}
                      </span>
                    </Tag>
                  ))}
                  {certInfo.warning_validation && (
                    <Tag color="orange">{certInfo.warning_validation}</Tag>
                  )}
                </Space>
              )}
            </>
          )}

          <Space wrap>
            {cur.enabled && (
              <Button
                disabled={!running}
                loading={validateTlsMut.isPending}
                onClick={() => validateTlsMut.mutate(cur)}
              >
                {t('pages.smartDns.validateTlsBtn')}
              </Button>
            )}
            <Button
              type="primary"
              disabled={!running || !draft}
              loading={saveTlsMut.isPending}
              onClick={() => draft && saveTlsMut.mutate(draft)}
            >
              {t('pages.smartDns.saveEncryptionBtn')}
            </Button>
          </Space>
        </Space>
      </Card>
    </>
  );
}
