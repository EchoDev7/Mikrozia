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
  Typography,
  message,
} from 'antd';
import { DownloadOutlined, LockOutlined } from '@ant-design/icons';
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
}

export default function SmartDnsEncryptionCard({ running }: { running: boolean }) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [messageApi, contextHolder] = message.useMessage();
  const [draft, setDraft] = useState<TlsConfig | null>(null);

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

  const saveTlsMut = useMutation({
    mutationFn: async (cfg: TlsConfig) => {
      const res = await postJson('/panel/api/smart-dns/tls', cfg);
      if (!res.success) throw new Error(res.msg || 'Failed to update TLS settings');
    },
    onSuccess: () => {
      setDraft(null);
      messageApi.success(t('pages.smartDns.actionSuccess'));
      void queryClient.invalidateQueries({ queryKey: ['smart-dns-tls'] });
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const cur = draft ?? tlsQuery.data;
  if (!cur) return null;

  const host =
    cur.server_name?.trim() || (typeof window !== 'undefined' ? window.location.hostname : '');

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
                href={`/panel/api/smart-dns/apple-profile?type=doh&host=${encodeURIComponent(host)}`}
              >
                {t('pages.smartDns.downloadAppleDoh')}
              </Button>
              <Button
                size="small"
                icon={<DownloadOutlined aria-hidden />}
                href={`/panel/api/smart-dns/apple-profile?type=dot&host=${encodeURIComponent(host)}`}
              >
                {t('pages.smartDns.downloadAppleDot')}
              </Button>
            </Space>
          ) : null
        }
      >
        <Space direction="vertical" style={{ width: '100%' }} size={12}>
          <Alert type="info" showIcon message={t('pages.smartDns.encryptionPortNote')} />
          <Space>
            <Switch
              aria-label={t('pages.smartDns.enableEncryptionLabel')}
              disabled={!running}
              checked={cur.enabled}
              onChange={(checked) => setDraft({ ...cur, enabled: checked })}
            />
            <Text strong>{t('pages.smartDns.enableEncryptionLabel')}</Text>
          </Space>

          {cur.enabled && (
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
          )}

          <div>
            <Button
              type="primary"
              disabled={!running || !draft}
              loading={saveTlsMut.isPending}
              onClick={() => draft && saveTlsMut.mutate(draft)}
            >
              {t('pages.smartDns.saveEncryptionBtn')}
            </Button>
          </div>
        </Space>
      </Card>
    </>
  );
}
