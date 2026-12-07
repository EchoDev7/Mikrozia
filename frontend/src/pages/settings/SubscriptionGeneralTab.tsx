import { useMemo } from 'react';
import {
  Alert,
  Button,
  Input,
  InputNumber,
  Select,
  Space,
  Switch,
  Tabs,
  Tag,
  Typography,
  message,
} from 'antd';
import {
  BranchesOutlined,
  CompassOutlined,
  CopyOutlined,
  IdcardOutlined,
  InfoCircleOutlined,
  NodeIndexOutlined,
  SafetyCertificateOutlined,
  SettingOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useNavigate, useSearchParams } from 'react-router';
import type { AllSetting } from '@/models/setting';
import type { SubProfileMode, SubHostSortMode } from '@/schemas/setting';
import { onNumber } from '@/utils/onNumber';
import { DefaultSettingTag, SettingListItem } from '@/components/ui';
import { RemarkTemplateField } from '@/components/form';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import { catTabLabel } from './catTabLabel';
import { sanitizePath, normalizePath } from './uriPath';
import HappSettingsContent from './HappSettingsContent';
import IncySettingsContent from './IncySettingsContent';
import SubThemeManager from './SubThemeManager';
import SubscriptionCertificatesPane from './SubscriptionCertificatesPane';
import { remoteSourceBadge } from './subscriptionShared';

interface SubscriptionGeneralTabProps {
  allSetting: AllSetting;
  updateSetting: (patch: Partial<AllSetting>) => void;
}

const PANEL_SETTINGS_TAB = '1';
const HAPP_SETTINGS_TAB = '5';

const DEFAULT_REMARK_TEMPLATE = '{{INBOUND}}-{{EMAIL}}|📊{{TRAFFIC_LEFT}}|⏳{{DAYS_LEFT}}D';
const DEFAULT_EXPIRED_TEMPLATE = '⛔ {{EMAIL}} | Expired: {{EXPIRE_DATE}}';
const DEFAULT_DEPLETED_TEMPLATE =
  '🚫 {{EMAIL}} | Traffic Depleted | {{TRAFFIC_USED}}/{{TRAFFIC_TOTAL}}';

const REMARK_PHRASES = [
  'باقیمانده: ',
  'حجم: ',
  ' روز',
  'انقضا: ',
  ' از ',
  'نامحدود',
  '📊 ',
  '⏳ ',
  '📅 ',
  '✅ ',
] as const;

const EXPIRED_PHRASES = [
  'اشتراک منقضی شد',
  'اشتراک شما به پایان رسید',
  'برای تمدید پیام دهید',
  'تاریخ انقضا: ',
  '⛔ ',
  '📅 ',
] as const;

const DEPLETED_PHRASES = [
  'حجم شما به پایان رسید',
  'حجم اشتراک تمام شد',
  'برای تمدید پیام دهید',
  'مصرف‌شده: ',
  ' از ',
  '🚫 ',
  '📊 ',
] as const;

const REMARK_TEMPLATES = [
  {
    label: 'فارسی — حجم و روز باقی‌مانده',
    value: '📊 {{INBOUND}} | باقیمانده: {{TRAFFIC_LEFT}} | {{DAYS_LEFT}} روز',
  },
  {
    label: 'فارسی — حجم و تاریخ شمسی',
    value: '📅 {{INBOUND}} | باقیمانده: {{TRAFFIC_LEFT}} | انقضا: {{JALALI_EXPIRE_DATE}}',
  },
  {
    label: 'فارسی — مصرف‌شده از کل حجم',
    value: '✅ {{EMAIL}} | {{TRAFFIC_USED}} از {{TRAFFIC_TOTAL}} | {{DAYS_LEFT}} روز',
  },
  {
    label: 'English — Default',
    value: DEFAULT_REMARK_TEMPLATE,
  },
  {
    label: 'English — Clean & Minimal',
    value: '{{INBOUND}} · {{TRAFFIC_LEFT}} · {{DAYS_LEFT}}D',
  },
  {
    label: 'English — Gregorian Date',
    value: '{{INBOUND}} | 📊{{TRAFFIC_LEFT}} | 📅{{EXPIRE_DATE}}',
  },
] as const;

const EXPIRED_TEMPLATES = [
  {
    label: 'فارسی — تاریخ انقضای شمسی',
    value: '⛔ اشتراک {{EMAIL}} منقضی شد | تاریخ: {{JALALI_EXPIRE_DATE}}',
  },
  {
    label: 'فارسی — پیام تمدید',
    value: '⛔ اشتراک شما به پایان رسید — برای تمدید پیام دهید',
  },
  {
    label: 'English — Default',
    value: DEFAULT_EXPIRED_TEMPLATE,
  },
] as const;

