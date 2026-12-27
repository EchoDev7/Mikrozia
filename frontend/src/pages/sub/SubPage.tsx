import { useCallback, useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Alert, Button, Card, ConfigProvider, Layout, Tabs, message } from 'antd';
import type { TabsProps } from 'antd';
import {
  AppstoreOutlined,
  ClockCircleOutlined,
  CustomerServiceOutlined,
  LinkOutlined,
  ThunderboltOutlined,
  UnorderedListOutlined,
} from '@ant-design/icons';

import { ClipboardManager, LanguageManager } from '@/utils';
import { setMessageInstance } from '@/utils/messageBus';
import { useTheme } from '@/hooks/useTheme';
import SubAppsTab from './SubAppsTab';
import SubConfigsTab from './SubConfigsTab';
import SubHeader from './SubHeader';
import SubHero from './SubHero';
import SubLinksTab from './SubLinksTab';
import { buildSubApps, daysUntil, detectPlatform, resolveSubStatus } from './subPageModel';
import './SubPage.css';

const subData = window.__SUB_PAGE_DATA__ || {};

const sId = subData.sId || '';
const subUrl = subData.subUrl || '';
const subJsonUrl = subData.subJsonUrl || '';
const subClashUrl = subData.subClashUrl || '';
const subFormat = subData.subFormat || 'raw';
const subTitle = subData.subTitle || '';
const subSupportUrl = subData.subSupportUrl || '';
const updateHours = Number(subData.subUpdates || 0);
const announce = subData.announce || '';
const links: string[] = Array.isArray(subData.links) ? subData.links : [];
const linkEmails: string[] = Array.isArray(subData.emails) ? subData.emails : [];
const totalByte = Number(subData.totalByte || 0);
const usedByte =
  Number(subData.usedByte || 0) ||
  Number(subData.downloadByte || 0) + Number(subData.uploadByte || 0);
const expireMs = Number(subData.expire || 0) * 1000;
const clientEmail = [...new Set(linkEmails.filter(Boolean))].join(', ');
const loadedAt = Date.now();

const heroData = {
  status: resolveSubStatus({ enabled: !!subData.enabled, usedByte, totalByte, expireMs }, loadedAt),
  daysLeft: daysUntil(expireMs, loadedAt),
  usedByte,
  totalByte,
  expireMs,
  lastOnlineMs: Number(subData.lastOnline || 0),
  download: subData.download || '0',
  upload: subData.upload || '0',
  used: subData.used || '0',
  total: subData.total || '∞',
  remained: subData.remained || '',
  datepicker: subData.datepicker || 'gregorian',
};

const apps = buildSubApps({ subUrl, sId, subTitle });
const initialPlatform = detectPlatform(navigator.userAgent);
const RTL_LANGUAGES = new Set(['fa-IR']);
const SAFE_SUPPORT_SCHEMES = new Set(['http:', 'https:', 'mailto:', 'tg:']);
const safeSupportUrl = (() => {
  const raw = (subSupportUrl ?? '').trim();
  if (!raw) return '';
  try {
    const parsed = new URL(raw);
    return SAFE_SUPPORT_SCHEMES.has(parsed.protocol.toLowerCase()) ? raw : '';
  } catch {
    return '';
  }
})();

