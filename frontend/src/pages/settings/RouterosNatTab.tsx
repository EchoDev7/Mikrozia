import { useCallback, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useSearchParams } from 'react-router';
import { useQueryClient } from '@tanstack/react-query';
import {
  Alert,
  Button,
  Card,
  Descriptions,
  Input,
  InputNumber,
  Modal,
  Space,
  Switch,
  Table,
  Tabs,
  Tag,
  Typography,
} from 'antd';
import type { TableColumnsType } from 'antd';
import {
  ApiOutlined,
  BookOutlined,
  CloudDownloadOutlined,
  DeleteOutlined,
  RadarChartOutlined,
  ReloadOutlined,
  SafetyCertificateOutlined,
  SettingOutlined,
  SyncOutlined,
  TableOutlined,
} from '@ant-design/icons';
import { HttpUtil, SizeFormatter } from '@/utils';
import { onNumber } from '@/utils/onNumber';
import type { AllSetting } from '@/models/setting';
import type { ManagedNatRule } from '@/api/queries/useRouterosNatRules';
import { useRouterOSAPIStatus } from '@/api/queries/useRouterOSAPIStatus';
import { keys } from '@/api/queryKeys';
import { SettingListItem } from '@/components/ui';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import { catTabLabel } from './catTabLabel';
import RouterosUpdatePane from './RouterosUpdatePane';
import SecretInput from './SecretInput';

interface RouterosNatTabProps {
  allSetting: AllSetting;
  updateSetting: (patch: Partial<AllSetting>) => void;
}

interface ActionResult {
  success: boolean;
  msg: string;
}

interface TestNatObj {
  identity?: string;
  version?: string;
  boardName?: string;
  freeHddSpace?: number;
  totalHddSpace?: number;
  hasMasquerade?: boolean;
  natRules?: number;
  managedRules?: number;
  detectedWanInterface?: string;
  detectedTargetIP?: string;
}

type ConnField = 'host' | 'port' | 'username' | 'password';

interface SyncNatObj {
  synced?: number;
  failed?: number;
  errors?: string[];
}

interface DiagnosticCheck {
  key: string;
  status: 'ok' | 'warn' | 'error';
  detail: string;
}

interface DiagnosticsResult {
  state: string;
  checks: DiagnosticCheck[];
  detail?: string;
}

function subnetHint(ip: string): string {
  const trimmed = ip.trim();
  const parts = trimmed.split('.');
  if (parts.length === 4 && parts.every((p) => /^\d{1,3}$/.test(p) && Number(p) <= 255)) {
    return `${parts[0]}.${parts[1]}.${parts[2]}.0/24`;
  }
  return '172.16.10.0/24';
}