const DEPLETED_TEMPLATES = [
  {
    label: 'فارسی — نمایش حجم مصرف‌شده',
    value: '🚫 حجم {{EMAIL}} به پایان رسید | {{TRAFFIC_USED}} از {{TRAFFIC_TOTAL}}',
  },
  {
    label: 'فارسی — پیام تمدید',
    value: '🚫 حجم اشتراک شما تمام شد — برای تمدید پیام دهید',
  },
  {
    label: 'English — Default',
    value: DEFAULT_DEPLETED_TEMPLATE,
  },
] as const;

const USER_AGENT_PRESETS = ['v2rayNG/1.8.5', 'Happ/1.0', 'Clash/1.18'] as const;

const PROFILE_TITLE_TEMPLATES = [
  { label: 'فارسی — با ایمیل کاربر', value: 'اشتراک {{EMAIL}}' },
  { label: 'فارسی — برند + نام کاربر', value: 'سرویس اختصاصی | {{EMAIL}}' },
  { label: 'English — Brand + User', value: 'Mikrozia VPN — {{EMAIL}}' },
] as const;

const PROFILE_SUPPORT_TEMPLATES = [
  { label: 'Telegram Support', value: 'https://t.me/your_support' },
  { label: 'Telegram Bot', value: 'https://t.me/your_bot?start={{SUB_ID}}' },
  { label: 'Website / Helpdesk', value: 'https://example.com/support?user={{EMAIL}}' },
] as const;

const PROFILE_ANNOUNCE_TEMPLATES = [
  {
    label: 'فارسی — پیام خوش‌آمد و پشتیبانی',
    value:
      'به سرویس ما خوش آمدید. در صورت نیاز به تمدید یا پشتیبانی از بخش Support با ما در ارتباط باشید.',
  },
  {
    label: 'فارسی — یادآور آپدیت ساب',
    value:
      'برای دریافت جدیدترین سرورها و بهینه‌سازی سرعت، هر چند روز یک‌بار لینک اشتراک را به‌روزرسانی کنید.',
  },
  {
    label: 'English — Welcome & Support',
    value:
      'Welcome! Refresh your subscription periodically for the latest nodes, or tap Support if you need help.',
  },
] as const;

function generateRandomSubPath(length = 12): string {
  const alphabet = 'abcdefghijklmnopqrstuvwxyz0123456789';
  const bytes = new Uint8Array(length);
  if (typeof crypto !== 'undefined' && typeof crypto.getRandomValues === 'function') {
    crypto.getRandomValues(bytes);
  } else {
    for (let i = 0; i < length; i++) {
      bytes[i] = Math.floor(Math.random() * 256);
    }
  }
  let token = '';
  for (let i = 0; i < length; i++) {
    token += alphabet[bytes[i] % alphabet.length];
  }
  return `/${token}/`;
}

function generateRandomSubPort(avoidPorts: number[] = []): number {
  const avoid = new Set([2053, 2096, 8291, 8728, 8729, ...avoidPorts]);
  for (let i = 0; i < 20; i++) {
    let rand = Math.floor(Math.random() * 50000);
    if (typeof crypto !== 'undefined' && typeof crypto.getRandomValues === 'function') {
      const buf = new Uint16Array(1);
      crypto.getRandomValues(buf);
      rand = buf[0] % 50000;
    }
    const candidate = 10000 + rand;
    if (!avoid.has(candidate)) return candidate;
  }
  return 20960;
}