export default function SubPage() {
  const { t } = useTranslation();
  const { isDark, isUltra, antdThemeConfig } = useTheme();
  const [messageApi, messageContextHolder] = message.useMessage();
  useEffect(() => {
    setMessageInstance(messageApi);
  }, [messageApi]);
  const [lang, setLang] = useState<string>(() => LanguageManager.getLanguage('subscription'));
  const [feedbackBusy, setFeedbackBusy] = useState(false);
  const [feedbackResult, setFeedbackResult] = useState<{
    isp: string;
    bestRemark: string;
  } | null>(null);
  const [pingBusy, setPingBusy] = useState(false);
  const [pingMs, setPingMs] = useState<number | null>(null);

  const runLivePing = useCallback(async () => {
    if (!subUrl || pingBusy) return;
    setPingBusy(true);
    try {
      const probeUrl = `${subUrl.replace(/\/+$/, '')}/probe`;
      const samples: number[] = [];
      for (let i = 0; i < 3; i++) {
        const t0 = performance.now();
        try {
          const resp = await fetch(probeUrl, { method: 'HEAD', cache: 'no-store' });
          if (resp.ok || resp.status === 204) {
            samples.push(performance.now() - t0);
          }
        } catch {
          // ignore individual probe failure
        }
      }
      if (samples.length > 0) {
        samples.sort((a, b) => a - b);
        setPingMs(Math.round(samples[Math.floor(samples.length / 2)]));
      } else {
        messageApi.warning(t('subscription.pingFailed'));
      }
    } finally {
      setPingBusy(false);
    }
  }, [pingBusy, messageApi, t]);

  const reportConnectionIssue = useCallback(async () => {
    if (!subUrl || feedbackBusy) return;
    setFeedbackBusy(true);
    try {
      const endpoint = `${subUrl.replace(/\/$/, '')}/feedback`;
      const resp = await fetch(endpoint, { method: 'POST' });
      const data = (await resp.json()) as {
        success?: boolean;
        obj?: { detectedIsp?: string; detectedIspFa?: string; bestRemark?: string };
      };
      if (data?.success && data.obj) {
        const isFa = lang.startsWith('fa');
        const ispName = (isFa && data.obj.detectedIspFa) || data.obj.detectedIsp || '';
        setFeedbackResult({
          isp: ispName,
          bestRemark: data.obj.bestRemark || '',
        });
        messageApi.success(t('subscription.feedbackThanks'));
      }
    } catch {
      messageApi.error(t('somethingWentWrong'));
    } finally {
      setFeedbackBusy(false);
    }
  }, [feedbackBusy, lang, messageApi, t]);

  const onLangChange = useCallback((next: string) => {
    setLang(next);
    LanguageManager.setLanguage(next, 'subscription');
  }, []);

  const copy = useCallback(
    async (value: string, toast?: string) => {
      if (!value) return;
      const ok = await ClipboardManager.copyText(value);
      if (ok) messageApi.success(toast ?? t('copied'));
    },
    [t, messageApi],
  );

  const open = useCallback((url: string) => {
    if (url) window.open(url, '_blank');
  }, []);

  const tabs = useMemo(() => {
    const items: NonNullable<TabsProps['items']> = [];
    if (subUrl || subJsonUrl || subClashUrl) {
      items.push({
        key: 'subscription',
        icon: <LinkOutlined aria-hidden />,
        label: t('subscription.tabLinks'),
        children: (
          <SubLinksTab
            subUrl={subUrl}
            subJsonUrl={subJsonUrl}
            subClashUrl={subClashUrl}
            format={subFormat}
            onCopy={copy}
          />
        ),
      });
    }
    if (subUrl) {
      items.push({
        key: 'apps',
        icon: <AppstoreOutlined aria-hidden />,
        label: t('subscription.tabApps'),
        children: <SubAppsTab apps={apps} initialPlatform={initialPlatform} onOpen={open} />,
      });
    }
    if (links.length > 0) {
      items.push({
        key: 'configs',
        icon: <UnorderedListOutlined aria-hidden />,
        label: (
          <>
            {t('subscription.tabConfigs')}
            <span className="sub-tab-count">{links.length}</span>
          </>
        ),
        children: <SubConfigsTab links={links} onCopy={copy} />,
      });
    }
    return items;
  }, [t, copy, open]);

  const direction = RTL_LANGUAGES.has(lang) ? 'rtl' : 'ltr';
  const pageClass = ['subscription-page', isDark && 'is-dark', isUltra && 'is-ultra']
    .filter(Boolean)
    .join(' ');

  return (
    <ConfigProvider theme={antdThemeConfig} direction={direction}>
      {messageContextHolder}
      <Layout className={pageClass} dir={direction}>
        <Layout.Content className="sub-content">
          <Card className="sub-card">
            <SubHeader
              title={subTitle}
              sId={sId}
              email={clientEmail}
              lang={lang}
              onLangChange={onLangChange}
            />
            {announce && <Alert type="info" showIcon title={announce} className="sub-announce" />}
            <SubHero {...heroData} lang={lang} />
            {subUrl && (
              <div
                style={{ margin: '10px 0 4px', display: 'flex', flexDirection: 'column', gap: 8 }}
              >
                <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                  <Button
                    size="small"
                    icon={<ThunderboltOutlined aria-hidden />}
                    loading={feedbackBusy}
                    onClick={() => void reportConnectionIssue()}
                    style={{ flex: 1 }}
                  >
                    {t('subscription.reportConnectionBtn')}
                  </Button>
                  <Button size="small" loading={pingBusy} onClick={() => void runLivePing()}>
                    {pingMs != null ? `📶 ${pingMs} ms` : t('subscription.pingTestBtn')}
                  </Button>
                </div>
                {feedbackResult && (
                  <Alert
                    type="info"
                    showIcon
                    closable
                    onClose={() => setFeedbackResult(null)}
                    title={
                      feedbackResult.bestRemark
                        ? t('subscription.feedbackBestConfig', {
                            isp: feedbackResult.isp || 'ISP',
                            config: feedbackResult.bestRemark,
                          })
                        : t('subscription.feedbackThanks')
                    }
                    action={
                      links[0] ? (
                        <Button size="small" type="primary" onClick={() => void copy(links[0])}>
                          {t('copy')}
                        </Button>
                      ) : undefined
                    }
                  />
                )}
              </div>
            )}
            {tabs.length > 0 && <Tabs className="sub-tabs" tabBarGutter={24} items={tabs} />}
            {(updateHours > 0 || safeSupportUrl) && (
              <footer className="sub-footer">
                {updateHours > 0 && (
                  <span>
                    <ClockCircleOutlined aria-hidden />
                    {t('subscription.updateInterval', { hours: updateHours })}
                  </span>
                )}
                {safeSupportUrl && (
                  <a href={safeSupportUrl} target="_blank" rel="noopener noreferrer">
                    <CustomerServiceOutlined aria-hidden />
                    {t('subscription.support')}
                  </a>
                )}
              </footer>
            )}
          </Card>
        </Layout.Content>
      </Layout>
    </ConfigProvider>
  );
}