export default function RouterosNatTab({ allSetting, updateSetting }: RouterosNatTabProps) {
  const { t } = useTranslation();
  const { isMobile } = useMediaQuery();
  const queryClient = useQueryClient();
  const { data: rosStatus } = useRouterOSAPIStatus(true);
  const [modal, modalContextHolder] = Modal.useModal();
  const [testLoading, setTestLoading] = useState(false);
  const [syncLoading, setSyncLoading] = useState(false);
  const [syncServicesLoading, setSyncServicesLoading] = useState(false);
  const [detectLoading, setDetectLoading] = useState(false);
  const [detectWanLoading, setDetectWanLoading] = useState(false);
  const [missingFields, setMissingFields] = useState<Set<ConnField>>(() => new Set());
  const [result, setResult] = useState<ActionResult | null>(null);
  const [health, setHealth] = useState<TestNatObj | null>(null);

  const clearFieldError = useCallback((field: ConnField) => {
    setMissingFields((prev) => {
      if (!prev.has(field)) return prev;
      const next = new Set(prev);
      next.delete(field);
      return next;
    });
  }, []);

  const hasEffectivePassword = Boolean(
    allSetting.routerosNatPassword ||
    (allSetting.hasRouterosNatPassword && !allSetting.clearRouterosNatPassword),
  );

  const validateConnectionFields = useCallback((): boolean => {
    const missing = new Set<ConnField>();
    const labels: string[] = [];

    if (!allSetting.routerosNatHost.trim()) {
      missing.add('host');
      labels.push(t('pages.settings.routerosNatHost'));
    }
    if (!(allSetting.routerosNatPort >= 1 && allSetting.routerosNatPort <= 65535)) {
      missing.add('port');
      labels.push(t('pages.settings.routerosNatPort'));
    }
    if (!allSetting.routerosNatUsername.trim()) {
      missing.add('username');
      labels.push(t('pages.settings.routerosNatUsername'));
    }
    if (!hasEffectivePassword) {
      missing.add('password');
      labels.push(t('pages.settings.routerosNatPassword'));
    }

    setMissingFields(missing);
    if (missing.size > 0) {
      setResult({
        success: false,
        msg: t('pages.settings.routerosNatMissingFields', {
          fields: labels.join(', '),
          defaultValue: 'Please fill in the required fields first: {fields}',
        }),
      });
      return false;
    }
    return true;
  }, [
    allSetting.routerosNatHost,
    allSetting.routerosNatPort,
    allSetting.routerosNatUsername,
    hasEffectivePassword,
    t,
  ]);

  const formatRouterosError = useCallback(
    (raw?: string): string => {
      const text = (raw || '').trim();
      const lower = text.toLowerCase();
      if (lower === 'not_configured' || lower.includes('not_configured')) {
        return t('pages.settings.routerosErrNotConfigured', {
          defaultValue:
            'RouterOS API is not configured yet. Enter your RouterOS API credentials in the Connection & NAT tab and save.',
        });
      }
      if (lower === 'unreachable' || lower.includes('(unreachable)')) {
        return t('pages.settings.routerosErrUnreachable', {
          defaultValue:
            'RouterOS API is unreachable. Check the private Host IP, API Port (8728), /ip/service api, and RouterOS input firewall.',
        });
      }
      if (lower === 'authentication_failed' || lower.includes('(authentication_failed)')) {
        return t('pages.settings.routerosErrAuth', {
          defaultValue: 'Authentication failed. Check the RouterOS API username and password.',
        });
      }
      if (lower === 'permission_denied' || lower.includes('(permission_denied)')) {
        return t('pages.settings.routerosErrPerm', {
          defaultValue:
            'Permission denied. Grant read,write,api,policy,test,ftp policies to the RouterOS API user.',
        });
      }
      if (lower === 'invalid_configuration' || lower.includes('(invalid_configuration)')) {
        return t('pages.settings.routerosErrInvalidCfg', {
          defaultValue:
            'Invalid RouterOS API configuration. Host must be a private IP address (e.g. 172.16.10.1) with valid username and password.',
        });
      }
      return text || t('pages.settings.requestFailed');
    },
    [t],
  );

  const [rules, setRules] = useState<ManagedNatRule[]>([]);
  const [rulesLoading, setRulesLoading] = useState(false);
  const [cleanupLoading, setCleanupLoading] = useState(false);
  const [rulesResult, setRulesResult] = useState<ActionResult | null>(null);

  const [diagLoading, setDiagLoading] = useState(false);
  const [diagResult, setDiagResult] = useState<DiagnosticsResult | null>(null);
  const [diagError, setDiagError] = useState<string | null>(null);

  const cliSnippets = useMemo(() => {
    const user = (allSetting.routerosNatUsername || 'mikrozia-nat').trim() || 'mikrozia-nat';
    const port = allSetting.routerosNatPort > 0 ? allSetting.routerosNatPort : 8728;
    const subnet = subnetHint(allSetting.routerosNatTargetIP || allSetting.routerosNatHost);
    return {
      userCmd: `/user/group/add name=mikrozia-nat policy=read,write,api,policy,test,ftp\n/user/add name=${user} group=mikrozia-nat password="CHANGE_ME_STRONG_PASSWORD"`,
      apiCmd: `/ip/service/set api disabled=no port=${port} address=${subnet}`,
      firewallCmd: `/ip/firewall/filter/add chain=input action=accept protocol=tcp dst-port=${port} src-address=${subnet} place-before=0 comment="Allow Mikrozia container API"`,
      verifyCmd: `/ip/firewall/nat/print where comment~"^mikrozia:managed:"`,
    };
  }, [
    allSetting.routerosNatHost,
    allSetting.routerosNatPort,
    allSetting.routerosNatTargetIP,
    allSetting.routerosNatUsername,
  ]);

  const loadRules = useCallback(async () => {
    setRulesLoading(true);
    setRulesResult(null);
    try {
      const res = (await HttpUtil.get('/panel/api/setting/routerosNatRules', undefined, {
        silent: true,
      })) as { success?: boolean; msg?: string; obj?: ManagedNatRule[] };
      if (res?.success && Array.isArray(res.obj)) {
        setRules(res.obj);
      } else {
        setRules([]);
        setRulesResult({
          success: false,
          msg: formatRouterosError(res?.msg),
        });
      }
    } catch (e: unknown) {
      setRules([]);
      setRulesResult({
        success: false,
        msg: formatRouterosError(e instanceof Error ? e.message : undefined),
      });
    } finally {
      setRulesLoading(false);
    }
  }, [formatRouterosError]);

  async function handleCleanupOrphans() {
    setCleanupLoading(true);
    setRulesResult(null);
    try {
      const res = (await HttpUtil.post('/panel/api/setting/cleanupRouterosNat', undefined, {
        silent: true,
      })) as { success?: boolean; msg?: string; obj?: { removed?: number } };
      if (res?.success) {
        const removed = res.obj?.removed ?? 0;
        setRulesResult({
          success: true,
          msg: `${t('pages.settings.routerosNatCleanupSuccess')} (${removed})`,
        });
        await loadRules();
        void queryClient.invalidateQueries({ queryKey: keys.server.routerOSStatus() });
      } else {
        setRulesResult({
          success: false,
          msg: formatRouterosError(res?.msg),
        });
      }
    } catch (e: unknown) {
      setRulesResult({
        success: false,
        msg: formatRouterosError(e instanceof Error ? e.message : undefined),
      });
    } finally {
      setCleanupLoading(false);
    }
  }

  async function handleDetectIp() {
    setDetectLoading(true);
    try {
      const res = (await HttpUtil.get('/panel/api/setting/detectContainerIp')) as {
        success?: boolean;
        obj?: { ip?: string };
      };
      const ip = res?.obj?.ip?.trim() ?? '';
      if (ip) {
        updateSetting({ routerosNatTargetIP: ip });
      } else {
        setResult({
          success: false,
          msg: t('pages.settings.routerosNatDetectFailed'),
        });
      }
    } catch (e: unknown) {
      setResult({
        success: false,
        msg: e instanceof Error ? e.message : t('pages.settings.requestFailed'),
      });
    } finally {
      setDetectLoading(false);
    }
  }

  async function handleDetectWanInterface() {
    if (!validateConnectionFields()) return;
    setDetectWanLoading(true);
    setResult(null);
    try {
      const res = (await HttpUtil.post(
        '/panel/api/setting/detectRouterosWanInterface',
        {
          host: allSetting.routerosNatHost.trim(),
          port: allSetting.routerosNatPort,
          username: allSetting.routerosNatUsername.trim(),
          password: allSetting.routerosNatPassword,
        },
        { silent: true },
      )) as { success?: boolean; msg?: string; obj?: { interface?: string } };
      const iface = res?.obj?.interface?.trim() ?? '';
      if (res?.success && iface) {
        updateSetting({ routerosNatInInterface: iface });
        setResult({
          success: true,
          msg: t('pages.settings.routerosNatDetectWanSuccess', {
            iface,
            defaultValue: 'Detected WAN interface: {iface}',
          }),
        });
      } else {
        setResult({
          success: false,
          msg: formatRouterosError(res?.msg) || t('pages.settings.routerosNatDetectWanFailed'),
        });
      }
    } catch (e: unknown) {
      setResult({
        success: false,
        msg: e instanceof Error ? e.message : t('pages.settings.requestFailed'),
      });
    } finally {
      setDetectWanLoading(false);
    }
  }

  async function handleTestConnection() {
    if (!validateConnectionFields()) return;
    setTestLoading(true);
    setResult(null);
    setHealth(null);
    try {
      const res = (await HttpUtil.post(
        '/panel/api/setting/testRouterosNat',
        {
          host: allSetting.routerosNatHost.trim(),
          port: allSetting.routerosNatPort,
          username: allSetting.routerosNatUsername.trim(),
          password: allSetting.routerosNatPassword,
        },
        { silent: true },
      )) as { success?: boolean; msg?: string; obj?: TestNatObj };

      if (res?.success) {
        setHealth(res.obj ?? null);
        const autoPatch: Partial<AllSetting> = {};
        if (!allSetting.routerosNatTargetIP.trim() && res.obj?.detectedTargetIP) {
          autoPatch.routerosNatTargetIP = res.obj.detectedTargetIP;
        }
        if (Object.keys(autoPatch).length > 0) {
          updateSetting(autoPatch);
        }
        setResult({
          success: true,
          msg: t('pages.settings.routerosNatTestSuccess'),
        });
      } else {
        setResult({
          success: false,
          msg: formatRouterosError(res?.msg),
        });
      }
    } catch (e: unknown) {
      setResult({
        success: false,
        msg: e instanceof Error ? e.message : t('pages.settings.requestFailed'),
      });
    } finally {
      setTestLoading(false);
    }
  }

  async function handleSyncAll() {
    if (!validateConnectionFields()) return;
    setSyncLoading(true);
    setResult(null);
    try {
      const res = (await HttpUtil.post(
        '/panel/api/setting/syncRouterosNat',
        {
          host: allSetting.routerosNatHost.trim(),
          port: allSetting.routerosNatPort,
          username: allSetting.routerosNatUsername.trim(),
          password: allSetting.routerosNatPassword,
          targetIP: allSetting.routerosNatTargetIP.trim(),
          inInterface: allSetting.routerosNatInInterface.trim(),
          forceEnable: allSetting.routerosNatEnable,
        },
        { silent: true },
      )) as { success?: boolean; msg?: string; obj?: SyncNatObj };

      if (res?.success) {
        const synced = res.obj?.synced ?? 0;
        const msg = `${t('pages.settings.routerosNatSyncSuccess')} (${synced})`;
        setResult({ success: true, msg });
        setRulesResult({ success: true, msg });
        void queryClient.invalidateQueries({ queryKey: keys.server.routerOSStatus() });
        if (activeSubTab === '2') {
          await loadRules();
        }
      } else {
        const msg = formatRouterosError(res?.msg) || t('pages.settings.routerosNatSyncPartial');
        setResult({ success: false, msg });
        setRulesResult({ success: false, msg });
      }
    } catch (e: unknown) {
      const msg = formatRouterosError(e instanceof Error ? e.message : undefined);
      setResult({ success: false, msg });
      setRulesResult({ success: false, msg });
    } finally {
      setSyncLoading(false);
    }
  }

  const loadDiagnostics = useCallback(async () => {
    setDiagLoading(true);
    setDiagError(null);
    try {
      const res = (await HttpUtil.get('/panel/api/setting/routerosDiagnostics', undefined, {
        silent: true,
      })) as { success?: boolean; msg?: string; obj?: DiagnosticsResult };
      if (res?.success && res.obj) {
        setDiagResult(res.obj);
      } else {
        setDiagResult(null);
        setDiagError(formatRouterosError(res?.msg));
      }
    } catch (e: unknown) {
      setDiagResult(null);
      setDiagError(formatRouterosError(e instanceof Error ? e.message : undefined));
    } finally {
      setDiagLoading(false);
    }
  }, [formatRouterosError]);

  function handleSyncServices() {
    if (!validateConnectionFields()) return;
    modal.confirm({
      title: t('pages.settings.routerosNatServicesConfirmTitle'),
      content: t('pages.settings.routerosNatServicesConfirmDesc', {
        webPort: allSetting.webPort,
        subPort: allSetting.subPort,
      }),
      okText: t('confirm'),
      cancelText: t('cancel'),
      onOk: async () => {
        setSyncServicesLoading(true);
        setResult(null);
        try {
          const res = (await HttpUtil.post(
            '/panel/api/setting/syncRouterosServices',
            {
              host: allSetting.routerosNatHost.trim(),
              port: allSetting.routerosNatPort,
              username: allSetting.routerosNatUsername.trim(),
              password: allSetting.routerosNatPassword,
              targetIP: allSetting.routerosNatTargetIP.trim(),
              inInterface: allSetting.routerosNatInInterface.trim(),
              forceEnable: allSetting.routerosNatEnable && allSetting.routerosNatManageServices,
            },
            { silent: true },
          )) as { success?: boolean; msg?: string; obj?: SyncNatObj };
          if (res?.success) {
            const synced = res.obj?.synced ?? 0;
            setResult({
              success: true,
              msg: `${t('pages.settings.routerosNatServicesSyncSuccess')} (${synced})`,
            });
          } else {
            setResult({
              success: false,
              msg: formatRouterosError(res?.msg) || t('pages.settings.routerosNatSyncPartial'),
            });
          }
        } catch (e: unknown) {
          setResult({
            success: false,
            msg: e instanceof Error ? e.message : t('pages.settings.requestFailed'),
          });
        } finally {
          setSyncServicesLoading(false);
        }
      },
    });
  }

  function diagCheckTitle(key: string): string {
    switch (key) {
      case 'disk':
        return t('pages.settings.routerosDiagDisk');
      case 'veth':
        return t('pages.settings.routerosDiagVeth');
      case 'gateway':
        return t('pages.settings.routerosDiagGateway');
      case 'masquerade':
        return t('pages.settings.routerosDiagMasquerade');
      case 'conflicts':
        return t('pages.settings.routerosDiagConflicts');
      case 'stale_nat':
        return t('pages.settings.routerosDiagStaleNat');
      case 'services':
        return t('pages.settings.routerosDiagServices');
      case 'conntrack':
        return t('pages.settings.routerosDiagConntrack');
      case 'hardware':
        return t('pages.settings.routerosDiagHardware');
      default:
        return key;
    }
  }

  const ruleColumns = useMemo<TableColumnsType<ManagedNatRule>>(
    () => [
      {
        title: t('pages.settings.routerosNatColInbound'),
        dataIndex: 'inboundId',
        key: 'inboundId',
        width: 100,
        render: (id: number, row: ManagedNatRule) =>
          row.service ? (
            <Tag color="purple">
              {row.service === 'panel'
                ? t('pages.settings.routerosNatServicePanel')
                : t('pages.settings.routerosNatServiceSub')}
            </Tag>
          ) : (
            <Tag>#{id}</Tag>
          ),
      },
      {
        title: t('protocol'),
        dataIndex: 'protocol',
        key: 'protocol',
        width: 90,
        render: (p: string) => <Tag color="blue">{p.toUpperCase()}</Tag>,
      },
      {
        title: t('pages.settings.routerosNatColPort'),
        dataIndex: 'dstPort',
        key: 'dstPort',
        width: 90,
      },
      {
        title: t('pages.settings.routerosNatColTarget'),
        key: 'target',
        render: (_: unknown, row: ManagedNatRule) => `${row.toAddress}:${row.toPort}`,
      },
      {
        title: t('pages.settings.routerosNatColMatch'),
        key: 'match',
        render: (_: unknown, row: ManagedNatRule) =>
          row.inInterface ? `in:${row.inInterface}` : row.dstAddressType || 'local',
      },
      {
        title: t('status'),
        dataIndex: 'disabled',
        key: 'disabled',
        width: 110,
        render: (disabled: boolean) => (
          <Tag color={disabled ? 'error' : 'success'}>
            {disabled ? t('disabled') : t('enabled')}
          </Tag>
        ),
      },
      {
        title: t('pages.settings.routerosNatColTraffic'),
        key: 'traffic',
        render: (_: unknown, row: ManagedNatRule) =>
          `${SizeFormatter.sizeFormat(row.bytes)} (${row.packets.toLocaleString()} pkts)`,
      },
    ],
    [t],
  );

  const [searchParams, setSearchParams] = useSearchParams();
  const [selectedSubTab, setSelectedSubTab] = useState<string>('1');
  const subParam = searchParams.get('sub');
  const activeSubTab = subParam === 'update' ? '5' : subParam === 'rules' ? '2' : selectedSubTab;

  return (
    <>
      {modalContextHolder}
      <Tabs
        activeKey={activeSubTab}
        onChange={(key) => {
          setSelectedSubTab(key);
          if (searchParams.has('sub')) {
            const next = new URLSearchParams(searchParams);
            next.delete('sub');
            setSearchParams(next, { replace: true });
          }
          if (key === '2') {
            void loadRules();
          } else if (key === '4' && !diagResult && !diagLoading) {
            void loadDiagnostics();
          }
        }}
        items={[
          {
            key: '1',
            label: catTabLabel(
              <SettingOutlined aria-hidden />,
              t('pages.settings.routerosNatTabSettings'),
              isMobile,
            ),
            children: (
              <>
                {rosStatus && (
                  <Card size="small" style={{ marginBottom: 16 }}>
                    <Space
                      wrap
                      align="center"
                      style={{ width: '100%', justifyContent: 'space-between' }}
                    >
                      <Space wrap align="center" size={8}>
                        <Typography.Text strong>
                          {t('pages.settings.routerosLiveStatusTitle', {
                            defaultValue: 'RouterOS API Status',
                          })}
                        </Typography.Text>
                        <Tag
                          color={
                            rosStatus.state === 'connected'
                              ? 'success'
                              : rosStatus.state === 'connecting'
                                ? 'processing'
                                : rosStatus.state === 'not_configured'
                                  ? 'default'
                                  : 'error'
                          }
                        >
                          {rosStatus.state === 'connected'
                            ? t('pages.settings.routerosStateConnected', {
                                defaultValue: 'Connected',
                              })
                            : rosStatus.state === 'connecting'
                              ? t('pages.settings.routerosStateConnecting', {
                                  defaultValue: 'Connecting…',
                                })
                              : rosStatus.state === 'not_configured'
                                ? t('pages.settings.routerosStateNotConfigured', {
                                    defaultValue: 'Not Configured',
                                  })
                                : t('pages.settings.routerosStateError', {
                                    defaultValue: 'Disconnected',
                                  })}
                        </Tag>
                        {rosStatus.state === 'connected' &&
                          (rosStatus.boardName || rosStatus.version) && (
                            <Typography.Text type="secondary">
                              {[rosStatus.boardName, rosStatus.version].filter(Boolean).join(' · ')}
                            </Typography.Text>
                          )}
                      </Space>
                      {rosStatus.state === 'connected' && rosStatus.managedNat && (
                        <Space wrap size={6}>
                          <Tag color="blue">
                            {t('pages.settings.routerosNatSummaryManaged', {
                              count: rosStatus.managedNat.ruleCount,
                              defaultValue: 'Managed: {count}',
                            })}
                          </Tag>
                          {rosStatus.managedNat.missingCount > 0 && (
                            <Tag color="warning">
                              {t('pages.settings.routerosNatSummaryMissing', {
                                count: rosStatus.managedNat.missingCount,
                                defaultValue: 'Missing: {count}',
                              })}
                            </Tag>
                          )}
                          {rosStatus.managedNat.orphanCount > 0 && (
                            <Tag color="error">
                              {t('pages.settings.routerosNatSummaryOrphaned', {
                                count: rosStatus.managedNat.orphanCount,
                                defaultValue: 'Orphaned: {count}',
                              })}
                            </Tag>
                          )}
                        </Space>
                      )}
                    </Space>
                    {rosStatus.state !== 'connected' &&
                      rosStatus.state !== 'connecting' &&
                      rosStatus.state !== 'not_configured' && (
                        <Typography.Text
                          type="danger"
                          style={{ display: 'block', marginTop: 8, fontSize: 12 }}
                        >
                          {formatRouterosError(rosStatus.state)}
                        </Typography.Text>
                      )}
                  </Card>
                )}

                <Alert
                  type="info"
                  showIcon
                  title={t('pages.settings.routerosNatNoticeTitle')}
                  description={t('pages.settings.routerosNatNoticeDesc')}
                  style={{ marginBottom: 16 }}
                />

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.routerosNatEnable')}
                  description={t('pages.settings.routerosNatEnableDesc')}
                >
                  <Switch
                    checked={allSetting.routerosNatEnable}
                    onChange={(v) => updateSetting({ routerosNatEnable: v })}
                  />
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.routerosNatHost')}
                  description={t('pages.settings.routerosNatHostDesc')}
                >
                  <Input
                    dir="ltr"
                    aria-label={t('pages.settings.routerosNatHost')}
                    status={missingFields.has('host') ? 'error' : undefined}
                    value={allSetting.routerosNatHost}
                    placeholder="172.16.10.1"
                    onChange={(e) => {
                      clearFieldError('host');
                      updateSetting({ routerosNatHost: e.target.value });
                    }}
                    style={{ width: '100%' }}
                  />
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.routerosNatPort')}
                  description={t('pages.settings.routerosNatPortDesc')}
                >
                  <InputNumber
                    aria-label={t('pages.settings.routerosNatPort')}
                    status={missingFields.has('port') ? 'error' : undefined}
                    value={allSetting.routerosNatPort}
                    min={1}
                    max={65535}
                    onChange={onNumber((v) => {
                      clearFieldError('port');
                      updateSetting({ routerosNatPort: v });
                    })}
                    style={{ width: '100%' }}
                  />
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.routerosNatUsername')}
                  description={t('pages.settings.routerosNatUsernameDesc')}
                >
                  <Input
                    dir="ltr"
                    aria-label={t('pages.settings.routerosNatUsername')}
                    status={missingFields.has('username') ? 'error' : undefined}
                    value={allSetting.routerosNatUsername}
                    placeholder="mikrozia-nat"
                    autoComplete="off"
                    onChange={(e) => {
                      clearFieldError('username');
                      updateSetting({ routerosNatUsername: e.target.value });
                    }}
                    style={{ width: '100%' }}
                  />
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.routerosNatPassword')}
                  badge={
                    allSetting.hasRouterosNatPassword && !allSetting.clearRouterosNatPassword ? (
                      <Tag color="success" style={{ marginInlineEnd: 0 }}>
                        {t('pages.settings.routerosNatPasswordSavedBadge', {
                          defaultValue: 'Saved',
                        })}
                      </Tag>
                    ) : undefined
                  }
                  description={
                    allSetting.hasRouterosNatPassword && !allSetting.clearRouterosNatPassword
                      ? t('pages.settings.routerosNatPasswordConfigured')
                      : t('pages.settings.routerosNatPasswordDesc')
                  }
                >
                  <SecretInput
                    status={missingFields.has('password') ? 'error' : undefined}
                    value={allSetting.routerosNatPassword}
                    configured={allSetting.hasRouterosNatPassword}
                    clearArmed={allSetting.clearRouterosNatPassword}
                    placeholder={t('pages.settings.routerosNatPasswordPlaceholder')}
                    onChange={(v) => {
                      clearFieldError('password');
                      updateSetting({ routerosNatPassword: v });
                    }}
                    onClearArmedChange={(armed) => {
                      clearFieldError('password');
                      updateSetting({ clearRouterosNatPassword: armed });
                    }}
                  />
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.routerosNatTargetIP')}
                  description={t('pages.settings.routerosNatTargetIPDesc')}
                >
                  <Space.Compact style={{ width: '100%' }}>
                    <Input
                      dir="ltr"
                      aria-label={t('pages.settings.routerosNatTargetIP')}
                      value={allSetting.routerosNatTargetIP}
                      placeholder="172.16.10.2"
                      onChange={(e) => updateSetting({ routerosNatTargetIP: e.target.value })}
                    />
                    <Button
                      icon={<RadarChartOutlined aria-hidden />}
                      loading={detectLoading}
                      onClick={handleDetectIp}
                    >
                      {t('pages.settings.routerosNatDetectIP')}
                    </Button>
                  </Space.Compact>
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.routerosNatInInterface')}
                  description={t('pages.settings.routerosNatInInterfaceDesc')}
                >
                  <Space.Compact style={{ width: '100%' }}>
                    <Input
                      dir="ltr"
                      aria-label={t('pages.settings.routerosNatInInterface')}
                      value={allSetting.routerosNatInInterface}
                      placeholder="ether1 / pppoe-out1"
                      onChange={(e) => updateSetting({ routerosNatInInterface: e.target.value })}
                    />
                    <Button
                      icon={<RadarChartOutlined aria-hidden />}
                      loading={detectWanLoading}
                      onClick={handleDetectWanInterface}
                    >
                      {t('pages.settings.routerosNatDetectIP')}
                    </Button>
                  </Space.Compact>
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.routerosContainerComment')}
                  description={t('pages.settings.routerosContainerCommentDesc')}
                >
                  <Input
                    dir="ltr"
                    value={allSetting.routerosContainerComment}
                    placeholder="[Mikrozia:container] Container"
                    onChange={(e) => updateSetting({ routerosContainerComment: e.target.value })}
                    style={{ width: '100%' }}
                  />
                </SettingListItem>

                <SettingListItem
                  paddings="small"
                  title={t('pages.settings.routerosNatManageServices')}
                  description={t('pages.settings.routerosNatManageServicesDesc')}
                >
                  <Switch
                    checked={allSetting.routerosNatManageServices}
                    disabled={!allSetting.routerosNatEnable}
                    onChange={(v) => updateSetting({ routerosNatManageServices: v })}
                  />
                </SettingListItem>

                <Space orientation="vertical" size={12} style={{ width: '100%', marginTop: 16 }}>
                  <Space wrap>
                    <Button
                      type="primary"
                      icon={<ApiOutlined aria-hidden />}
                      loading={testLoading}
                      onClick={handleTestConnection}
                    >
                      {t('pages.settings.routerosNatTestConnection')}
                    </Button>
                    <Button
                      icon={<SyncOutlined aria-hidden />}
                      loading={syncLoading}
                      disabled={!allSetting.routerosNatEnable}
                      onClick={handleSyncAll}
                    >
                      {t('pages.settings.routerosNatSyncAll')}
                    </Button>
                    <Button
                      icon={<SyncOutlined aria-hidden />}
                      loading={syncServicesLoading}
                      disabled={
                        !allSetting.routerosNatEnable || !allSetting.routerosNatManageServices
                      }
                      onClick={handleSyncServices}
                    >
                      {t('pages.settings.routerosNatSyncServices')}
                    </Button>
                  </Space>

                  {result && (
                    <Alert
                      type={result.success ? 'success' : 'error'}
                      title={result.msg}
                      showIcon
                      closable={{ onClose: () => setResult(null) }}
                    />
                  )}

                  {health && (
                    <Descriptions
                      bordered
                      size="small"
                      column={isMobile ? 1 : 2}
                      items={[
                        {
                          key: 'identity',
                          label: t('pages.settings.routerosHealthIdentity'),
                          children: health.identity || '—',
                        },
                        {
                          key: 'version',
                          label: t('pages.settings.routerosHealthVersion'),
                          children:
                            [health.version, health.boardName].filter(Boolean).join(' · ') || '—',
                        },
                        {
                          key: 'disk',
                          label: t('pages.settings.routerosHealthFreeDisk'),
                          children:
                            health.freeHddSpace && health.totalHddSpace
                              ? `${SizeFormatter.sizeFormat(health.freeHddSpace)} / ${SizeFormatter.sizeFormat(health.totalHddSpace)}`
                              : '—',
                        },
                        {
                          key: 'masq',
                          label: t('pages.settings.routerosHealthMasquerade'),
                          children: (
                            <Tag color={health.hasMasquerade ? 'success' : 'warning'}>
                              {health.hasMasquerade
                                ? t('pages.settings.routerosHealthMasqOk')
                                : t('pages.settings.routerosHealthMasqMissing')}
                            </Tag>
                          ),
                        },
                        {
                          key: 'rules',
                          label: t('pages.settings.routerosHealthManagedRules'),
                          children: `${health.managedRules ?? 0} / ${health.natRules ?? 0}`,
                        },
                      ]}
                    />
                  )}
                </Space>
              </>
            ),
          },
          {
            key: '2',
            label: catTabLabel(
              <TableOutlined aria-hidden />,
              t('pages.settings.routerosNatTabRules'),
              isMobile,
            ),
            children: (
              <Space orientation="vertical" size={12} style={{ width: '100%' }}>
                <Space
                  wrap
                  align="center"
                  style={{ width: '100%', justifyContent: 'space-between' }}
                >
                  <Space wrap>
                    <Button
                      icon={<ReloadOutlined aria-hidden />}
                      loading={rulesLoading}
                      onClick={() => void loadRules()}
                    >
                      {t('refresh')}
                    </Button>
                    <Button
                      type="primary"
                      icon={<SyncOutlined aria-hidden />}
                      loading={syncLoading}
                      disabled={!allSetting.routerosNatEnable}
                      onClick={handleSyncAll}
                    >
                      {t('pages.settings.routerosNatSyncAll')}
                    </Button>
                    <Button
                      danger
                      icon={<DeleteOutlined aria-hidden />}
                      loading={cleanupLoading}
                      disabled={!allSetting.routerosNatEnable}
                      onClick={handleCleanupOrphans}
                    >
                      {t('pages.settings.routerosNatCleanupOrphans')}
                    </Button>
                  </Space>
                  {rosStatus?.state === 'connected' && rosStatus.managedNat && (
                    <Space wrap size={6}>
                      <Tag color="blue">
                        {t('pages.settings.routerosNatSummaryManaged', {
                          count: rosStatus.managedNat.ruleCount,
                          defaultValue: 'Managed: {count}',
                        })}
                      </Tag>
                      <Tag color={rosStatus.managedNat.missingCount > 0 ? 'warning' : 'success'}>
                        {t('pages.settings.routerosNatSummaryMissing', {
                          count: rosStatus.managedNat.missingCount,
                          defaultValue: 'Missing: {count}',
                        })}
                      </Tag>
                      <Tag color={rosStatus.managedNat.orphanCount > 0 ? 'error' : 'default'}>
                        {t('pages.settings.routerosNatSummaryOrphaned', {
                          count: rosStatus.managedNat.orphanCount,
                          defaultValue: 'Orphaned: {count}',
                        })}
                      </Tag>
                    </Space>
                  )}
                </Space>

                {rulesResult && (
                  <Alert
                    type={rulesResult.success ? 'success' : 'error'}
                    title={rulesResult.msg}
                    showIcon
                    action={
                      !rulesResult.success ? (
                        <Button size="small" onClick={() => setSelectedSubTab('1')}>
                          {t('pages.settings.routerosNatTabSettings')}
                        </Button>
                      ) : undefined
                    }
                    closable={{ onClose: () => setRulesResult(null) }}
                  />
                )}

                <Table<ManagedNatRule>
                  rowKey="id"
                  size="small"
                  loading={rulesLoading}
                  columns={ruleColumns}
                  dataSource={rules}
                  pagination={false}
                  scroll={{ x: 'max-content' }}
                  locale={{ emptyText: t('pages.settings.routerosNatNoRules') }}
                />
              </Space>
            ),
          },
          {
            key: '3',
            label: catTabLabel(
              <BookOutlined aria-hidden />,
              t('pages.settings.routerosNatTabGuide'),
              isMobile,
            ),
            children: (
              <Space orientation="vertical" size={12} style={{ width: '100%' }}>
                <Typography.Text strong>
                  {t('pages.settings.routerosNatGuideStep1Title')}
                </Typography.Text>
                <Typography.Text type="secondary">
                  {t('pages.settings.routerosNatGuideStep1Desc')}
                </Typography.Text>
                <Alert
                  type="warning"
                  showIcon
                  title={t('pages.settings.routerosNatPasswordCharsWarnTitle', {
                    defaultValue: 'RouterOS CLI password rule',
                  })}
                  description={
                    <Space orientation="vertical" size={6} style={{ width: '100%' }}>
                      <Typography.Text>
                        {t('pages.settings.routerosNatPasswordCharsAvoid', {
                          defaultValue:
                            'Do NOT use these characters inside double quotes in RouterOS Terminal ($ is expanded as a script variable):',
                        })}
                      </Typography.Text>
                      <Space wrap size={6} style={{ direction: 'ltr' }}>
                        {['$', '"', '\\', '[', ']', '?', 'Space'].map((ch) => (
                          <Tag
                            key={ch}
                            color="error"
                            style={{ marginInlineEnd: 0, fontFamily: 'monospace' }}
                          >
                            {ch}
                          </Tag>
                        ))}
                      </Space>
                      <Typography.Text>
                        {t('pages.settings.routerosNatPasswordCharsSafe', {
                          defaultValue: 'Use A–Z, a–z, 0–9, and safe symbols:',
                        })}
                      </Typography.Text>
                      <Space wrap size={6} style={{ direction: 'ltr' }}>
                        {['@', '#', '%', '^', '_', '-', '.', '!'].map((ch) => (
                          <Tag
                            key={ch}
                            color="success"
                            style={{ marginInlineEnd: 0, fontFamily: 'monospace' }}
                          >
                            {ch}
                          </Tag>
                        ))}
                      </Space>
                    </Space>
                  }
                />
                <Typography.Paragraph
                  copyable={{ text: cliSnippets.userCmd }}
                  code
                  style={{
                    whiteSpace: 'pre-wrap',
                    direction: 'ltr',
                    textAlign: 'left',
                    margin: 0,
                  }}
                >
                  {cliSnippets.userCmd}
                </Typography.Paragraph>

                <Typography.Text strong>
                  {t('pages.settings.routerosNatGuideStep2Title')}
                </Typography.Text>
                <Typography.Text type="secondary">
                  {t('pages.settings.routerosNatGuideStep2Desc')}
                </Typography.Text>
                <Typography.Paragraph
                  copyable={{ text: cliSnippets.apiCmd }}
                  code
                  style={{
                    whiteSpace: 'pre-wrap',
                    direction: 'ltr',
                    textAlign: 'left',
                    margin: 0,
                  }}
                >
                  {cliSnippets.apiCmd}
                </Typography.Paragraph>
                <Typography.Paragraph
                  copyable={{ text: cliSnippets.firewallCmd }}
                  code
                  style={{
                    whiteSpace: 'pre-wrap',
                    direction: 'ltr',
                    textAlign: 'left',
                    margin: 0,
                  }}
                >
                  {cliSnippets.firewallCmd}
                </Typography.Paragraph>

                <Typography.Text strong>
                  {t('pages.settings.routerosNatGuideStep4Title')}
                </Typography.Text>
                <Typography.Text type="secondary">
                  {t('pages.settings.routerosNatGuideStep4Desc')}
                </Typography.Text>
                <Typography.Paragraph
                  copyable={{ text: cliSnippets.verifyCmd }}
                  code
                  style={{
                    whiteSpace: 'pre-wrap',
                    direction: 'ltr',
                    textAlign: 'left',
                    margin: 0,
                  }}
                >
                  {cliSnippets.verifyCmd}
                </Typography.Paragraph>
              </Space>
            ),
          },
          {
            key: '4',
            label: catTabLabel(
              <SafetyCertificateOutlined aria-hidden />,
              t('pages.settings.routerosNatTabDiagnostics'),
              isMobile,
            ),
            children: (
              <Space orientation="vertical" size={12} style={{ width: '100%' }}>
                <Alert
                  type="info"
                  showIcon
                  title={t('pages.settings.routerosDiagTitle')}
                  description={t('pages.settings.routerosDiagDesc')}
                />
                <Space wrap align="center">
                  <Button
                    type="primary"
                    icon={<SafetyCertificateOutlined aria-hidden />}
                    loading={diagLoading}
                    onClick={() => void loadDiagnostics()}
                  >
                    {t('pages.settings.routerosDiagRun')}
                  </Button>
                  {diagResult?.checks && diagResult.checks.length > 0 && (
                    <Space size={6} wrap>
                      <Tag color="success">
                        {t('pages.settings.routerosDiagSummaryOk')}:{' '}
                        {diagResult.checks.filter((c) => c.status === 'ok').length}
                      </Tag>
                      <Tag color="warning">
                        {t('pages.settings.routerosDiagSummaryWarn')}:{' '}
                        {diagResult.checks.filter((c) => c.status === 'warn').length}
                      </Tag>
                      <Tag color="error">
                        {t('pages.settings.routerosDiagSummaryError')}:{' '}
                        {diagResult.checks.filter((c) => c.status === 'error').length}
                      </Tag>
                    </Space>
                  )}
                </Space>
                {diagError && (
                  <Alert
                    type="error"
                    showIcon
                    title={diagError}
                    action={
                      <Button size="small" onClick={() => setSelectedSubTab('1')}>
                        {t('pages.settings.routerosNatTabSettings')}
                      </Button>
                    }
                    closable={{ onClose: () => setDiagError(null) }}
                  />
                )}
                {diagResult?.checks &&
                  diagResult.checks.length > 0 &&
                  (
                    [
                      {
                        title: t('pages.settings.routerosDiagGroupSystem'),
                        keys: ['disk', 'conntrack', 'hardware'],
                      },
                      {
                        title: t('pages.settings.routerosDiagGroupNetwork'),
                        keys: ['veth', 'gateway', 'masquerade'],
                      },
                      {
                        title: t('pages.settings.routerosDiagGroupPorts'),
                        keys: ['conflicts', 'stale_nat', 'services'],
                      },
                    ] as const
                  ).map((group) => {
                    const items = diagResult.checks.filter((c) =>
                      (group.keys as readonly string[]).includes(c.key),
                    );
                    if (items.length === 0) return null;
                    return (
                      <Card key={group.title} size="small" title={group.title}>
                        <Space orientation="vertical" size={8} style={{ width: '100%' }}>
                          {items.map((c) => (
                            <Alert
                              key={c.key}
                              type={
                                c.status === 'ok'
                                  ? 'success'
                                  : c.status === 'warn'
                                    ? 'warning'
                                    : 'error'
                              }
                              showIcon
                              title={diagCheckTitle(c.key)}
                              description={c.detail}
                            />
                          ))}
                        </Space>
                      </Card>
                    );
                  })}
              </Space>
            ),
          },
          {
            key: '5',
            label: catTabLabel(
              <CloudDownloadOutlined aria-hidden />,
              t('pages.settings.routerosNatTabUpdates'),
              isMobile,
            ),
            children: <RouterosUpdatePane />,
          },
        ]}
      />
    </>
  );
}
