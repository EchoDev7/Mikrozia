import { useTranslation } from 'react-i18next';
import { Alert, Button, Input, Select, Space, Switch, Tabs } from 'antd';
import {
  AppstoreOutlined,
  BranchesOutlined,
  NotificationOutlined,
  SafetyOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import type { AllSetting } from '@/models/setting';
import { SettingListItem } from '@/components/ui';
import { catTabLabel } from './catTabLabel';

interface IncySettingsContentProps {
  allSetting: AllSetting;
  updateSetting: (patch: Partial<AllSetting>) => void;
  isMobile: boolean;
  remoteSourceBadge: (val: string) => React.ReactNode;
}

const LTR_MONO_STYLE = {
  direction: 'ltr' as const,
  textAlign: 'left' as const,
  fontFamily: 'monospace',
};

const LTR_STYLE = {
  direction: 'ltr' as const,
  textAlign: 'left' as const,
};

// Incy documents every switch as `1`/`0`; an empty value omits the header so
// the subscriber's own app choice wins.
const onOff = (t: (key: string) => string) => [
  { value: '', label: t('pages.settings.subIncyNotSet') },
  { value: '1', label: t('pages.settings.subIncyOn') },
  { value: '0', label: t('pages.settings.subIncyOff') },
];

export default function IncySettingsContent({
  allSetting,
  updateSetting,
  isMobile,
  remoteSourceBadge,
}: IncySettingsContentProps) {
  const { t } = useTranslation();

  const normalizeColorPickerValue = (hex: string, fallback: string) =>
    /^#[0-9a-fA-F]{6}$/.test((hex || '').trim()) ? hex.trim() : fallback;

  return (
    <>
      <SettingListItem
        paddings="small"
        title={t('pages.settings.subIncyAppAutoDetect')}
        description={t('pages.settings.subIncyAppAutoDetectDesc')}
      >
        <Switch
          checked={allSetting.subIncyAppAutoDetect}
          onChange={(v) => updateSetting({ subIncyAppAutoDetect: v })}
        />
      </SettingListItem>

      {!allSetting.subIncyAppAutoDetect ? (
        <Alert
          type="info"
          showIcon
          style={{ marginTop: 10 }}
          title={t('pages.settings.subIncyAutoDetectOffTitle')}
          description={t('pages.settings.subIncyAutoDetectOffDesc')}
        />
      ) : (
        <Tabs
          type="card"
          size="small"
          items={[
            {
              key: 'app',
              label: catTabLabel(
                <AppstoreOutlined aria-hidden />,
                t('pages.settings.subIncyGroupApp'),
                isMobile,
              ),
              children: (
                <>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyProfileDescription')}
                    description={t('pages.settings.subIncyProfileDescriptionDesc')}
                  >
                    <Input
                      aria-label={t('pages.settings.subIncyProfileDescription')}
                      dir="auto"
                      value={allSetting.subIncyProfileDescription}
                      maxLength={200}
                      placeholder={t('pages.settings.subIncyProfileDescriptionPlaceholder')}
                      onChange={(e) => updateSetting({ subIncyProfileDescription: e.target.value })}
                    />
                  </SettingListItem>

                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncySortOrder')}
                    description={t('pages.settings.subIncySortOrderDesc')}
                  >
                    <Select
                      value={allSetting.subIncySortOrder}
                      style={{ width: '100%' }}
                      onChange={(v) => updateSetting({ subIncySortOrder: v })}
                      options={[
                        { value: '', label: t('pages.settings.subIncyNotSet') },
                        { value: 'none', label: t('pages.settings.subIncySortNone') },
                        { value: 'ping', label: t('pages.settings.subIncySortPing') },
                        { value: 'name', label: t('pages.settings.subIncySortName') },
                      ]}
                    />
                  </SettingListItem>

                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncySupportEmail')}
                    description={t('pages.settings.subIncySupportEmailDesc')}
                  >
                    <Input
                      aria-label={t('pages.settings.subIncySupportEmail')}
                      dir="ltr"
                      style={LTR_STYLE}
                      value={allSetting.subIncySupportEmail}
                      placeholder="support@example.com"
                      onChange={(e) => updateSetting({ subIncySupportEmail: e.target.value })}
                    />
                  </SettingListItem>

                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyAnnounceUrl')}
                    description={t('pages.settings.subIncyAnnounceUrlDesc')}
                  >
                    <Input
                      aria-label={t('pages.settings.subIncyAnnounceUrl')}
                      dir="ltr"
                      style={LTR_STYLE}
                      value={allSetting.subIncyAnnounceUrl}
                      placeholder="https://t.me/your_channel"
                      onChange={(e) => updateSetting({ subIncyAnnounceUrl: e.target.value })}
                    />
                  </SettingListItem>

                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyPremiumUrl')}
                    description={t('pages.settings.subIncyPremiumUrlDesc')}
                  >
                    <Input
                      aria-label={t('pages.settings.subIncyPremiumUrl')}
                      dir="ltr"
                      style={LTR_STYLE}
                      value={allSetting.subIncyPremiumUrl}
                      placeholder="https://example.com/buy"
                      onChange={(e) => updateSetting({ subIncyPremiumUrl: e.target.value })}
                    />
                  </SettingListItem>
                </>
              ),
            },
            {
              key: 'banners',
              label: catTabLabel(
                <NotificationOutlined aria-hidden />,
                t('pages.settings.subIncyGroupBanners'),
                isMobile,
              ),
              children: (
                <>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyBannerText')}
                    description={t('pages.settings.subIncyBannerTextDesc')}
                  >
                    <Input
                      aria-label={t('pages.settings.subIncyBannerText')}
                      dir="auto"
                      value={allSetting.subIncyBannerText}
                      placeholder={t('pages.settings.subIncyBannerTextPlaceholder')}
                      onChange={(e) => updateSetting({ subIncyBannerText: e.target.value })}
                    />
                  </SettingListItem>

                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyBannerButtonText')}
                    description={t('pages.settings.subIncyBannerButtonTextDesc')}
                  >
                    <Input
                      aria-label={t('pages.settings.subIncyBannerButtonText')}
                      dir="auto"
                      value={allSetting.subIncyBannerButtonText}
                      placeholder={t('pages.settings.subIncyBannerButtonTextPlaceholder')}
                      onChange={(e) => updateSetting({ subIncyBannerButtonText: e.target.value })}
                    />
                  </SettingListItem>

                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyBannerButtonUrl')}
                    description={t('pages.settings.subIncyBannerButtonUrlDesc')}
                  >
                    <Input
                      aria-label={t('pages.settings.subIncyBannerButtonUrl')}
                      dir="ltr"
                      style={LTR_STYLE}
                      value={allSetting.subIncyBannerButtonUrl}
                      placeholder="https://example.com/sale"
                      onChange={(e) => updateSetting({ subIncyBannerButtonUrl: e.target.value })}
                    />
                  </SettingListItem>

                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyBannerBgColor')}
                    description={t('pages.settings.subIncyBannerBgColorDesc')}
                  >
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <input
                        type="color"
                        aria-label={`${t('pages.settings.subIncyBannerBgColor')} picker`}
                        value={normalizeColorPickerValue(
                          allSetting.subIncyBannerBgColor,
                          '#E53E3E',
                        )}
                        onChange={(e) => updateSetting({ subIncyBannerBgColor: e.target.value })}
                        style={{
                          width: 34,
                          height: 30,
                          padding: 0,
                          border: 'none',
                          background: 'transparent',
                          cursor: 'pointer',
                          flexShrink: 0,
                        }}
                      />
                      <Input
                        aria-label={t('pages.settings.subIncyBannerBgColor')}
                        dir="ltr"
                        style={LTR_MONO_STYLE}
                        value={allSetting.subIncyBannerBgColor}
                        placeholder="#E53E3E"
                        onChange={(e) => updateSetting({ subIncyBannerBgColor: e.target.value })}
                      />
                    </div>
                  </SettingListItem>

                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyBannerButtonColor')}
                    description={t('pages.settings.subIncyBannerButtonColorDesc')}
                  >
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <input
                        type="color"
                        aria-label={`${t('pages.settings.subIncyBannerButtonColor')} picker`}
                        value={normalizeColorPickerValue(
                          allSetting.subIncyBannerButtonColor,
                          '#38A169',
                        )}
                        onChange={(e) =>
                          updateSetting({ subIncyBannerButtonColor: e.target.value })
                        }
                        style={{
                          width: 34,
                          height: 30,
                          padding: 0,
                          border: 'none',
                          background: 'transparent',
                          cursor: 'pointer',
                          flexShrink: 0,
                        }}
                      />
                      <Input
                        aria-label={t('pages.settings.subIncyBannerButtonColor')}
                        dir="ltr"
                        style={LTR_MONO_STYLE}
                        value={allSetting.subIncyBannerButtonColor}
                        placeholder="#38A169"
                        onChange={(e) =>
                          updateSetting({ subIncyBannerButtonColor: e.target.value })
                        }
                      />
                    </div>
                  </SettingListItem>
                </>
              ),
            },
            {
              key: 'privacy',
              label: catTabLabel(
                <SafetyOutlined aria-hidden />,
                t('pages.settings.subIncyGroupPrivacy'),
                isMobile,
              ),
              children: (
                <>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyHideUrl')}
                    description={t('pages.settings.subIncyHideUrlDesc')}
                  >
                    <Select
                      value={allSetting.subIncyHideUrl}
                      style={{ width: '100%' }}
                      onChange={(v) => updateSetting({ subIncyHideUrl: v })}
                      options={onOff(t)}
                    />
                  </SettingListItem>

                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyHideCheck')}
                    description={t('pages.settings.subIncyHideCheckDesc')}
                  >
                    <Select
                      value={allSetting.subIncyHideCheck}
                      style={{ width: '100%' }}
                      onChange={(v) => updateSetting({ subIncyHideCheck: v })}
                      options={onOff(t)}
                    />
                  </SettingListItem>

                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyNoLimit')}
                    description={t('pages.settings.subIncyNoLimitDesc')}
                  >
                    <Select
                      value={allSetting.subIncyNoLimitEnabled}
                      style={{ width: '100%' }}
                      onChange={(v) => updateSetting({ subIncyNoLimitEnabled: v })}
                      options={onOff(t)}
                    />
                  </SettingListItem>

                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyPerAppEnable')}
                    description={t('pages.settings.subIncyPerAppEnableDesc')}
                  >
                    <Select
                      value={allSetting.subIncyPerAppEnable}
                      style={{ width: '100%' }}
                      onChange={(v) => updateSetting({ subIncyPerAppEnable: v })}
                      options={onOff(t)}
                    />
                  </SettingListItem>

                  {allSetting.subIncyPerAppEnable === '1' && (
                    <>
                      <SettingListItem
                        paddings="small"
                        title={t('pages.settings.subIncyPerAppMode')}
                        description={t('pages.settings.subIncyPerAppModeDesc')}
                      >
                        <Select
                          value={allSetting.subIncyPerAppMode}
                          style={{ width: '100%' }}
                          onChange={(v) => updateSetting({ subIncyPerAppMode: v })}
                          options={[
                            { value: '', label: t('pages.settings.subIncyNotSet') },
                            { value: 'proxy', label: t('pages.settings.subIncyPerAppModeProxy') },
                            { value: 'bypass', label: t('pages.settings.subIncyPerAppModeBypass') },
                          ]}
                        />
                      </SettingListItem>

                      <SettingListItem
                        paddings="small"
                        title={t('pages.settings.subIncyPerAppList')}
                        description={t('pages.settings.subIncyPerAppListDesc')}
                      >
                        <Input.TextArea
                          aria-label={t('pages.settings.subIncyPerAppList')}
                          dir="ltr"
                          style={LTR_MONO_STYLE}
                          value={allSetting.subIncyPerAppList}
                          rows={4}
                          placeholder={
                            'com.google.chrome\norg.telegram.messenger\n\nor https://.../apps.txt'
                          }
                          onChange={(e) => updateSetting({ subIncyPerAppList: e.target.value })}
                        />
                      </SettingListItem>
                    </>
                  )}
                </>
              ),
            },
            {
              key: 'network',
              label: catTabLabel(
                <ThunderboltOutlined aria-hidden />,
                t('pages.settings.subIncyGroupNetwork'),
                isMobile,
              ),
              children: (
                <>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyFragmentationEnable')}
                    description={t('pages.settings.subIncyFragmentationEnableDesc')}
                  >
                    <Select
                      value={allSetting.subIncyFragmentationEnable}
                      style={{ width: '100%' }}
                      onChange={(v) => updateSetting({ subIncyFragmentationEnable: v })}
                      options={onOff(t)}
                    />
                  </SettingListItem>

                  {allSetting.subIncyFragmentationEnable === '1' && (
                    <>
                      <SettingListItem
                        paddings="small"
                        title={t('pages.settings.subIncyFragmentLength')}
                        description={t('pages.settings.subIncyFragmentLengthDesc')}
                      >
                        <Input
                          aria-label={t('pages.settings.subIncyFragmentLength')}
                          dir="ltr"
                          style={LTR_MONO_STYLE}
                          addonAfter="bytes"
                          value={allSetting.subIncyFragmentLength}
                          placeholder="10-30"
                          onChange={(e) => updateSetting({ subIncyFragmentLength: e.target.value })}
                        />
                      </SettingListItem>

                      <SettingListItem
                        paddings="small"
                        title={t('pages.settings.subIncyFragmentInterval')}
                        description={t('pages.settings.subIncyFragmentIntervalDesc')}
                      >
                        <Input
                          aria-label={t('pages.settings.subIncyFragmentInterval')}
                          dir="ltr"
                          style={LTR_MONO_STYLE}
                          addonAfter="ms"
                          value={allSetting.subIncyFragmentInterval}
                          placeholder="20-40"
                          onChange={(e) =>
                            updateSetting({ subIncyFragmentInterval: e.target.value })
                          }
                        />
                      </SettingListItem>

                      <SettingListItem
                        paddings="small"
                        title={t('pages.settings.subIncyFragmentPackets')}
                        description={t('pages.settings.subIncyFragmentPacketsDesc')}
                      >
                        <Select
                          value={allSetting.subIncyFragmentPackets}
                          style={{ width: '100%' }}
                          onChange={(v) => updateSetting({ subIncyFragmentPackets: v })}
                          options={[
                            { value: '', label: t('pages.settings.subIncyNotSet') },
                            { value: 'tlshello', label: 'tlshello' },
                            { value: '1-3', label: '1-3' },
                            { value: '1', label: '1' },
                            { value: 'all', label: 'all' },
                          ]}
                        />
                      </SettingListItem>
                    </>
                  )}

                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyNoisesEnable')}
                    description={t('pages.settings.subIncyNoisesEnableDesc')}
                  >
                    <Select
                      value={allSetting.subIncyNoisesEnable}
                      style={{ width: '100%' }}
                      onChange={(v) => updateSetting({ subIncyNoisesEnable: v })}
                      options={onOff(t)}
                    />
                  </SettingListItem>

                  {allSetting.subIncyNoisesEnable === '1' && (
                    <>
                      <SettingListItem
                        paddings="small"
                        title={t('pages.settings.subIncyNoisesType')}
                        description={t('pages.settings.subIncyNoisesTypeDesc')}
                      >
                        <Select
                          value={allSetting.subIncyNoisesType}
                          style={{ width: '100%' }}
                          onChange={(v) => updateSetting({ subIncyNoisesType: v })}
                          options={[
                            { value: '', label: t('pages.settings.subIncyNotSet') },
                            { value: 'rand', label: 'rand' },
                            { value: 'str', label: 'str' },
                            { value: 'hex', label: 'hex' },
                          ]}
                        />
                      </SettingListItem>

                      <SettingListItem
                        paddings="small"
                        title={t('pages.settings.subIncyNoisesPacket')}
                        description={t('pages.settings.subIncyNoisesPacketDesc')}
                      >
                        <Input
                          aria-label={t('pages.settings.subIncyNoisesPacket')}
                          dir="ltr"
                          style={LTR_MONO_STYLE}
                          value={allSetting.subIncyNoisesPacket}
                          placeholder="10-20"
                          onChange={(e) => updateSetting({ subIncyNoisesPacket: e.target.value })}
                        />
                      </SettingListItem>

                      <SettingListItem
                        paddings="small"
                        title={t('pages.settings.subIncyNoisesDelay')}
                        description={t('pages.settings.subIncyNoisesDelayDesc')}
                      >
                        <Input
                          aria-label={t('pages.settings.subIncyNoisesDelay')}
                          dir="ltr"
                          style={LTR_MONO_STYLE}
                          addonAfter="ms"
                          value={allSetting.subIncyNoisesDelay}
                          placeholder="10-50"
                          onChange={(e) => updateSetting({ subIncyNoisesDelay: e.target.value })}
                        />
                      </SettingListItem>
                    </>
                  )}

                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyResolveEnable')}
                    description={t('pages.settings.subIncyResolveEnableDesc')}
                  >
                    <Select
                      value={allSetting.subIncyResolveEnable}
                      style={{ width: '100%' }}
                      onChange={(v) => updateSetting({ subIncyResolveEnable: v })}
                      options={onOff(t)}
                    />
                  </SettingListItem>

                  {allSetting.subIncyResolveEnable === '1' && (
                    <>
                      <SettingListItem
                        paddings="small"
                        title={t('pages.settings.subIncyResolveDnsDomain')}
                        description={t('pages.settings.subIncyResolveDnsDomainDesc')}
                      >
                        <Space orientation="vertical" size={6} style={{ width: '100%' }}>
                          <Input
                            aria-label={t('pages.settings.subIncyResolveDnsDomain')}
                            dir="ltr"
                            style={LTR_MONO_STYLE}
                            value={allSetting.subIncyResolveDnsDomain}
                            placeholder="https://cloudflare-dns.com/dns-query"
                            onChange={(e) =>
                              updateSetting({ subIncyResolveDnsDomain: e.target.value })
                            }
                          />
                          <Space wrap size={6}>
                            <Button
                              size="small"
                              onClick={() =>
                                updateSetting({
                                  subIncyResolveDnsDomain: 'https://cloudflare-dns.com/dns-query',
                                  subIncyResolveDnsIp: '1.1.1.1',
                                })
                              }
                            >
                              Cloudflare (1.1.1.1)
                            </Button>
                            <Button
                              size="small"
                              onClick={() =>
                                updateSetting({
                                  subIncyResolveDnsDomain: 'https://dns.google/dns-query',
                                  subIncyResolveDnsIp: '8.8.8.8',
                                })
                              }
                            >
                              Google (8.8.8.8)
                            </Button>
                            <Button
                              size="small"
                              onClick={() =>
                                updateSetting({
                                  subIncyResolveDnsDomain: 'https://dns.quad9.net/dns-query',
                                  subIncyResolveDnsIp: '9.9.9.9',
                                })
                              }
                            >
                              Quad9 (9.9.9.9)
                            </Button>
                          </Space>
                        </Space>
                      </SettingListItem>

                      <SettingListItem
                        paddings="small"
                        title={t('pages.settings.subIncyResolveDnsIp')}
                        description={t('pages.settings.subIncyResolveDnsIpDesc')}
                      >
                        <Input
                          aria-label={t('pages.settings.subIncyResolveDnsIp')}
                          dir="ltr"
                          style={LTR_MONO_STYLE}
                          value={allSetting.subIncyResolveDnsIp}
                          placeholder="1.1.1.1"
                          onChange={(e) => updateSetting({ subIncyResolveDnsIp: e.target.value })}
                        />
                      </SettingListItem>
                    </>
                  )}
                </>
              ),
            },
            {
              key: 'routing',
              label: catTabLabel(
                <BranchesOutlined aria-hidden />,
                t('pages.settings.subIncyGroupRouting'),
                isMobile,
              ),
              children: (
                <>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.subIncyEnableRouting')}
                    description={t('pages.settings.subIncyEnableRoutingDesc')}
                  >
                    <Switch
                      checked={allSetting.subIncyEnableRouting}
                      onChange={(v) => updateSetting({ subIncyEnableRouting: v })}
                    />
                  </SettingListItem>
                  {allSetting.subIncyEnableRouting && (
                    <SettingListItem
                      paddings="small"
                      title={t('pages.settings.subIncyRoutingRules')}
                      badge={remoteSourceBadge(allSetting.subIncyRoutingRules)}
                      description={t('pages.settings.subIncyRoutingRulesDesc')}
                    >
                      <Input.TextArea
                        aria-label={t('pages.settings.subIncyRoutingRules')}
                        dir="ltr"
                        style={LTR_MONO_STYLE}
                        rows={4}
                        value={allSetting.subIncyRoutingRules}
                        placeholder="incy://routing/onadd/... or https://.../DEFAULT.JSON"
                        onChange={(e) => updateSetting({ subIncyRoutingRules: e.target.value })}
                      />
                    </SettingListItem>
                  )}
                </>
              ),
            },
          ]}
        />
      )}
    </>
  );
}