export default function SubscriptionGeneralTab({
  allSetting,
  updateSetting,
}: SubscriptionGeneralTabProps) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { isMobile } = useMediaQuery();
  const [messageApi, messageContextHolder] = message.useMessage();
  // Keep the URL semantic while mapping to the legacy numeric key used by these inner tabs.
  const initialTab =
    searchParams.get('subscriptionTab') === 'happ' ? HAPP_SETTINGS_TAB : PANEL_SETTINGS_TAB;

  const currentBrowserHost =
    typeof window !== 'undefined' ? (window.location.hostname || '').trim() : '';
  const canUseCurrentHost =
    currentBrowserHost !== '' &&
    currentBrowserHost !== 'localhost' &&
    currentBrowserHost !== '127.0.0.1' &&
    currentBrowserHost !== '::1' &&
    allSetting.subDomain.trim() !== currentBrowserHost;

  const hasSubTls = Boolean(allSetting.subCertFile?.trim() && allSetting.subKeyFile?.trim());
  const usingReverseProxy = Boolean(allSetting.subURI?.trim());
  const subBaseUrlPreview = useMemo(() => {
    const proxyUri = (allSetting.subURI || '').trim();
    if (proxyUri) return proxyUri;
    const scheme = hasSubTls
      ? 'https'
      : typeof window !== 'undefined' && window.location.protocol === 'https:'
        ? 'https'
        : 'http';
    const rawHost = allSetting.subDomain.trim() || currentBrowserHost || 'your-domain.com';
    const host = rawHost.includes(':') && !rawHost.startsWith('[') ? `[${rawHost}]` : rawHost;
    const port = allSetting.subPort || 2096;
    const path = normalizePath(allSetting.subPath || '/sub/');
    return `${scheme}://${host}:${port}${path}`;
  }, [
    allSetting.subURI,
    allSetting.subDomain,
    allSetting.subPort,
    allSetting.subPath,
    hasSubTls,
    currentBrowserHost,
  ]);

  const showWeakSubPathWarning = normalizePath(allSetting.subPath || '/sub/') === '/sub/';

  const handleCopySubUrl = () => {
    if (typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
      void navigator.clipboard.writeText(subBaseUrlPreview).then(() => {
        messageApi.success(t('pages.settings.subUrlCopied'));
      });
    }
  };

  return (
    <>
      {messageContextHolder}
      <Tabs
        defaultActiveKey={initialTab}
        items={[
          {
            key: '1',
            label: catTabLabel(
              <SettingOutlined aria-hidden />,
              t('pages.settings.panelSettings'),
              isMobile,
            ),
            children: (
              <>
                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subEnable')}
                  description={t('pages.settings.subEnableDesc')}
                >
                  <Switch
                    aria-label={t('pages.settings.subEnable')}
                    checked={allSetting.subEnable}
                    onChange={(v) => updateSetting({ subEnable: v })}
                  />
                </SettingListItem>
                {!allSetting.subEnable ? (
                  <Alert
                    type="info"
                    showIcon
                    style={{ margin: '12px 20px' }}
                    title={t('pages.settings.subDisabledNotice')}
                  />
                ) : (
                  <>
                    <SettingListItem
                      paddings="small"
                      title={t('pages.settings.subJsonEnableTitle')}
                      description={t('pages.settings.subJsonEnable')}
                    >
                      <Switch
                        aria-label={t('pages.settings.subJsonEnableTitle')}
                        checked={allSetting.subJsonEnable}
                        onChange={(v) => updateSetting({ subJsonEnable: v })}
                      />
                    </SettingListItem>
                    <SettingListItem
                      paddings="small"
                      title={t('pages.settings.subClashEnableTitle')}
                      description={t('pages.settings.subClashEnableDesc')}
                    >
                      <Switch
                        aria-label={t('pages.settings.subClashEnableTitle')}
                        checked={allSetting.subClashEnable}
                        onChange={(v) => updateSetting({ subClashEnable: v })}
                      />
                    </SettingListItem>
                    {(allSetting.subJsonEnable || allSetting.subClashEnable) && (
                      <Alert
                        type="info"
                        showIcon
                        style={{ margin: '12px 20px' }}
                        title={t('pages.settings.subFormatsTipTitle')}
                        description={t('pages.settings.subFormatsTipDesc')}
                        action={
                          <Button
                            size="small"
                            onClick={() => navigate('/settings#subscription-formats')}
                          >
                            {t('pages.settings.subFormatsTipAction')}
                          </Button>
                        }
                      />
                    )}
                    <SettingListItem
                      paddings="small"
                      title={t('pages.settings.subHwidRejectWithConfig')}
                      description={t('pages.settings.subHwidRejectWithConfigDesc')}
                    >
                      <Switch
                        aria-label={t('pages.settings.subHwidRejectWithConfig')}
                        checked={allSetting.subHwidRejectWithConfig}
                        onChange={(v) => updateSetting({ subHwidRejectWithConfig: v })}
                      />
                    </SettingListItem>
                    <SettingListItem
                      paddings="small"
                      title={t('pages.settings.subHostSortMode')}
                      description={t('pages.settings.subHostSortModeDesc')}
                    >
                      <Select
                        id="sub-host-sort-mode"
                        aria-label={t('pages.settings.subHostSortMode')}
                        value={allSetting.subHostSortMode}
                        onChange={(value: SubHostSortMode) =>
                          updateSetting({ subHostSortMode: value })
                        }
                        options={[
                          { value: 'inbound-first', label: t('pages.settings.subHostSortInbound') },
                          { value: 'hosts-first', label: t('pages.settings.subHostSortHosts') },
                          {
                            value: 'isp-health',
                            label: t('pages.settings.subHostSortIspHealth'),
                          },
                        ]}
                      />
                    </SettingListItem>
                    <SettingListItem
                      paddings="small"
                      title={t('pages.settings.subDomain')}
                      description={t('pages.settings.subDomainDesc')}
                    >
                      <div
                        style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}
                      >
                        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
                          <Input
                            aria-label={t('pages.settings.subDomain')}
                            dir="ltr"
                            style={{ direction: 'ltr', textAlign: 'left' }}
                            placeholder="sub.example.com"
                            value={allSetting.subDomain}
                            onChange={(e) => updateSetting({ subDomain: e.target.value })}
                          />
                          {canUseCurrentHost && (
                            <Button
                              size="small"
                              onClick={() => updateSetting({ subDomain: currentBrowserHost })}
                            >
                              {t('pages.settings.useCurrentHost')}
                            </Button>
                          )}
                        </div>
                        {allSetting.subDomain.trim() !== '' && (
                          <Alert
                            type="warning"
                            showIcon
                            title={t('pages.settings.subDomainWarning')}
                          />
                        )}
                      </div>
                    </SettingListItem>
                    <SettingListItem
                      paddings="small"
                      title={t('pages.settings.subPort')}
                      badge={<DefaultSettingTag settingKey="subPort" value={allSetting.subPort} />}
                      description={t('pages.settings.subPortDesc')}
                    >
                      <div
                        style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}
                      >
                        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
                          <InputNumber
                            aria-label={t('pages.settings.subPort')}
                            value={allSetting.subPort}
                            min={1}
                            max={65535}
                            style={{ width: '100%' }}
                            onChange={onNumber((v) => updateSetting({ subPort: v }))}
                          />
                          <Button
                            size="small"
                            icon={<ThunderboltOutlined aria-hidden />}
                            onClick={() =>
                              updateSetting({
                                subPort: generateRandomSubPort([
                                  allSetting.webPort,
                                  allSetting.subPort,
                                ]),
                              })
                            }
                          >
                            {t('pages.settings.generateRandomPort')}
                          </Button>
                        </div>
                        {allSetting.routerosNatEnable && allSetting.routerosNatManageServices ? (
                          <Alert
                            type="info"
                            showIcon
                            title={t('pages.settings.subPortRouterosSyncActive')}
                          />
                        ) : (
                          <Alert
                            type="warning"
                            showIcon
                            title={t('pages.settings.subPortRouterosManualWarn', {
                              port: allSetting.subPort || 2096,
                            })}
                            action={
                              <Button
                                size="small"
                                type="link"
                                onClick={() => navigate('/settings#routeros-nat')}
                              >
                                {t('pages.settings.routerosNatSettings')}
                              </Button>
                            }
                          />
                        )}
                      </div>
                    </SettingListItem>
                    <SettingListItem
                      paddings="small"
                      title={t('pages.settings.subPath')}
                      description={t('pages.settings.subPathDesc')}
                    >
                      <div
                        style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}
                      >
                        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
                          <Input
                            aria-label={t('pages.settings.subPath')}
                            dir="ltr"
                            style={{ direction: 'ltr', textAlign: 'left' }}
                            value={allSetting.subPath}
                            placeholder="/sub/"
                            onChange={(e) =>
                              updateSetting({ subPath: sanitizePath(e.target.value) })
                            }
                            onBlur={() =>
                              updateSetting({ subPath: normalizePath(allSetting.subPath) })
                            }
                          />
                          <Button
                            size="small"
                            icon={<ThunderboltOutlined aria-hidden />}
                            onClick={() => updateSetting({ subPath: generateRandomSubPath() })}
                          >
                            {t('pages.settings.generateRandomPath')}
                          </Button>
                        </div>
                        <div
                          style={{
                            display: 'flex',
                            alignItems: 'center',
                            justifyContent: 'space-between',
                            gap: 8,
                            flexWrap: 'wrap',
                            padding: '6px 10px',
                            borderRadius: 6,
                            background: 'var(--color-bg-subtle, rgba(128, 128, 128, 0.08))',
                          }}
                        >
                          <div
                            style={{
                              display: 'flex',
                              alignItems: 'center',
                              gap: 6,
                              flexWrap: 'wrap',
                              minWidth: 0,
                            }}
                          >
                            <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                              {t('pages.settings.subUrlPreviewLabel')}:
                            </Typography.Text>
                            <code
                              dir="ltr"
                              style={{
                                unicodeBidi: 'isolate',
                                fontSize: 12,
                                wordBreak: 'break-all',
                              }}
                            >
                              {subBaseUrlPreview}
                            </code>
                            {usingReverseProxy && (
                              <Tag color="blue" style={{ marginInlineEnd: 0 }}>
                                {t('pages.settings.subUrlPreviewViaProxy')}
                              </Tag>
                            )}
                          </div>
                          <Button
                            size="small"
                            icon={<CopyOutlined aria-hidden />}
                            onClick={handleCopySubUrl}
                          >
                            {t('pages.settings.copySubUrl')}
                          </Button>
                        </div>
                        {showWeakSubPathWarning && (
                          <Alert
                            type="warning"
                            showIcon
                            title={t('pages.settings.subPathWeakWarning')}
                          />
                        )}
                      </div>
                    </SettingListItem>
                    <SettingListItem
                      paddings="small"
                      title={t('pages.settings.subURI')}
                      description={t('pages.settings.subURIDesc')}
                    >
                      <Input
                        aria-label={t('pages.settings.subURI')}
                        dir="ltr"
                        style={{ direction: 'ltr', textAlign: 'left' }}
                        value={allSetting.subURI}
                        placeholder="https://sub.example.com/sub/"
                        onChange={(e) => updateSetting({ subURI: e.target.value })}
                      />
                    </SettingListItem>
                  </>
                )}
              </>
            ),
          },
          {
            key: '2',
            label: catTabLabel(
              <InfoCircleOutlined aria-hidden />,
              t('pages.settings.information'),
              isMobile,
            ),
            children: (
              <>
                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subEncrypt')}
                  description={t('pages.settings.subEncryptDesc')}
                >
                  <Switch
                    aria-label={t('pages.settings.subEncrypt')}
                    checked={allSetting.subEncrypt}
                    onChange={(v) => updateSetting({ subEncrypt: v })}
                  />
                </SettingListItem>
                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.remarkTemplate')}
                  description={t('pages.settings.remarkTemplateDesc')}
                >
                  <RemarkTemplateField
                    aria-label={t('pages.settings.remarkTemplate')}
                    value={allSetting.remarkTemplate}
                    defaultValue={DEFAULT_REMARK_TEMPLATE}
                    phrases={REMARK_PHRASES}
                    templates={REMARK_TEMPLATES}
                    onChange={(v) => updateSetting({ remarkTemplate: v })}
                    maxLength={256}
                  />
                </SettingListItem>
                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subShowIdentityOnAllLinks')}
                  description={t('pages.settings.subShowIdentityOnAllLinksDesc')}
                >
                  <Switch
                    aria-label={t('pages.settings.subShowIdentityOnAllLinks')}
                    checked={allSetting.subShowIdentityOnAllLinks}
                    onChange={(v) => updateSetting({ subShowIdentityOnAllLinks: v })}
                  />
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subInfoNodeEnable')}
                  description={t('pages.settings.subInfoNodeEnableDesc')}
                >
                  <Switch
                    aria-label={t('pages.settings.subInfoNodeEnable')}
                    checked={allSetting.subInfoNodeEnable}
                    onChange={(v) => updateSetting({ subInfoNodeEnable: v })}
                  />
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subCalendarExpireInclusive')}
                  description={t('pages.settings.subCalendarExpireInclusiveDesc')}
                >
                  <Switch
                    aria-label={t('pages.settings.subCalendarExpireInclusive')}
                    checked={allSetting.subCalendarExpireInclusive}
                    onChange={(v) => updateSetting({ subCalendarExpireInclusive: v })}
                  />
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subExpiredTemplate')}
                  description={t('pages.settings.subExpiredTemplateDesc')}
                >
                  <RemarkTemplateField
                    aria-label={t('pages.settings.subExpiredTemplate')}
                    value={allSetting.subExpiredTemplate}
                    defaultValue={DEFAULT_EXPIRED_TEMPLATE}
                    phrases={EXPIRED_PHRASES}
                    templates={EXPIRED_TEMPLATES}
                    onChange={(v) => updateSetting({ subExpiredTemplate: v })}
                    maxLength={256}
                  />
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subTrafficDepletedTemplate')}
                  description={t('pages.settings.subTrafficDepletedTemplateDesc')}
                >
                  <RemarkTemplateField
                    aria-label={t('pages.settings.subTrafficDepletedTemplate')}
                    value={allSetting.subTrafficDepletedTemplate}
                    defaultValue={DEFAULT_DEPLETED_TEMPLATE}
                    phrases={DEPLETED_PHRASES}
                    templates={DEPLETED_TEMPLATES}
                    onChange={(v) => updateSetting({ subTrafficDepletedTemplate: v })}
                    maxLength={256}
                  />
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subUpdates')}
                  badge={
                    <DefaultSettingTag settingKey="subUpdates" value={allSetting.subUpdates} />
                  }
                  description={t('pages.settings.subUpdatesDesc')}
                >
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}>
                    <InputNumber
                      aria-label={t('pages.settings.subUpdates')}
                      value={allSetting.subUpdates}
                      min={0}
                      max={525600}
                      suffix={t('pages.settings.subUpdatesUnit')}
                      style={{ width: '100%' }}
                      onChange={onNumber((v) => updateSetting({ subUpdates: v }))}
                    />
                    <Space wrap size={6}>
                      {[0, 6, 12, 24].map((hours) => (
                        <Button
                          key={hours}
                          size="small"
                          type={allSetting.subUpdates === hours ? 'primary' : 'default'}
                          ghost={allSetting.subUpdates === hours}
                          onClick={() => updateSetting({ subUpdates: hours })}
                        >
                          {hours === 0
                            ? t('pages.settings.notifPresetOff')
                            : t('pages.settings.subUpdatesPresetHours', { count: hours })}
                        </Button>
                      ))}
                    </Space>
                  </div>
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subRateLimitEnable')}
                  description={t('pages.settings.subRateLimitEnableDesc')}
                >
                  <Switch
                    aria-label={t('pages.settings.subRateLimitEnable')}
                    checked={allSetting.subRateLimitEnable}
                    onChange={(v) => updateSetting({ subRateLimitEnable: v })}
                  />
                </SettingListItem>

                {allSetting.subRateLimitEnable && (
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subRateLimit')}
                    badge={
                      <DefaultSettingTag
                        settingKey="subRateLimit"
                        value={allSetting.subRateLimit}
                      />
                    }
                    description={t('pages.settings.subRateLimitDesc')}
                  >
                    <div
                      style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}
                    >
                      <InputNumber
                        aria-label={t('pages.settings.subRateLimit')}
                        value={allSetting.subRateLimit}
                        min={1}
                        max={1000}
                        suffix={t('pages.settings.subRateLimitUnit')}
                        style={{ width: '100%' }}
                        onChange={onNumber((v) => updateSetting({ subRateLimit: v }))}
                      />
                      <Space wrap size={6}>
                        {[30, 60, 120].map((rpm) => (
                          <Button
                            key={rpm}
                            size="small"
                            type={allSetting.subRateLimit === rpm ? 'primary' : 'default'}
                            ghost={allSetting.subRateLimit === rpm}
                            onClick={() => updateSetting({ subRateLimit: rpm })}
                          >
                            {rpm}
                          </Button>
                        ))}
                        <Button
                          size="small"
                          type="link"
                          style={{ paddingInline: 4 }}
                          onClick={() => navigate('/settings#general')}
                        >
                          {t('pages.settings.trustedProxyCidrs')}
                        </Button>
                      </Space>
                    </div>
                  </SettingListItem>
                )}

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.externalSubUserAgent')}
                  badge={
                    <DefaultSettingTag
                      settingKey="externalSubUserAgent"
                      value={allSetting.externalSubUserAgent}
                    />
                  }
                  description={t('pages.settings.externalSubUserAgentDesc')}
                >
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}>
                    <Input
                      aria-label={t('pages.settings.externalSubUserAgent')}
                      dir="ltr"
                      style={{ direction: 'ltr', textAlign: 'left' }}
                      value={allSetting.externalSubUserAgent}
                      placeholder="v2rayNG/1.8.5"
                      maxLength={512}
                      allowClear
                      onChange={(e) => updateSetting({ externalSubUserAgent: e.target.value })}
                    />
                    <Space wrap size={6}>
                      {USER_AGENT_PRESETS.map((ua) => (
                        <Button
                          key={ua}
                          size="small"
                          type={allSetting.externalSubUserAgent === ua ? 'primary' : 'default'}
                          ghost={allSetting.externalSubUserAgent === ua}
                          onClick={() => updateSetting({ externalSubUserAgent: ua })}
                        >
                          <span dir="ltr">{ua}</span>
                        </Button>
                      ))}
                    </Space>
                  </div>
                </SettingListItem>
              </>
            ),
          },
          {
            key: '3',
            label: catTabLabel(
              <IdcardOutlined aria-hidden />,
              t('pages.settings.profile'),
              isMobile,
            ),
            children: (
              <>
                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subTitle')}
                  description={t('pages.settings.subTitleDesc')}
                >
                  <RemarkTemplateField
                    aria-label={t('pages.settings.subTitle')}
                    dir="auto"
                    placeholder="Mikrozia VPN — {{EMAIL}}"
                    value={allSetting.subTitle}
                    templates={PROFILE_TITLE_TEMPLATES}
                    onChange={(v) => updateSetting({ subTitle: v })}
                    metadataOnly
                  />
                </SettingListItem>
                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subSupportUrl')}
                  description={t('pages.settings.subSupportUrlDesc')}
                >
                  <RemarkTemplateField
                    aria-label={t('pages.settings.subSupportUrl')}
                    dir="ltr"
                    value={allSetting.subSupportUrl}
                    placeholder="https://t.me/your_support"
                    templates={PROFILE_SUPPORT_TEMPLATES}
                    onChange={(v) => updateSetting({ subSupportUrl: v })}
                    metadataOnly
                  />
                </SettingListItem>
                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subProfileMode')}
                  description={t('pages.settings.subProfileModeDesc')}
                >
                  <Select<SubProfileMode>
                    id="sub-profile-mode"
                    aria-label={t('pages.settings.subProfileMode')}
                    value={allSetting.subProfileMode}
                    style={{ width: '100%' }}
                    onChange={(value) => updateSetting({ subProfileMode: value })}
                    options={[
                      { value: 'none', label: t('pages.settings.subProfileModeNone') },
                      { value: 'builtin', label: t('pages.settings.subProfileModeBuiltin') },
                      { value: 'custom', label: t('pages.settings.subProfileModeCustom') },
                    ]}
                  />
                </SettingListItem>
                {allSetting.subProfileMode === 'builtin' ? (
                  <Alert
                    type="warning"
                    showIcon
                    style={{ margin: '12px 20px' }}
                    title={t('pages.settings.subProfileBuiltinWarning')}
                  />
                ) : null}
                {allSetting.subProfileMode === 'custom' ? (
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subProfileUrl')}
                    description={t('pages.settings.subProfileUrlDesc')}
                  >
                    <RemarkTemplateField
                      aria-label={t('pages.settings.subProfileUrl')}
                      dir="ltr"
                      value={allSetting.subProfileUrl}
                      placeholder="https://example.com/profile/{{SUB_ID}}"
                      onChange={(v) => updateSetting({ subProfileUrl: v })}
                      metadataOnly
                    />
                  </SettingListItem>
                ) : null}
                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subAnnounce')}
                  description={t('pages.settings.subAnnounceDesc')}
                >
                  <RemarkTemplateField
                    aria-label={t('pages.settings.subAnnounce')}
                    value={allSetting.subAnnounce}
                    placeholder={t('pages.settings.subAnnouncePlaceholder')}
                    templates={PROFILE_ANNOUNCE_TEMPLATES}
                    onChange={(v) => updateSetting({ subAnnounce: v })}
                    multiline
                    rows={3}
                    metadataOnly
                  />
                </SettingListItem>
                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subThemeDir')}
                  description={
                    <>
                      {t('pages.settings.subThemeDirDesc')}{' '}
                      <a
                        href="https://github.com/EchoDev7/Mikrozia/blob/main/docs/custom-subscription-templates.md"
                        target="_blank"
                        rel="noopener noreferrer"
                      >
                        {t('pages.settings.subThemeDirDocs')}
                      </a>
                    </>
                  }
                >
                  <SubThemeManager
                    value={allSetting.subThemeDir}
                    onChange={(nextDir) => updateSetting({ subThemeDir: nextDir })}
                  />
                </SettingListItem>
              </>
            ),
          },
          {
            key: '4',
            label: catTabLabel(
              <SafetyCertificateOutlined aria-hidden />,
              t('pages.settings.certs'),
              isMobile,
            ),
            children: (
              <SubscriptionCertificatesPane allSetting={allSetting} updateSetting={updateSetting} />
            ),
          },
          {
            key: '5',
            label: catTabLabel(<BranchesOutlined aria-hidden />, 'Happ', isMobile),
            children: (
              <HappSettingsContent
                allSetting={allSetting}
                updateSetting={updateSetting}
                isMobile={isMobile}
                remoteSourceBadge={remoteSourceBadge}
              />
            ),
          },
          {
            key: '6',
            label: catTabLabel(<NodeIndexOutlined aria-hidden />, 'Clash / Mihomo', isMobile),
            children: (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                {!allSetting.subClashEnable ? (
                  <Alert
                    type="warning"
                    showIcon
                    title={t('pages.settings.subClashDisabledTitle')}
                    description={
                      <Space orientation="vertical" size={6}>
                        <span>{t('pages.settings.subClashDisabledDesc')}</span>
                        <Button
                          size="small"
                          type="primary"
                          onClick={() => updateSetting({ subClashEnable: true })}
                        >
                          {t('pages.settings.subClashEnableNowBtn')}
                        </Button>
                      </Space>
                    }
                  />
                ) : (
                  <Alert
                    type="info"
                    showIcon
                    title={t('pages.settings.subClashActiveTipTitle')}
                    description={t('pages.settings.subClashActiveTipDesc')}
                    action={
                      <Button
                        size="small"
                        onClick={() => navigate('/settings#subscription-formats')}
                      >
                        {t('pages.settings.subFormatsTipAction')}
                      </Button>
                    }
                  />
                )}
                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.subClashEnableRouting')}
                  description={t('pages.settings.subClashEnableRoutingDesc')}
                >
                  <Switch
                    checked={allSetting.subClashEnableRouting}
                    onChange={(v) => updateSetting({ subClashEnableRouting: v })}
                  />
                </SettingListItem>
                {allSetting.subClashEnableRouting && (
                  <>
                    <SettingListItem
                      paddings="small"
                      title={t('pages.settings.subClashRoutingRules')}
                      badge={remoteSourceBadge(allSetting.subClashRules)}
                      description={t('pages.settings.subClashRoutingRulesDesc')}
                    >
                      <Space orientation="vertical" size={8} style={{ width: '100%' }}>
                        <Input.TextArea
                          aria-label={t('pages.settings.subClashRoutingRules')}
                          dir="ltr"
                          style={{ direction: 'ltr', textAlign: 'left', fontFamily: 'monospace' }}
                          value={allSetting.subClashRules}
                          rows={8}
                          placeholder={
                            'https://.../routing.yaml\n\nor inline rules:\nGEOIP,LAN,DIRECT\nGEOSITE,category-ads-all,REJECT'
                          }
                          onChange={(e) => updateSetting({ subClashRules: e.target.value })}
                        />
                        <Space wrap size={6}>
                          <Button
                            size="small"
                            onClick={() =>
                              updateSetting({
                                subClashRules: 'GEOIP,LAN,DIRECT\nGEOIP,private,DIRECT',
                              })
                            }
                          >
                            {t('pages.settings.subClashPresetLan')}
                          </Button>
                          <Button
                            size="small"
                            onClick={() =>
                              updateSetting({
                                subClashRules:
                                  'GEOSITE,category-ads-all,REJECT\nGEOIP,LAN,DIRECT\nGEOIP,private,DIRECT',
                              })
                            }
                          >
                            {t('pages.settings.subClashPresetAdblock')}
                          </Button>
                          <Button
                            size="small"
                            onClick={() =>
                              updateSetting({
                                subClashRules:
                                  'GEOSITE,category-ads-all,REJECT\nGEOSITE,category-ir,DIRECT\nGEOIP,IR,DIRECT\nGEOIP,LAN,DIRECT',
                              })
                            }
                          >
                            {t('pages.settings.subClashPresetIran')}
                          </Button>
                          {allSetting.subClashRules?.trim() && (
                            <Button
                              size="small"
                              onClick={() => updateSetting({ subClashRules: '' })}
                            >
                              {t('clear')}
                            </Button>
                          )}
                        </Space>
                      </Space>
                    </SettingListItem>
                    <SettingListItem
                      paddings="small"
                      title={t('pages.settings.subClashRemoteDNS')}
                      description={t('pages.settings.subClashRemoteDNSDesc')}
                    >
                      <Switch
                        checked={allSetting.subClashRemoteDNS}
                        onChange={(v) => updateSetting({ subClashRemoteDNS: v })}
                      />
                    </SettingListItem>
                  </>
                )}
              </div>
            ),
          },
          {
            key: '7',
            label: catTabLabel(<CompassOutlined aria-hidden />, 'Incy', isMobile),
            children: (
              <IncySettingsContent
                allSetting={allSetting}
                updateSetting={updateSetting}
                isMobile={isMobile}
                remoteSourceBadge={remoteSourceBadge}
              />
            ),
          },
        ]}
      />
    </>
  );
}
