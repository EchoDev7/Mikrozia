import { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router';
import { Alert, Button, Input, Space, Tag, Typography } from 'antd';
import {
  CheckCircleOutlined,
  ClearOutlined,
  CopyOutlined,
  LinkOutlined,
  ReloadOutlined,
  SafetyCertificateOutlined,
} from '@ant-design/icons';

import { SettingListItem } from '@/components/ui';
import type { AllSetting } from '@/models/setting';
import { HttpUtil } from '@/utils';

interface ACMEDomainSummary {
  domain: string;
  mode: string;
  expiry: string;
  installed: boolean;
  certPath: string;
  keyPath: string;
}

interface ACMEStatusSummary {
  webCertFile: string;
  webKeyFile: string;
  subCertFile: string;
  subKeyFile: string;
  domains: ACMEDomainSummary[];
}

interface SubscriptionCertificatesPaneProps {
  allSetting: AllSetting;
  updateSetting: (patch: Partial<AllSetting>) => void;
}

export default function SubscriptionCertificatesPane({
  allSetting,
  updateSetting,
}: SubscriptionCertificatesPaneProps) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [acmeStatus, setAcmeStatus] = useState<ACMEStatusSummary | null>(null);
  const [loadingAcme, setLoadingAcme] = useState(false);

  const loadAcmeStatus = useCallback(async () => {
    setLoadingAcme(true);
    try {
      const res = await HttpUtil.get<ACMEStatusSummary>(
        '/panel/api/setting/acmeStatus',
        undefined,
        { silent: true },
      );
      if (res?.success && res.obj) {
        setAcmeStatus(res.obj);
      }
    } finally {
      setLoadingAcme(false);
    }
  }, []);

  useEffect(() => {
    let active = true;
    void HttpUtil.get<ACMEStatusSummary>('/panel/api/setting/acmeStatus', undefined, {
      silent: true,
    }).then((res) => {
      if (active && res?.success && res.obj) {
        setAcmeStatus(res.obj);
      }
    });
    return () => {
      active = false;
    };
  }, []);

  const subCert = (allSetting.subCertFile ?? '').trim();
  const subKey = (allSetting.subKeyFile ?? '').trim();
  const webCert = (allSetting.webCertFile ?? '').trim();
  const webKey = (allSetting.webKeyFile ?? '').trim();

  const hasSubCert = Boolean(subCert);
  const hasSubKey = Boolean(subKey);
  const isHttpsActive = hasSubCert && hasSubKey;
  const isMismatch = hasSubCert !== hasSubKey;
  const canCopyPanelCert = Boolean(webCert && webKey) && (webCert !== subCert || webKey !== subKey);
  const matchedDomain = (acmeStatus?.domains ?? []).find(
    (d) => d.certPath === subCert && d.keyPath === subKey,
  );

  const alertType = isMismatch ? 'warning' : isHttpsActive ? 'success' : 'info';
  const alertTitle = isMismatch
    ? t('pages.settings.subCertStatusMismatchTitle')
    : isHttpsActive
      ? t('pages.settings.subCertStatusHttpsTitle')
      : t('pages.settings.subCertStatusHttpTitle');
  const alertDesc = isMismatch
    ? t('pages.settings.subCertStatusMismatchDesc')
    : isHttpsActive
      ? matchedDomain
        ? t('pages.settings.subCertStatusHttpsMatchedDesc', {
            domain: matchedDomain.domain,
            expiry: matchedDomain.expiry || '—',
          })
        : t('pages.settings.subCertStatusHttpsDesc')
      : t('pages.settings.subCertStatusHttpDesc');

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
      <Alert
        type={alertType}
        showIcon
        title={alertTitle}
        description={
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            <span>{alertDesc}</span>
            <Space wrap size={8}>
              <Button
                size="small"
                type="primary"
                ghost
                icon={<SafetyCertificateOutlined aria-hidden />}
                onClick={() => navigate('/settings?sub=certs#general')}
              >
                {t('pages.settings.subCertOpenAcmeBtn')}
              </Button>
              {canCopyPanelCert && (
                <Button
                  size="small"
                  icon={<CopyOutlined aria-hidden />}
                  onClick={() =>
                    updateSetting({
                      subCertFile: webCert,
                      subKeyFile: webKey,
                    })
                  }
                >
                  {t('pages.settings.subCertUsePanelBtn')}
                </Button>
              )}
              {(hasSubCert || hasSubKey) && (
                <Button
                  size="small"
                  icon={<ClearOutlined aria-hidden />}
                  onClick={() =>
                    updateSetting({
                      subCertFile: '',
                      subKeyFile: '',
                    })
                  }
                >
                  {t('pages.settings.subCertClearBtn')}
                </Button>
              )}
            </Space>
          </div>
        }
      />

      {acmeStatus && acmeStatus.domains.length > 0 && (
        <div
          style={{
            padding: '10px 14px',
            borderRadius: 10,
            border: '1px solid var(--ant-color-border-secondary, rgba(128,128,128,0.22))',
            background: 'var(--color-bg-subtle, rgba(128,128,128,0.05))',
            display: 'flex',
            flexDirection: 'column',
            gap: 8,
          }}
        >
          <div
            style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 8,
            }}
          >
            <Typography.Text strong style={{ fontSize: 13 }}>
              {t('pages.settings.subCertAcmeListTitle')}
            </Typography.Text>
            <Button
              size="small"
              type="text"
              aria-label={t('refresh')}
              icon={<ReloadOutlined aria-hidden />}
              loading={loadingAcme}
              onClick={() => void loadAcmeStatus()}
            />
          </div>
          {acmeStatus.domains.map((item) => {
            const isSelected = item.certPath === subCert && item.keyPath === subKey;
            return (
              <div
                key={item.domain}
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 8,
                  flexWrap: 'wrap',
                  padding: '8px 10px',
                  borderRadius: 8,
                  background: 'var(--ant-color-bg-container, rgba(128,128,128,0.06))',
                  border: isSelected
                    ? '1px solid var(--ant-color-success, #10b981)'
                    : '1px solid var(--ant-color-border-secondary, rgba(128,128,128,0.18))',
                }}
              >
                <Space wrap size={6}>
                  <Typography.Text strong dir="ltr" style={{ fontFamily: 'monospace' }}>
                    {item.domain}
                  </Typography.Text>
                  <Tag>{(item.mode || 'acme').toUpperCase()}</Tag>
                  {item.expiry && (
                    <Typography.Text type="secondary" style={{ fontSize: 12 }} dir="ltr">
                      {item.expiry}
                    </Typography.Text>
                  )}
                </Space>
                {isSelected ? (
                  <Tag color="success" icon={<CheckCircleOutlined aria-hidden />}>
                    {t('pages.settings.subCertActiveBadge')}
                  </Tag>
                ) : (
                  <Button
                    size="small"
                    type="primary"
                    ghost
                    icon={<LinkOutlined aria-hidden />}
                    onClick={() =>
                      updateSetting({
                        subCertFile: item.certPath,
                        subKeyFile: item.keyPath,
                      })
                    }
                  >
                    {t('pages.settings.subCertApplyBtn')}
                  </Button>
                )}
              </div>
            );
          })}
        </div>
      )}

      <SettingListItem
        paddings="small"
        title={t('pages.settings.subCertPath')}
        description={t('pages.settings.subCertPathDesc')}
      >
        <Input
          aria-label={t('pages.settings.subCertPath')}
          dir="ltr"
          style={{ direction: 'ltr', textAlign: 'left', fontFamily: 'monospace' }}
          placeholder="/root/cert/example.com/fullchain.pem"
          value={allSetting.subCertFile}
          onChange={(e) => updateSetting({ subCertFile: e.target.value })}
        />
      </SettingListItem>
      <SettingListItem
        paddings="small"
        title={t('pages.settings.subKeyPath')}
        description={t('pages.settings.subKeyPathDesc')}
      >
        <Input
          aria-label={t('pages.settings.subKeyPath')}
          dir="ltr"
          style={{ direction: 'ltr', textAlign: 'left', fontFamily: 'monospace' }}
          placeholder="/root/cert/example.com/privkey.pem"
          value={allSetting.subKeyFile}
          onChange={(e) => updateSetting({ subKeyFile: e.target.value })}
        />
      </SettingListItem>
    </div>
  );
}
