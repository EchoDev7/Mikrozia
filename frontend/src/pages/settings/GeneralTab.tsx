import { useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate, useSearchParams } from 'react-router';
import {
  Alert,
  Button,
  Card,
  Checkbox,
  Input,
  InputNumber,
  Select,
  Space,
  Switch,
  Tabs,
  Tag,
  Typography,
} from 'antd';
import {
  AimOutlined,
  ApartmentOutlined,
  BellOutlined,
  CheckOutlined,
  ClockCircleOutlined,
  CopyOutlined,
  GlobalOutlined,
  PlusOutlined,
  RadarChartOutlined,
  SafetyCertificateOutlined,
  SettingOutlined,
  ThunderboltOutlined,
  UndoOutlined,
} from '@ant-design/icons';
import type { RealityScanResult } from '@/generated/types';
import type { AllSetting } from '@/models/setting';
import { isOutboundProtocol } from '@/schemas/primitives';
import { HttpUtil, LanguageManager } from '@/utils';
import { onNumber } from '@/utils/onNumber';
import { DefaultSettingTag, SettingListItem } from '@/components/ui';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import { catTabLabel } from './catTabLabel';
import CertificatesPane from './CertificatesPane';
import { sanitizePath } from './uriPath';
import SecretInput from './SecretInput';

interface ApiMsg<T = unknown> {
  success?: boolean;
  msg?: string;
  obj?: T;
}

interface GeneralTabProps {
  allSetting: AllSetting;
  updateSetting: (patch: Partial<AllSetting>) => void;
}

const WEAK_BASE_PATHS = new Set([
  '/',
  '/panel/',
  '/admin/',
  '/x-ui/',
  '/3x-ui/',
  '/mikrozia/',
  '/login/',
]);

function normalizeBasePathDisplay(raw: string): string {
  const trimmed = (raw || '').trim();
  if (!trimmed || trimmed === '/') return '/';
  const withLead = trimmed.startsWith('/') ? trimmed : `/${trimmed}`;
  return withLead.endsWith('/') ? withLead : `${withLead}/`;
}

function isWeakBasePath(raw: string): boolean {
  return WEAK_BASE_PATHS.has(normalizeBasePathDisplay(raw).toLowerCase());
}

function generateRandomBasePath(length = 12): string {
  const alphabet = 'abcdefghijklmnopqrstuvwxyz0123456789';
  const bytes = new Uint8Array(length);
  if (typeof crypto !== 'undefined' && typeof crypto.getRandomValues === 'function') {
    crypto.getRandomValues(bytes);
  } else {
    for (let i = 0; i < length; i++) bytes[i] = Math.floor(Math.random() * 256);
  }
  let token = '';
  for (let i = 0; i < length; i++) {
    token += alphabet[bytes[i] % alphabet.length];
  }
  return `/${token}/`;
}

function generateRandomPort(avoidPorts: number[] = []): number {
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
  return 48291;
}

function isUsableDomainHost(host: string): boolean {
  const h = host.trim().toLowerCase();
  if (!h || h === 'localhost' || !h.includes('.')) return false;
  // Reject IPv4 literals and bracketed/colon IPv6 literals.
  if (/^\d{1,3}(\.\d{1,3}){3}$/.test(h) || h.includes(':')) return false;
  return true;
}

const DEFAULT_TRUSTED_PROXY_CIDRS = '127.0.0.1/32,::1/128';
const CONTAINER_BRIDGE_CIDRS = ['172.17.0.0/16'];
const PRIVATE_LAN_CIDRS = ['10.0.0.0/8', '172.16.0.0/12', '192.168.0.0/16'];
const CLOUDFLARE_IPV4_CIDRS = [
  '173.245.48.0/20',
  '103.21.244.0/22',
  '103.22.200.0/22',
  '103.31.4.0/22',
  '141.101.64.0/18',
  '108.162.192.0/18',
  '190.93.240.0/20',
  '188.114.96.0/20',
  '197.234.240.0/22',
  '198.41.128.0/17',
  '162.158.0.0/15',
  '104.16.0.0/13',
  '104.24.0.0/14',
  '172.64.0.0/13',
  '131.0.72.0/22',
];

function mergeTrustedProxyCidrs(current: string, additions: string[]): string {
  const existing = (current || '')
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean);
  const seen = new Set(existing.map((item) => item.toLowerCase()));
  for (const cidr of additions) {
    const normalized = cidr.trim();
    if (!normalized) continue;
    if (!seen.has(normalized.toLowerCase())) {
      seen.add(normalized.toLowerCase());
      existing.push(normalized);
    }
  }
  return existing.join(',');
}

function hasWildcardTrustedProxyCidr(raw: string): boolean {
  return (raw || '')
    .split(',')
    .map((item) => item.trim().toLowerCase())
    .some((item) => item === '0.0.0.0/0' || item === '::/0');
}

const DEFAULT_REALITY_SCAN_CANDIDATES =
  'www.cloudflare.com:443,www.microsoft.com:443,www.amazon.com:443,aws.amazon.com:443,www.samsung.com:443,www.nvidia.com:443,www.amd.com:443,www.intel.com:443,www.sony.com:443,dl.google.com:443';

type RealityDiscoverMode = 'strict' | 'clean' | 'raw';

type RealityDiscoverResultItem = RealityScanResult & {
  sameSubnet?: boolean;
  famous?: boolean;
};

interface RealityAutoDiscoverResponse {
  publicIP: string;
  subnetCIDR: string;
  source: 'subnet' | 'fallback' | string;
  mode?: RealityDiscoverMode | string;
  candidates: string[];
  results: RealityDiscoverResultItem[];
}

interface RealityScanSummaryState {
  mode: 'discover' | 'benchmark';
  source?: string;
  subnetCIDR?: string;
  candidates: string[];
  results: RealityDiscoverResultItem[];
}

function mergeRealityCandidates(current: string, additions: string[]): string {
  const existing = (current || '')
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean);
  const seen = new Set(existing.map((item) => item.toLowerCase()));
  for (const cand of additions) {
    const normalized = cand.trim();
    if (!normalized) continue;
    if (!seen.has(normalized.toLowerCase())) {
      seen.add(normalized.toLowerCase());
      existing.push(normalized);
    }
  }
  return existing.join(',');
}

function toggleRealityCandidate(current: string, target: string): string {
  const normalizedTarget = target.trim();
  if (!normalizedTarget) return current;
  const existing = (current || '')
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean);
  const targetLower = normalizedTarget.toLowerCase();
  if (existing.some((item) => item.toLowerCase() === targetLower)) {
    return existing.filter((item) => item.toLowerCase() !== targetLower).join(',');
  }
  return [...existing, normalizedTarget].join(',');
}

export default function GeneralTab({ allSetting, updateSetting }: GeneralTabProps) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { isMobile } = useMediaQuery();

  const [lang, setLang] = useState<string>(() => LanguageManager.getLanguage());
  const [inboundOptions, setInboundOptions] = useState<{ label: string; value: string }[]>([]);
  const [outboundTagList, setOutboundTagList] = useState<string[]>([]);
  const [balancerTagList, setBalancerTagList] = useState<string[]>([]);
  const [discoveringReality, setDiscoveringReality] = useState(false);
  const [benchmarkingReality, setBenchmarkingReality] = useState(false);
  const [realityDiscoverMode, setRealityDiscoverMode] = useState<RealityDiscoverMode>('strict');
  const [realityIncludeFamous, setRealityIncludeFamous] = useState(true);
  const [realityScanSummary, setRealityScanSummary] = useState<RealityScanSummaryState | null>(
    null,
  );
  const [realityScanError, setRealityScanError] = useState<string | null>(null);
  const [testingWebhook, setTestingWebhook] = useState(false);
  const [testingLdap, setTestingLdap] = useState(false);
  const [ldapTestResult, setLdapTestResult] = useState<{
    ok: boolean;
    message: string;
  } | null>(null);

  const handleTestLdapConnection = async () => {
    setTestingLdap(true);
    setLdapTestResult(null);
    try {
      const msg = (await HttpUtil.post(
        '/panel/api/setting/testLdap',
        {
          ldapHost: allSetting.ldapHost,
          ldapPort: allSetting.ldapPort,
          ldapUseTLS: allSetting.ldapUseTLS,
          ldapInsecureSkipVerify: allSetting.ldapInsecureSkipVerify,
          ldapBindDN: allSetting.ldapBindDN,
          ldapPassword: allSetting.ldapPassword,
          clearLdapPassword: allSetting.clearLdapPassword,
          ldapBaseDN: allSetting.ldapBaseDN,
          ldapUserFilter: allSetting.ldapUserFilter,
          ldapUserAttr: allSetting.ldapUserAttr,
          ldapVlessField: allSetting.ldapVlessField,
          ldapFlagField: allSetting.ldapFlagField,
          ldapTruthyValues: allSetting.ldapTruthyValues,
          ldapInvertFlag: allSetting.ldapInvertFlag,
        },
        { silent: true },
      )) as ApiMsg<{
        matchedUsers?: number;
        enabledUsers?: number;
        latencyMs?: number;
      }>;
      if (msg?.success && msg.obj) {
        setLdapTestResult({
          ok: true,
          message: t('pages.settings.ldap.testSuccess', {
            matched: msg.obj.matchedUsers ?? 0,
            enabled: msg.obj.enabledUsers ?? 0,
            ms: msg.obj.latencyMs ?? 0,
          }),
        });
      } else {
        setLdapTestResult({
          ok: false,
          message: msg?.msg || t('pages.settings.ldap.testError'),
        });
      }
    } catch {
      setLdapTestResult({
        ok: false,
        message: t('pages.settings.ldap.testError'),
      });
    } finally {
      setTestingLdap(false);
    }
  };
  const [webhookTestResult, setWebhookTestResult] = useState<{
    ok: boolean;
    message: string;
    viaOutbound?: boolean;
    outboundTag?: string;
  } | null>(null);
  const [clockStatus, setClockStatus] = useState<{
    panelTimeZone?: string;
    panelTime?: string;
    containerZone?: string;
    routerosReady?: boolean;
    routerosDate?: string;
    routerosTime?: string;
    routerosTimeZone?: string;
    routerosGmtOffset?: string;
    routerosTimeZoneValid?: boolean;
  } | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const msg = (await HttpUtil.get('/panel/api/setting/clockStatus', undefined, {
          silent: true,
        })) as ApiMsg<{
          panelTimeZone?: string;
          panelTime?: string;
          containerZone?: string;
          routerosReady?: boolean;
          routerosDate?: string;
          routerosTime?: string;
          routerosTimeZone?: string;
          routerosGmtOffset?: string;
          routerosTimeZoneValid?: boolean;
        }>;
        if (!cancelled && msg?.success && msg.obj) {
          setClockStatus(msg.obj);
        }
      } catch {
        // Optional RouterOS clock preview — ignore transient errors.
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const browserTimeZone = useMemo(() => {
    try {
      return Intl.DateTimeFormat().resolvedOptions().timeZone || '';
    } catch {
      return '';
    }
  }, []);

  const [previewNow, setPreviewNow] = useState<number>(() => Date.now());

  useEffect(() => {
    const timer = window.setInterval(() => {
      setPreviewNow(Date.now());
    }, 1000);
    return () => window.clearInterval(timer);
  }, []);

  const liveDatePreview = useMemo(() => {
    const tz = (allSetting.timeLocation || '').trim();
    const isJalali = allSetting.datepicker === 'jalalian';
    const locale = isJalali ? 'fa-IR-u-ca-persian' : 'en-GB';
    const options: Intl.DateTimeFormatOptions = {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      hour12: false,
    };
    if (tz && tz.toLowerCase() !== 'local') {
      options.timeZone = tz;
    }
    try {
      return {
        valid: true,
        text: new Intl.DateTimeFormat(locale, options).format(previewNow),
      };
    } catch {
      return {
        valid: false,
        text: t('pages.settings.clockInvalidPreview'),
      };
    }
  }, [allSetting.timeLocation, allSetting.datepicker, previewNow, t]);

  const handleTestExternalTrafficWebhook = async () => {
    const uri = (allSetting.externalTrafficInformURI || '').trim();
    if (!uri) return;
    setTestingWebhook(true);
    setWebhookTestResult(null);
    try {
      const msg = (await HttpUtil.post(
        '/panel/api/setting/testExternalTrafficWebhook',
        { uri },
        { silent: true },
      )) as ApiMsg<{
        url?: string;
        statusCode?: number;
        latencyMs?: number;
        viaOutbound?: boolean;
        outboundTag?: string;
      }>;
      if (msg?.success && msg.obj) {
        setWebhookTestResult({
          ok: true,
          message: t('pages.settings.externalTrafficWebhookSuccess', {
            status: msg.obj.statusCode ?? 200,
            ms: msg.obj.latencyMs ?? 0,
          }),
          viaOutbound: msg.obj.viaOutbound,
          outboundTag: msg.obj.outboundTag,
        });
      } else {
        setWebhookTestResult({
          ok: false,
          message: msg?.msg || t('pages.settings.externalTrafficWebhookError'),
        });
      }
    } catch {
      setWebhookTestResult({
        ok: false,
        message: t('pages.settings.externalTrafficWebhookError'),
      });
    } finally {
      setTestingWebhook(false);
    }
  };

  const handleAutoDiscoverReality = async () => {
    setDiscoveringReality(true);
    setRealityScanError(null);
    try {
      const msg = (await HttpUtil.post(
        '/panel/api/server/discoverBestRealityTargets',
        {
          mode: realityDiscoverMode,
          includeFamous: realityIncludeFamous ? 'true' : 'false',
        },
        { silent: true },
      )) as ApiMsg<RealityAutoDiscoverResponse>;
      if (msg?.success && msg.obj) {
        setRealityScanSummary({
          mode: 'discover',
          source: msg.obj.source,
          subnetCIDR: msg.obj.subnetCIDR,
          candidates: Array.isArray(msg.obj.candidates) ? msg.obj.candidates : [],
          results: Array.isArray(msg.obj.results) ? msg.obj.results : [],
        });
      } else {
        setRealityScanError(
          t('pages.settings.realityAutoDiscoverError', {
            defaultValue: 'Could not complete automatic REALITY target discovery.',
          }),
        );
      }
    } catch {
      setRealityScanError(
        t('pages.settings.realityAutoDiscoverError', {
          defaultValue: 'Could not complete automatic REALITY target discovery.',
        }),
      );
    } finally {
      setDiscoveringReality(false);
    }
  };

  const [testingPanelOutbound, setTestingPanelOutbound] = useState(false);
  const [panelOutboundResult, setPanelOutboundResult] = useState<{
    ok: boolean;
    outboundTag?: string;
    proxyActive?: boolean;
    direct?: boolean;
    egressIp?: string;
    latencyMs?: number;
    warning?: string;
    error?: string;
  } | null>(null);

  const handleTestPanelOutbound = async () => {
    setTestingPanelOutbound(true);
    setPanelOutboundResult(null);
    try {
      const msg = (await HttpUtil.post('/panel/api/setting/testPanelOutbound', undefined, {
        silent: true,
      })) as {
        success?: boolean;
        msg?: string;
        obj?: {
          outboundTag?: string;
          proxyActive?: boolean;
          direct?: boolean;
          egressIp?: string;
          latencyMs?: number;
          warning?: string;
        };
      };
      if (msg?.success && msg.obj) {
        setPanelOutboundResult({ ok: true, ...msg.obj });
      } else {
        setPanelOutboundResult({
          ok: false,
          ...(msg?.obj ?? {}),
          error: msg?.msg || t('pages.settings.requestFailed'),
        });
      }
    } catch (e: unknown) {
      setPanelOutboundResult({
        ok: false,
        error: e instanceof Error ? e.message : t('pages.settings.requestFailed'),
      });
    } finally {
      setTestingPanelOutbound(false);
    }
  };

  const handleBenchmarkReality = async () => {
    setBenchmarkingReality(true);
    setRealityScanError(null);
    try {
      const msg = (await HttpUtil.post(
        '/panel/api/server/scanRealityTargets',
        { targets: allSetting.realityScanCandidates },
        { silent: true },
      )) as ApiMsg<RealityScanResult[]>;
      if (msg?.success && Array.isArray(msg.obj)) {
        const healthyCandidates = msg.obj
          .filter((r) => r.feasible && r.target)
          .map((r) => r.target);
        setRealityScanSummary({
          mode: 'benchmark',
          candidates: healthyCandidates,
          results: msg.obj,
        });
      } else {
        setRealityScanError(
          t('pages.settings.realityBenchmarkError', {
            defaultValue: 'Could not benchmark the current REALITY candidates.',
          }),
        );
      }
    } catch {
      setRealityScanError(
        t('pages.settings.realityBenchmarkError', {
          defaultValue: 'Could not benchmark the current REALITY candidates.',
        }),
      );
    } finally {
      setBenchmarkingReality(false);
    }
  };

  useEffect(() => {
    let cancelled = false;
    (async () => {
      // /options is the slim picker-shaped endpoint — it skips the heavy
      // per-client settings and clientStats payloads that /list ships.
      const msg = (await HttpUtil.get('/panel/api/inbounds/options')) as ApiMsg<
        {
          tag: string;
          protocol: string;
          port: number;
        }[]
      >;
      if (cancelled) return;
      if (msg?.success && Array.isArray(msg.obj)) {
        setInboundOptions(
          msg.obj.map((ib) => ({
            label: `${ib.tag} (${ib.protocol}@${ib.port})`,
            value: ib.tag,
          })),
        );
      } else {
        setInboundOptions([]);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      // Candidates for the panel egress picker: template outbounds plus
      // subscription-derived outbounds, and routing balancers. The panel egress
      // is injected as a routing rule, so a balancer tag is a valid target
      // (it load-balances the panel's own traffic). The geodata picker, by
      // contrast, dials a forced tag and can only use a concrete outbound.
      const msg = (await HttpUtil.post('/panel/api/xray/', undefined, {
        silent: true,
      })) as ApiMsg<string>;
      if (cancelled || !msg?.success || typeof msg.obj !== 'string') return;
      try {
        const payload = JSON.parse(msg.obj) as Record<string, unknown>;
        const template = (payload.xraySetting || {}) as Record<string, unknown>;
        const tags = new Set<string>();
        const outbounds = Array.isArray(template.outbounds) ? template.outbounds : [];
        for (const o of outbounds) {
          if (!o || typeof o !== 'object') continue;
          const rec = o as Record<string, unknown>;
          if (isOutboundProtocol(rec, 'blackhole')) continue; // never a useful egress
          const tag = rec.tag;
          if (typeof tag === 'string' && tag) tags.add(tag);
        }
        const subTags = Array.isArray(payload.subscriptionOutboundTags)
          ? payload.subscriptionOutboundTags
          : [];
        for (const tag of subTags) {
          if (typeof tag === 'string' && tag) tags.add(tag);
        }
        const balancerTags: string[] = [];
        const routing = (template.routing || {}) as Record<string, unknown>;
        const balancers = Array.isArray(routing.balancers) ? routing.balancers : [];
        for (const b of balancers) {
          if (!b || typeof b !== 'object') continue;
          const tag = (b as Record<string, unknown>).tag;
          if (typeof tag === 'string' && tag && !tags.has(tag)) balancerTags.push(tag);
        }
        setOutboundTagList([...tags]);
        setBalancerTagList(balancerTags);
      } catch {
        setOutboundTagList([]);
        setBalancerTagList([]);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  // Outbound tags and balancer tags share one picker. When balancers exist they
  // get their own labeled group so it's clear the selection routes through a
  // balancer rather than a single outbound.
  const outboundOptions = useMemo<
    (
      | { label: string; value: string }
      | { label: string; options: { label: string; value: string }[] }
    )[]
  >(() => {
    const outOpts = outboundTagList.map((tag) => ({ label: tag, value: tag }));
    if (balancerTagList.length === 0) return outOpts;
    return [
      { label: t('pages.xray.Outbounds'), options: outOpts },
      {
        label: t('pages.xray.Balancers'),
        options: balancerTagList.map((tag) => ({ label: tag, value: tag })),
      },
    ];
  }, [outboundTagList, balancerTagList, t]);

  const ldapInboundTagList = useMemo(() => {
    const csv = allSetting.ldapInboundTags || '';
    return csv.length
      ? csv
          .split(',')
          .map((s) => s.trim())
          .filter(Boolean)
      : [];
  }, [allSetting.ldapInboundTags]);

  function setLdapInboundTagList(list: string[]) {
    updateSetting({ ldapInboundTags: Array.isArray(list) ? list.join(',') : '' });
  }

  function onLangChange(value: string) {
    setLang(value);
    LanguageManager.setLanguage(value);
  }

  const langOptions = useMemo(
    () =>
      LanguageManager.supportedLanguages.map(
        (l: { value: string; name: string; icon: string }) => ({
          value: l.value,
          label: (
            <>
              <span role="img" aria-label={l.name}>
                {l.icon}
              </span>
              &nbsp;&nbsp;<span>{l.name}</span>
            </>
          ),
        }),
      ),
    [],
  );

  const [searchParams, setSearchParams] = useSearchParams();
  const [selectedSubTab, setSelectedSubTab] = useState<string>('1');
  const [urlCopied, setUrlCopied] = useState<boolean>(false);
  const [initialWebPort] = useState<number>(() => allSetting.webPort || 2053);
  const activeSubTab = searchParams.get('sub') === 'certs' ? '3' : selectedSubTab;

  const currentBrowserHost =
    typeof window !== 'undefined' ? window.location.hostname.trim().toLowerCase() : '';
  const currentBrowserProtocol =
    typeof window !== 'undefined' && window.location.protocol ? window.location.protocol : 'https:';
  const currentBrowserPort = typeof window !== 'undefined' ? window.location.port : '';
  const trimmedWebDomain = (allSetting.webDomain || '').trim().toLowerCase();
  const canUseCurrentHost =
    isUsableDomainHost(currentBrowserHost) && trimmedWebDomain !== currentBrowserHost;
  const showDomainLockoutWarning =
    trimmedWebDomain.length > 0 && trimmedWebDomain !== currentBrowserHost;

  const normalizedBasePath = normalizeBasePathDisplay(allSetting.webBasePath);
  const showWeakBasePathWarning = isWeakBasePath(allSetting.webBasePath);
  const effectiveHost = trimmedWebDomain || currentBrowserHost || 'your-router-ip';
  const portEdited = allSetting.webPort > 0 && allSetting.webPort !== initialWebPort;
  const effectivePort = portEdited
    ? String(allSetting.webPort)
    : currentBrowserPort || (allSetting.webPort ? String(allSetting.webPort) : '');
  const omitStandardPort =
    (currentBrowserProtocol === 'https:' && effectivePort === '443') ||
    (currentBrowserProtocol === 'http:' && effectivePort === '80');
  const portSuffix = effectivePort && !omitStandardPort ? `:${effectivePort}` : '';
  const effectivePanelUrl = `${currentBrowserProtocol}//${effectiveHost}${portSuffix}${normalizedBasePath}`;

  function handleCopyEffectiveUrl() {
    if (typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
      void navigator.clipboard.writeText(effectivePanelUrl).then(() => {
        setUrlCopied(true);
        window.setTimeout(() => setUrlCopied(false), 2000);
      });
    }
  }

  return (
    <Tabs
      activeKey={activeSubTab}
      onChange={(key) => {
        setSelectedSubTab(key);
        if (searchParams.has('sub')) {
          const next = new URLSearchParams(searchParams);
          next.delete('sub');
          setSearchParams(next, { replace: true });
        }
      }}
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
                title={t('pages.settings.panelListeningDomain')}
                description={t('pages.settings.panelListeningDomainDesc')}
              >
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}>
                  <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
                    <Input
                      allowClear
                      dir="ltr"
                      aria-label={t('pages.settings.panelListeningDomain')}
                      placeholder="panel.example.com"
                      value={allSetting.webDomain}
                      onChange={(e) => updateSetting({ webDomain: e.target.value })}
                    />
                    {canUseCurrentHost && (
                      <Button
                        size="small"
                        onClick={() => updateSetting({ webDomain: currentBrowserHost })}
                      >
                        {t('pages.settings.useCurrentHost', { defaultValue: 'Use Current Host' })}
                      </Button>
                    )}
                  </div>
                  {showDomainLockoutWarning && (
                    <Alert
                      type="warning"
                      showIcon
                      title={t('pages.settings.panelDomainLockoutWarning', {
                        domain: trimmedWebDomain,
                        defaultValue:
                          'After saving and restarting, direct IP access will be blocked and the panel will only respond on {{domain}}. Make sure DNS points to your router first.',
                      })}
                    />
                  )}
                </div>
              </SettingListItem>

              <SettingListItem
                paddings="small"
                title={t('pages.settings.panelPort')}
                badge={<DefaultSettingTag settingKey="webPort" value={allSetting.webPort} />}
                description={t('pages.settings.panelPortDesc')}
              >
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}>
                  <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
                    <InputNumber
                      aria-label={t('pages.settings.panelPort')}
                      value={allSetting.webPort}
                      min={1}
                      max={65535}
                      style={{ width: '100%' }}
                      onChange={onNumber((v) => updateSetting({ webPort: v }))}
                    />
                    <Button
                      size="small"
                      icon={<ThunderboltOutlined aria-hidden />}
                      onClick={() =>
                        updateSetting({
                          webPort: generateRandomPort([allSetting.webPort, allSetting.subPort]),
                        })
                      }
                    >
                      {t('pages.settings.generateRandomPort', {
                        defaultValue: 'Generate Random Port',
                      })}
                    </Button>
                  </div>
                  {allSetting.routerosNatEnable && allSetting.routerosNatManageServices ? (
                    <Alert
                      type="info"
                      showIcon
                      title={t('pages.settings.panelPortRouterosAutoSyncInfo', {
                        defaultValue:
                          'RouterOS sync active: saving Listen Port automatically updates XUI_PORT in /container/envs and the mikrozia:managed:service:panel NAT rule.',
                      })}
                    />
                  ) : (
                    portEdited && (
                      <Alert
                        type="warning"
                        showIcon
                        title={t('pages.settings.panelPortManualNatWarning', {
                          port: allSetting.webPort,
                          defaultValue:
                            'Managed Panel NAT is off. Update your RouterOS dst-nat rule for port {{port}} (or enable RouterOS NAT → Manage Panel & Subscription Ports) before restarting.',
                        })}
                      />
                    )
                  )}
                </div>
              </SettingListItem>

              <SettingListItem
                paddings="small"
                title={t('pages.settings.panelUrlPath')}
                description={t('pages.settings.panelUrlPathDesc')}
              >
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}>
                  <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
                    <Input
                      dir="ltr"
                      aria-label={t('pages.settings.panelUrlPath')}
                      value={allSetting.webBasePath}
                      placeholder="/my-secret-path/"
                      onChange={(e) => updateSetting({ webBasePath: sanitizePath(e.target.value) })}
                    />
                    <Button
                      size="small"
                      icon={<ThunderboltOutlined aria-hidden />}
                      onClick={() => updateSetting({ webBasePath: generateRandomBasePath() })}
                    >
                      {t('pages.settings.generateRandomPath', {
                        defaultValue: 'Generate Random Path',
                      })}
                    </Button>
                  </div>
                  <div
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'space-between',
                      gap: 8,
                      padding: '6px 10px',
                      borderRadius: 6,
                      border: '1px solid var(--ant-color-border, rgba(128,128,128,0.25))',
                      fontSize: 12,
                    }}
                  >
                    <span style={{ overflowWrap: 'anywhere' }}>
                      {t('pages.settings.effectivePanelUrlLabel', {
                        defaultValue: 'Panel URL after save & restart:',
                      })}{' '}
                      <code dir="ltr">{effectivePanelUrl}</code>
                    </span>
                    <Button
                      size="small"
                      type="text"
                      icon={
                        urlCopied ? <CheckOutlined aria-hidden /> : <CopyOutlined aria-hidden />
                      }
                      onClick={handleCopyEffectiveUrl}
                    >
                      {urlCopied
                        ? t('pages.settings.panelUrlCopied', { defaultValue: 'Copied' })
                        : t('pages.settings.copyPanelUrl', { defaultValue: 'Copy URL' })}
                    </Button>
                  </div>
                  {showWeakBasePathWarning && (
                    <Alert
                      type="warning"
                      showIcon
                      title={t('pages.settings.weakBasePathWarning', {
                        defaultValue:
                          'This URI path is well-known to scanners. Click "Generate Random Path" to hide your login page without changing any RouterOS NAT rules.',
                      })}
                    />
                  )}
                </div>
              </SettingListItem>

              <SettingListItem
                paddings="small"
                title={t('pages.settings.sessionMaxAge')}
                badge={
                  <DefaultSettingTag settingKey="sessionMaxAge" value={allSetting.sessionMaxAge} />
                }
                description={t('pages.settings.sessionMaxAgeDesc')}
              >
                <InputNumber
                  value={allSetting.sessionMaxAge}
                  min={60}
                  max={525600}
                  style={{ width: '100%' }}
                  onChange={onNumber((v) => updateSetting({ sessionMaxAge: v }))}
                />
              </SettingListItem>

              <SettingListItem
                paddings="small"
                title={t('pages.settings.trustedProxyCidrs')}
                badge={
                  <DefaultSettingTag
                    settingKey="trustedProxyCIDRs"
                    value={allSetting.trustedProxyCIDRs}
                  />
                }
                description={t('pages.settings.trustedProxyCidrsDesc')}
              >
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}>
                  <Input.TextArea
                    dir="ltr"
                    aria-label={t('pages.settings.trustedProxyCidrs')}
                    autoSize={{ minRows: 1, maxRows: 4 }}
                    value={allSetting.trustedProxyCIDRs}
                    placeholder={DEFAULT_TRUSTED_PROXY_CIDRS}
                    onChange={(e) => updateSetting({ trustedProxyCIDRs: e.target.value })}
                  />
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                    <Button
                      size="small"
                      icon={<PlusOutlined aria-hidden />}
                      onClick={() =>
                        updateSetting({
                          trustedProxyCIDRs: mergeTrustedProxyCidrs(
                            allSetting.trustedProxyCIDRs,
                            CONTAINER_BRIDGE_CIDRS,
                          ),
                        })
                      }
                    >
                      {t('pages.settings.trustedProxyPresetContainer', {
                        defaultValue: 'Container Bridge',
                      })}
                    </Button>
                    <Button
                      size="small"
                      icon={<PlusOutlined aria-hidden />}
                      onClick={() =>
                        updateSetting({
                          trustedProxyCIDRs: mergeTrustedProxyCidrs(
                            allSetting.trustedProxyCIDRs,
                            PRIVATE_LAN_CIDRS,
                          ),
                        })
                      }
                    >
                      {t('pages.settings.trustedProxyPresetLan', {
                        defaultValue: 'Private LAN',
                      })}
                    </Button>
                    <Button
                      size="small"
                      icon={<PlusOutlined aria-hidden />}
                      onClick={() =>
                        updateSetting({
                          trustedProxyCIDRs: mergeTrustedProxyCidrs(
                            allSetting.trustedProxyCIDRs,
                            CLOUDFLARE_IPV4_CIDRS,
                          ),
                        })
                      }
                    >
                      {t('pages.settings.trustedProxyPresetCloudflare', {
                        defaultValue: 'Cloudflare',
                      })}
                    </Button>
                    <Button
                      size="small"
                      icon={<UndoOutlined aria-hidden />}
                      disabled={allSetting.trustedProxyCIDRs.trim() === DEFAULT_TRUSTED_PROXY_CIDRS}
                      onClick={() =>
                        updateSetting({ trustedProxyCIDRs: DEFAULT_TRUSTED_PROXY_CIDRS })
                      }
                    >
                      {t('pages.settings.trustedProxyPresetReset', {
                        defaultValue: 'Reset Default',
                      })}
                    </Button>
                  </div>
                  {hasWildcardTrustedProxyCidr(allSetting.trustedProxyCIDRs) && (
                    <Alert
                      type="warning"
                      showIcon
                      title={t('pages.settings.trustedProxyWildcardWarning', {
                        defaultValue:
                          'Trusting 0.0.0.0/0 or ::/0 allows any client on the internet to spoof X-Forwarded-For headers and bypass login/subscription rate limits. Restrict this to your actual reverse proxy or Cloudflare CIDRs.',
                      })}
                    />
                  )}
                </div>
              </SettingListItem>

              <SettingListItem
                paddings="small"
                title={t('pages.settings.realityScanCandidates')}
                description={t('pages.settings.realityScanCandidatesDesc')}
                badge={
                  <DefaultSettingTag
                    settingKey="realityScanCandidates"
                    value={allSetting.realityScanCandidates}
                  />
                }
              >
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}>
                  <Input.TextArea
                    dir="ltr"
                    aria-label={t('pages.settings.realityScanCandidates')}
                    rows={3}
                    value={allSetting.realityScanCandidates}
                    placeholder="www.cloudflare.com:443,www.microsoft.com:443"
                    onChange={(e) => updateSetting({ realityScanCandidates: e.target.value })}
                  />
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6, alignItems: 'center' }}>
                    <Select
                      size="small"
                      aria-label={t('pages.settings.realityAutoDiscoverBtn', {
                        defaultValue: 'Auto-Discover Mode',
                      })}
                      value={realityDiscoverMode}
                      disabled={discoveringReality || benchmarkingReality}
                      style={{ minWidth: 165 }}
                      onChange={(v) => setRealityDiscoverMode(v as RealityDiscoverMode)}
                      options={[
                        {
                          value: 'strict',
                          label: t('pages.settings.realityModeStrict', {
                            defaultValue: 'Verified (Recommended)',
                          }),
                        },
                        {
                          value: 'clean',
                          label: t('pages.settings.realityModeClean', {
                            defaultValue: 'Clean (No Nodes)',
                          }),
                        },
                        {
                          value: 'raw',
                          label: t('pages.settings.realityModeRaw', {
                            defaultValue: 'All (Unfiltered)',
                          }),
                        },
                      ]}
                    />
                    {realityDiscoverMode === 'strict' && (
                      <Checkbox
                        checked={realityIncludeFamous}
                        disabled={discoveringReality || benchmarkingReality}
                        onChange={(e) => setRealityIncludeFamous(e.target.checked)}
                      >
                        <span style={{ fontSize: 12 }}>
                          {t('pages.settings.realityIncludeFamous', {
                            defaultValue: 'Keep Famous (★)',
                          })}
                        </span>
                      </Checkbox>
                    )}
                  </div>
                  <div
                    style={{
                      fontSize: 12,
                      lineHeight: 1.5,
                      color: 'var(--ant-color-text-secondary)',
                      padding: '4px 8px',
                      borderRadius: 6,
                      background: 'var(--ant-color-fill-quaternary)',
                    }}
                  >
                    {realityDiscoverMode === 'strict'
                      ? t('pages.settings.realityModeStrictDesc', {
                          defaultValue:
                            'Best for REALITY stealth: keeps only real websites hosted in this server /24 (DNS + live HTTPS verified). With Keep Famous (★), also keeps well-known global sites after direct speed/TLS verification.',
                        })
                      : realityDiscoverMode === 'clean'
                        ? t('pages.settings.realityModeCleanDesc', {
                            defaultValue:
                              'Removes VPS nodes and panels (srv*, panel*, vpn*), allows any clean website domain, and re-tests off-subnet sites directly from this server.',
                          })
                        : t('pages.settings.realityModeRawDesc', {
                            defaultValue:
                              'No hostname, DNS, or website filter: returns every TLS 1.3 + HTTP/2 + X25519 certificate found in this /24 (may include third-party proxies or node panels).',
                          })}
                  </div>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                    <Button
                      size="small"
                      type="primary"
                      ghost
                      icon={<RadarChartOutlined aria-hidden />}
                      loading={discoveringReality}
                      disabled={benchmarkingReality}
                      onClick={handleAutoDiscoverReality}
                    >
                      {t('pages.settings.realityAutoDiscoverBtn', {
                        defaultValue: 'Auto-Discover Best (Server /24)',
                      })}
                    </Button>
                    <Button
                      size="small"
                      icon={<AimOutlined aria-hidden />}
                      loading={benchmarkingReality}
                      disabled={discoveringReality}
                      onClick={handleBenchmarkReality}
                    >
                      {t('pages.settings.realityBenchmarkBtn', {
                        defaultValue: 'Test & Sort by Speed',
                      })}
                    </Button>
                    <Button
                      size="small"
                      icon={<UndoOutlined aria-hidden />}
                      disabled={
                        discoveringReality ||
                        benchmarkingReality ||
                        allSetting.realityScanCandidates.trim() === DEFAULT_REALITY_SCAN_CANDIDATES
                      }
                      onClick={() =>
                        updateSetting({ realityScanCandidates: DEFAULT_REALITY_SCAN_CANDIDATES })
                      }
                    >
                      {t('pages.settings.trustedProxyPresetReset', {
                        defaultValue: 'Reset Default',
                      })}
                    </Button>
                  </div>

                  {realityScanError && <Alert type="error" showIcon title={realityScanError} />}

                  {realityScanSummary && (
                    <div
                      style={{
                        border: '1px solid var(--ant-color-border)',
                        borderRadius: 8,
                        padding: 10,
                        display: 'flex',
                        flexDirection: 'column',
                        gap: 8,
                        background: 'var(--ant-color-fill-alter)',
                      }}
                    >
                      <div style={{ fontSize: 12, color: 'var(--ant-color-text-secondary)' }}>
                        {realityScanSummary.mode === 'discover'
                          ? realityScanSummary.source === 'subnet'
                            ? t('pages.settings.realityDiscoverSubnetSummary', {
                                count: realityScanSummary.candidates.length,
                                subnet: realityScanSummary.subnetCIDR || '/24',
                                defaultValue:
                                  'Found {count} low-latency REALITY targets in this server subnet ({subnet}):',
                              })
                            : t('pages.settings.realityDiscoverFallbackSummary', {
                                count: realityScanSummary.candidates.length,
                                defaultValue:
                                  'No TLS 1.3 neighbors found in this server /24 (common on home/ISP NAT). Ranked {count} fastest reachable default targets from this server:',
                              })
                          : t('pages.settings.realityBenchmarkSummary', {
                              healthy: realityScanSummary.candidates.length,
                              total: realityScanSummary.results.length,
                              defaultValue:
                                '{healthy} of {total} targets are REALITY-feasible from this server (sorted fastest first):',
                            })}
                      </div>

                      {realityScanSummary.results.length > 0 && (
                        <>
                          {realityScanSummary.candidates.length > 0 && (
                            <div
                              style={{
                                fontSize: 11,
                                color: 'var(--ant-color-text-tertiary)',
                              }}
                            >
                              {t('pages.settings.realityClickToToggleHint', {
                                defaultValue:
                                  'Click any target below to add or remove it individually (/24 = genuine same-subnet website, ★ = verified global site):',
                              })}
                            </div>
                          )}
                          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                            {realityScanSummary.results.slice(0, 12).map((r) => {
                              const currentSet = new Set(
                                (allSetting.realityScanCandidates || '')
                                  .split(',')
                                  .map((item) => item.trim().toLowerCase())
                                  .filter(Boolean),
                              );
                              const isAdded = currentSet.has(r.target.trim().toLowerCase());
                              if (!r.feasible) {
                                return (
                                  <Tag
                                    key={`${r.target}-${r.ip}`}
                                    color="red"
                                    style={{ marginInlineEnd: 0, alignSelf: 'center' }}
                                  >
                                    {r.target} · failed
                                  </Tag>
                                );
                              }
                              return (
                                <Button
                                  key={`${r.target}-${r.ip}`}
                                  size="small"
                                  type={isAdded ? 'primary' : 'default'}
                                  ghost={isAdded}
                                  icon={
                                    isAdded ? (
                                      <CheckOutlined aria-hidden />
                                    ) : (
                                      <PlusOutlined aria-hidden />
                                    )
                                  }
                                  title={
                                    isAdded
                                      ? t('pages.settings.realityRemoveSingleTitle', {
                                          defaultValue: 'Already in list — click to remove',
                                        })
                                      : t('pages.settings.realityAddSingleTitle', {
                                          defaultValue: 'Click to add to list',
                                        })
                                  }
                                  onClick={() =>
                                    updateSetting({
                                      realityScanCandidates: toggleRealityCandidate(
                                        allSetting.realityScanCandidates,
                                        r.target,
                                      ),
                                    })
                                  }
                                >
                                  {r.target}
                                  {r.latencyMs > 0 ? ` · ${r.latencyMs}ms` : ''}
                                  {r.sameSubnet ? ' · /24' : ''}
                                  {r.famous ? ' · ★' : ''}
                                </Button>
                              );
                            })}
                          </div>
                        </>
                      )}

                      {realityScanSummary.candidates.length > 0 && (
                        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                          <Button
                            size="small"
                            type="primary"
                            onClick={() =>
                              updateSetting({
                                realityScanCandidates: realityScanSummary.candidates.join(','),
                              })
                            }
                          >
                            {realityScanSummary.mode === 'benchmark'
                              ? t('pages.settings.realityApplyHealthySorted', {
                                  defaultValue: 'Keep Healthy & Sort Fastest',
                                })
                              : t('pages.settings.realityReplaceCandidates', {
                                  defaultValue: 'Replace List',
                                })}
                          </Button>
                          {realityScanSummary.mode === 'discover' && (
                            <Button
                              size="small"
                              onClick={() =>
                                updateSetting({
                                  realityScanCandidates: mergeRealityCandidates(
                                    allSetting.realityScanCandidates,
                                    realityScanSummary.candidates,
                                  ),
                                })
                              }
                            >
                              {t('pages.settings.realityAppendCandidates', {
                                defaultValue: 'Append to List',
                              })}
                            </Button>
                          )}
                        </div>
                      )}
                    </div>
                  )}
                </div>
              </SettingListItem>

              <SettingListItem
                paddings="small"
                title={t('pages.settings.panelOutbound')}
                description={t('pages.settings.panelOutboundDesc')}
              >
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}>
                  <Space.Compact style={{ width: '100%' }}>
                    <Select
                      aria-label={t('pages.settings.panelOutbound')}
                      style={{ width: '100%' }}
                      allowClear
                      showSearch
                      value={allSetting.panelOutbound || undefined}
                      placeholder={t('pages.settings.panelOutboundPh')}
                      options={outboundOptions}
                      onChange={(v) => {
                        setPanelOutboundResult(null);
                        updateSetting({ panelOutbound: (v as string | undefined) || '' });
                      }}
                    />
                    <Button loading={testingPanelOutbound} onClick={handleTestPanelOutbound}>
                      {t('pages.settings.panelOutboundTest', { defaultValue: 'Test Outbound' })}
                    </Button>
                  </Space.Compact>
                  {panelOutboundResult && (
                    <Space wrap size={6} align="center">
                      {panelOutboundResult.ok ? (
                        <>
                          <Tag color={panelOutboundResult.proxyActive ? 'success' : 'blue'}>
                            {panelOutboundResult.proxyActive
                              ? t('pages.settings.panelOutboundViaProxy', {
                                  tag: panelOutboundResult.outboundTag || 'outbound',
                                  defaultValue: 'Via Outbound ({tag})',
                                })
                              : t('pages.settings.panelOutboundDirect', { defaultValue: 'Direct' })}
                          </Tag>
                          {panelOutboundResult.egressIp && (
                            <Tag style={{ fontFamily: 'monospace' }}>
                              {panelOutboundResult.egressIp}
                            </Tag>
                          )}
                          {typeof panelOutboundResult.latencyMs === 'number' && (
                            <Tag>{panelOutboundResult.latencyMs} ms</Tag>
                          )}
                        </>
                      ) : (
                        <Tag color="error">{panelOutboundResult.error}</Tag>
                      )}
                      {panelOutboundResult.warning && (
                        <Typography.Text type="warning" style={{ fontSize: 12 }}>
                          {panelOutboundResult.warning}
                        </Typography.Text>
                      )}
                    </Space>
                  )}
                </div>
              </SettingListItem>

              <SettingListItem
                paddings="small"
                title={t('pages.settings.pageSize')}
                badge={<DefaultSettingTag settingKey="pageSize" value={allSetting.pageSize} />}
                description={t('pages.settings.pageSizeDesc')}
              >
                <InputNumber
                  value={allSetting.pageSize}
                  min={0}
                  max={1000}
                  step={5}
                  style={{ width: '100%' }}
                  onChange={onNumber((v) => updateSetting({ pageSize: v }))}
                />
              </SettingListItem>

              <SettingListItem
                paddings="small"
                title={t('pages.settings.restartXrayOnClientDisable')}
                description={t('pages.settings.restartXrayOnClientDisableDesc')}
              >
                <Switch
                  checked={allSetting.restartXrayOnClientDisable}
                  onChange={(v) => updateSetting({ restartXrayOnClientDisable: v })}
                />
              </SettingListItem>

              <SettingListItem paddings="small" title={t('pages.settings.language')}>
                <Select
                  value={lang}
                  onChange={onLangChange}
                  style={{ width: '100%' }}
                  options={langOptions}
                />
              </SettingListItem>
            </>
          ),
        },
        {
          key: '2',
          label: catTabLabel(
            <BellOutlined aria-hidden />,
            t('pages.settings.notifications'),
            isMobile,
          ),
          children: (
            <>
              <Card
                size="small"
                style={{ marginBottom: 16 }}
                title={t('pages.settings.notifChannelsTitle', {
                  defaultValue: 'Notification Channels & MikroTik Alerts',
                })}
              >
                <Space orientation="vertical" size={10} style={{ width: '100%' }}>
                  <Typography.Text type="secondary" style={{ fontSize: 13 }}>
                    {t('pages.settings.notifChannelsDesc', {
                      defaultValue:
                        'Thresholds below highlight expiring or low-quota clients in Clients/Inbounds and include them in scheduled bot reports. When RouterOS API is connected, CPU and RAM alerts automatically read live MikroTik router metrics.',
                    })}
                  </Typography.Text>
                  <Space wrap size={8}>
                    <Button size="small" onClick={() => navigate('/settings#telegram')}>
                      {t('pages.settings.TGBotSettings')}{' '}
                      <Tag
                        color={allSetting.tgBotEnable ? 'success' : 'default'}
                        style={{ marginInlineStart: 6, marginInlineEnd: 0 }}
                      >
                        {allSetting.tgBotEnable ? t('enabled') : t('disabled')}
                      </Tag>
                    </Button>
                    <Button size="small" onClick={() => navigate('/settings#email')}>
                      {t('pages.settings.emailSettings')}{' '}
                      <Tag
                        color={allSetting.smtpEnable ? 'success' : 'default'}
                        style={{ marginInlineStart: 6, marginInlineEnd: 0 }}
                      >
                        {allSetting.smtpEnable ? t('enabled') : t('disabled')}
                      </Tag>
                    </Button>
                    <Button size="small" onClick={() => navigate('/settings#discord')}>
                      {t('pages.settings.discordSettings')}{' '}
                      <Tag
                        color={allSetting.discordBotEnable ? 'success' : 'default'}
                        style={{ marginInlineStart: 6, marginInlineEnd: 0 }}
                      >
                        {allSetting.discordBotEnable ? t('enabled') : t('disabled')}
                      </Tag>
                    </Button>
                    <Button size="small" onClick={() => navigate('/settings#routeros-nat')}>
                      {t('pages.settings.routerosNatSettings')}{' '}
                      <Tag
                        color={allSetting.hasRouterosNatPassword ? 'success' : 'warning'}
                        style={{ marginInlineStart: 6, marginInlineEnd: 0 }}
                      >
                        {allSetting.hasRouterosNatPassword
                          ? t('pages.settings.notifRouterosReady', { defaultValue: 'Connected' })
                          : t('pages.settings.notifRouterosSetup', { defaultValue: 'Setup API' })}
                      </Tag>
                    </Button>
                  </Space>
                </Space>
              </Card>

              <SettingListItem
                paddings="small"
                title={t('pages.settings.expireTimeDiff')}
                badge={<DefaultSettingTag settingKey="expireDiff" value={allSetting.expireDiff} />}
                description={t('pages.settings.expireTimeDiffDesc')}
              >
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}>
                  <InputNumber
                    aria-label={t('pages.settings.expireTimeDiff')}
                    value={allSetting.expireDiff}
                    min={0}
                    max={365}
                    suffix={t('day')}
                    style={{ width: '100%' }}
                    onChange={onNumber((v) => updateSetting({ expireDiff: v }))}
                  />
                  <Space wrap size={6}>
                    {[0, 3, 7, 14].map((days) => (
                      <Button
                        key={days}
                        size="small"
                        type={allSetting.expireDiff === days ? 'primary' : 'default'}
                        ghost={allSetting.expireDiff === days}
                        onClick={() => updateSetting({ expireDiff: days })}
                      >
                        {days === 0
                          ? t('pages.settings.notifPresetOff', { defaultValue: 'Off (0)' })
                          : t('pages.settings.notifPresetDays', {
                              count: days,
                              defaultValue: '{count} days',
                            })}
                      </Button>
                    ))}
                  </Space>
                </div>
              </SettingListItem>
              <SettingListItem
                paddings="small"
                title={t('pages.settings.trafficDiff')}
                badge={
                  <DefaultSettingTag settingKey="trafficDiff" value={allSetting.trafficDiff} />
                }
                description={t('pages.settings.trafficDiffDesc')}
              >
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}>
                  <InputNumber
                    aria-label={t('pages.settings.trafficDiff')}
                    value={allSetting.trafficDiff}
                    min={0}
                    max={100}
                    suffix="GB"
                    style={{ width: '100%' }}
                    onChange={onNumber((v) => updateSetting({ trafficDiff: v }))}
                  />
                  <Space wrap size={6}>
                    {[0, 1, 5, 10].map((gb) => (
                      <Button
                        key={gb}
                        size="small"
                        type={allSetting.trafficDiff === gb ? 'primary' : 'default'}
                        ghost={allSetting.trafficDiff === gb}
                        onClick={() => updateSetting({ trafficDiff: gb })}
                      >
                        {gb === 0
                          ? t('pages.settings.notifPresetOff', { defaultValue: 'Off (0)' })
                          : `${gb} GB`}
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
            <SafetyCertificateOutlined aria-hidden />,
            t('pages.settings.certs'),
            isMobile,
          ),
          children: (
            <>
              <CertificatesPane allSetting={allSetting} updateSetting={updateSetting} />
              <SettingListItem
                paddings="small"
                title={t('pages.settings.publicKeyPath')}
                description={t('pages.settings.publicKeyPathDesc')}
              >
                <Input
                  dir="ltr"
                  style={{ direction: 'ltr', textAlign: 'left' }}
                  placeholder="/root/cert/example.com/fullchain.pem"
                  value={allSetting.webCertFile}
                  onChange={(e) => updateSetting({ webCertFile: e.target.value })}
                />
              </SettingListItem>
              <SettingListItem
                paddings="small"
                title={t('pages.settings.privateKeyPath')}
                description={t('pages.settings.privateKeyPathDesc')}
              >
                <Input
                  dir="ltr"
                  style={{ direction: 'ltr', textAlign: 'left' }}
                  placeholder="/root/cert/example.com/privkey.pem"
                  value={allSetting.webKeyFile}
                  onChange={(e) => updateSetting({ webKeyFile: e.target.value })}
                />
              </SettingListItem>
            </>
          ),
        },
        {
          key: '4',
          label: catTabLabel(
            <GlobalOutlined aria-hidden />,
            t('pages.settings.externalTraffic'),
            isMobile,
          ),
          children: (
            <>
              <SettingListItem
                paddings="small"
                title={t('pages.settings.externalTrafficInformEnable')}
                description={t('pages.settings.externalTrafficInformEnableDesc')}
              >
                <Switch
                  checked={allSetting.externalTrafficInformEnable}
                  onChange={(v) => updateSetting({ externalTrafficInformEnable: v })}
                />
              </SettingListItem>
              <SettingListItem
                paddings="small"
                title={t('pages.settings.externalTrafficInformURI')}
                description={t('pages.settings.externalTrafficInformURIDesc')}
              >
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}>
                  <div style={{ display: 'flex', gap: 8, width: '100%' }}>
                    <Input
                      aria-label={t('pages.settings.externalTrafficInformURI')}
                      dir="ltr"
                      value={allSetting.externalTrafficInformURI}
                      placeholder="https://billing.example.com/api/traffic-webhook"
                      onChange={(e) => {
                        setWebhookTestResult(null);
                        updateSetting({ externalTrafficInformURI: e.target.value });
                      }}
                    />
                    <Button
                      loading={testingWebhook}
                      disabled={!allSetting.externalTrafficInformURI.trim()}
                      onClick={() => void handleTestExternalTrafficWebhook()}
                    >
                      {t('pages.settings.externalTrafficWebhookTest')}
                    </Button>
                  </div>
                  <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                    {t('pages.settings.externalTrafficWebhookPayloadLabel')}{' '}
                    <code dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                      {
                        'POST application/json → {"clientTraffics": [...], "inboundTraffics": [...]}'
                      }
                    </code>
                  </Typography.Text>
                  {allSetting.externalTrafficInformEnable &&
                    !allSetting.externalTrafficInformURI.trim() && (
                      <Alert
                        type="warning"
                        showIcon
                        title={t('pages.settings.externalTrafficWebhookMissingUrl')}
                      />
                    )}
                  {webhookTestResult && (
                    <Alert
                      type={webhookTestResult.ok ? 'success' : 'error'}
                      showIcon
                      title={webhookTestResult.message}
                      description={
                        webhookTestResult.ok &&
                        webhookTestResult.viaOutbound &&
                        webhookTestResult.outboundTag
                          ? `${t('pages.settings.panelOutbound')}: ${webhookTestResult.outboundTag}`
                          : undefined
                      }
                    />
                  )}
                </div>
              </SettingListItem>
            </>
          ),
        },
        {
          key: '5',
          label: catTabLabel(
            <ClockCircleOutlined aria-hidden />,
            t('pages.settings.dateAndTime'),
            isMobile,
          ),
          children: (
            <>
              <Card
                size="small"
                style={{ marginBottom: 12 }}
                title={
                  <Space size={8}>
                    <ClockCircleOutlined aria-hidden />
                    <span>{t('pages.settings.clockCardTitle')}</span>
                  </Space>
                }
              >
                <Space orientation="vertical" size={10} style={{ width: '100%' }}>
                  <Space wrap size={8}>
                    <Tag color={liveDatePreview.valid ? 'blue' : 'error'}>
                      {t('pages.settings.clockPanelPreviewLabel')}:{' '}
                      <span dir="ltr">{liveDatePreview.text}</span>
                    </Tag>
                    {clockStatus?.routerosReady ? (
                      <Tag color="green">
                        {t('pages.settings.clockRouterLabel')}:{' '}
                        <span dir="ltr">
                          {clockStatus.routerosTimeZone || '—'}
                          {clockStatus.routerosTime ? ` · ${clockStatus.routerosTime}` : ''}
                        </span>
                      </Tag>
                    ) : (
                      <Button
                        size="small"
                        type="link"
                        style={{ paddingInline: 4 }}
                        onClick={() => navigate('/settings#routeros-nat')}
                      >
                        {t('pages.settings.routerosNatSettings')}:{' '}
                        {t('pages.settings.notifRouterosSetup')}
                      </Button>
                    )}
                  </Space>
                  <Space wrap size={8}>
                    <Button
                      size="small"
                      type="primary"
                      ghost
                      disabled={
                        !(
                          clockStatus?.routerosReady &&
                          clockStatus.routerosTimeZoneValid &&
                          clockStatus.routerosTimeZone
                        )
                      }
                      title={
                        clockStatus?.routerosReady
                          ? undefined
                          : t('pages.settings.notifRouterosSetup')
                      }
                      onClick={() => {
                        if (clockStatus?.routerosTimeZone) {
                          updateSetting({ timeLocation: clockStatus.routerosTimeZone });
                        }
                      }}
                    >
                      {t('pages.settings.clockSyncFromMikrotik')}
                      {clockStatus?.routerosReady && clockStatus.routerosTimeZone
                        ? ` (${clockStatus.routerosTimeZone})`
                        : ''}
                    </Button>
                    {browserTimeZone && (
                      <Button
                        size="small"
                        onClick={() => updateSetting({ timeLocation: browserTimeZone })}
                      >
                        {t('pages.settings.clockUseBrowserTz')} ({browserTimeZone})
                      </Button>
                    )}
                  </Space>
                  <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                    {t('pages.settings.clockNtpTip')}
                  </Typography.Text>
                </Space>
              </Card>
              <SettingListItem
                paddings="small"
                title={t('pages.settings.timeZone')}
                badge={
                  <DefaultSettingTag settingKey="timeLocation" value={allSetting.timeLocation} />
                }
                description={t('pages.settings.timeZoneDesc')}
              >
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}>
                  <Input
                    aria-label={t('pages.settings.timeZone')}
                    dir="ltr"
                    style={{ direction: 'ltr', textAlign: 'left' }}
                    status={liveDatePreview.valid ? undefined : 'error'}
                    value={allSetting.timeLocation}
                    placeholder="Asia/Tehran"
                    onChange={(e) => updateSetting({ timeLocation: e.target.value })}
                  />
                  <Space wrap size={6}>
                    {[
                      'Asia/Tehran',
                      'UTC',
                      'Europe/Berlin',
                      'Europe/Istanbul',
                      'Asia/Dubai',
                      'Local',
                    ].map((tz) => (
                      <Button
                        key={tz}
                        size="small"
                        type={allSetting.timeLocation === tz ? 'primary' : 'default'}
                        ghost={allSetting.timeLocation === tz}
                        onClick={() => updateSetting({ timeLocation: tz })}
                      >
                        {tz}
                      </Button>
                    ))}
                  </Space>
                </div>
              </SettingListItem>
              <SettingListItem
                paddings="small"
                title={t('pages.settings.datepicker')}
                description={t('pages.settings.datepickerDescription')}
              >
                <Select
                  value={allSetting.datepicker || 'gregorian'}
                  onChange={(v) => updateSetting({ datepicker: v as 'gregorian' | 'jalalian' })}
                  style={{ width: '100%' }}
                  options={[
                    { value: 'gregorian', label: t('pages.settings.calendarGregorian') },
                    { value: 'jalalian', label: t('pages.settings.calendarJalalian') },
                  ]}
                />
              </SettingListItem>
            </>
          ),
        },
        {
          key: '6',
          label: catTabLabel(<ApartmentOutlined aria-hidden />, 'LDAP', isMobile),
          children: (
            <>
              <Alert
                type="info"
                showIcon
                style={{ marginBottom: 12 }}
                title={t('pages.settings.ldap.enterpriseHint')}
              />
              <SettingListItem
                paddings="small"
                title={t('pages.settings.ldap.enable')}
                description={t('pages.settings.ldap.enableDesc')}
              >
                <Switch
                  checked={allSetting.ldapEnable}
                  onChange={(v) => {
                    setLdapTestResult(null);
                    updateSetting({ ldapEnable: v });
                  }}
                />
              </SettingListItem>
              {allSetting.ldapEnable && (
                <>
                  <SettingListItem paddings="small" title={t('pages.settings.ldap.host')}>
                    <Input
                      aria-label={t('pages.settings.ldap.host')}
                      dir="ltr"
                      placeholder="ldap.company.local"
                      value={allSetting.ldapHost}
                      onChange={(e) => updateSetting({ ldapHost: e.target.value })}
                    />
                  </SettingListItem>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.ldap.port')}
                    badge={<DefaultSettingTag settingKey="ldapPort" value={allSetting.ldapPort} />}
                  >
                    <div
                      style={{ display: 'flex', flexDirection: 'column', gap: 6, width: '100%' }}
                    >
                      <InputNumber
                        aria-label={t('pages.settings.ldap.port')}
                        value={allSetting.ldapPort}
                        min={1}
                        max={65535}
                        style={{ width: '100%' }}
                        onChange={onNumber((v) => updateSetting({ ldapPort: v }))}
                      />
                      {allSetting.ldapUseTLS && allSetting.ldapPort === 389 && (
                        <Space size={8} wrap>
                          <Typography.Text type="warning" style={{ fontSize: 12 }}>
                            {t('pages.settings.ldap.ldapsPortHint')}
                          </Typography.Text>
                          <Button size="small" onClick={() => updateSetting({ ldapPort: 636 })}>
                            {t('pages.settings.ldap.usePort636')}
                          </Button>
                        </Space>
                      )}
                    </div>
                  </SettingListItem>
                  <SettingListItem paddings="small" title={t('pages.settings.ldap.useTls')}>
                    <Switch
                      checked={allSetting.ldapUseTLS}
                      onChange={(v) => updateSetting({ ldapUseTLS: v })}
                    />
                  </SettingListItem>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.ldap.skipTlsVerify')}
                    description={t('pages.settings.ldap.skipTlsVerifyDesc')}
                  >
                    <Switch
                      checked={allSetting.ldapInsecureSkipVerify}
                      disabled={!allSetting.ldapUseTLS}
                      onChange={(v) => updateSetting({ ldapInsecureSkipVerify: v })}
                    />
                  </SettingListItem>
                  <SettingListItem paddings="small" title={t('pages.settings.ldap.bindDn')}>
                    <Input
                      aria-label={t('pages.settings.ldap.bindDn')}
                      dir="ltr"
                      placeholder="cn=admin,dc=example,dc=com"
                      value={allSetting.ldapBindDN}
                      onChange={(e) => updateSetting({ ldapBindDN: e.target.value })}
                    />
                  </SettingListItem>
                  <SettingListItem
                    paddings="small"
                    title={t('password')}
                    description={
                      allSetting.hasLdapPassword && !allSetting.clearLdapPassword
                        ? t('pages.settings.ldap.passwordConfigured')
                        : t('pages.settings.ldap.passwordUnconfigured')
                    }
                  >
                    <SecretInput
                      value={allSetting.ldapPassword}
                      configured={allSetting.hasLdapPassword}
                      clearArmed={allSetting.clearLdapPassword}
                      placeholder={t('pages.settings.ldap.passwordPlaceholder')}
                      onChange={(v) => updateSetting({ ldapPassword: v })}
                      onClearArmedChange={(armed) => updateSetting({ clearLdapPassword: armed })}
                    />
                  </SettingListItem>
                  <SettingListItem paddings="small" title={t('pages.settings.ldap.baseDn')}>
                    <Input
                      aria-label={t('pages.settings.ldap.baseDn')}
                      dir="ltr"
                      placeholder="dc=example,dc=com"
                      value={allSetting.ldapBaseDN}
                      onChange={(e) => updateSetting({ ldapBaseDN: e.target.value })}
                    />
                  </SettingListItem>
                  <SettingListItem paddings="small" title={t('pages.settings.ldap.testConnection')}>
                    <div
                      style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}
                    >
                      <Button
                        loading={testingLdap}
                        disabled={!allSetting.ldapHost.trim() || !allSetting.ldapBaseDN.trim()}
                        onClick={() => void handleTestLdapConnection()}
                      >
                        {t('pages.settings.ldap.testConnection')}
                      </Button>
                      {ldapTestResult && (
                        <Alert
                          type={ldapTestResult.ok ? 'success' : 'error'}
                          showIcon
                          title={ldapTestResult.message}
                        />
                      )}
                    </div>
                  </SettingListItem>
                  <SettingListItem paddings="small" title={t('pages.settings.ldap.userFilter')}>
                    <Input
                      aria-label={t('pages.settings.ldap.userFilter')}
                      dir="ltr"
                      placeholder="(objectClass=person)"
                      value={allSetting.ldapUserFilter}
                      onChange={(e) => updateSetting({ ldapUserFilter: e.target.value })}
                    />
                  </SettingListItem>
                  <SettingListItem paddings="small" title={t('pages.settings.ldap.userAttr')}>
                    <Input
                      aria-label={t('pages.settings.ldap.userAttr')}
                      dir="ltr"
                      placeholder="mail"
                      value={allSetting.ldapUserAttr}
                      onChange={(e) => updateSetting({ ldapUserAttr: e.target.value })}
                    />
                  </SettingListItem>
                  <SettingListItem paddings="small" title={t('pages.settings.ldap.vlessField')}>
                    <Input
                      aria-label={t('pages.settings.ldap.vlessField')}
                      dir="ltr"
                      placeholder="vless_enabled"
                      value={allSetting.ldapVlessField}
                      onChange={(e) => updateSetting({ ldapVlessField: e.target.value })}
                    />
                  </SettingListItem>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.ldap.flagField')}
                    description={t('pages.settings.ldap.flagFieldDesc')}
                  >
                    <Input
                      aria-label={t('pages.settings.ldap.flagField')}
                      dir="ltr"
                      placeholder="shadowInactive"
                      value={allSetting.ldapFlagField}
                      onChange={(e) => updateSetting({ ldapFlagField: e.target.value })}
                    />
                  </SettingListItem>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.ldap.truthyValues')}
                    description={t('pages.settings.ldap.truthyValuesDesc')}
                  >
                    <Input
                      aria-label={t('pages.settings.ldap.truthyValues')}
                      dir="ltr"
                      placeholder="true,1,yes,on"
                      value={allSetting.ldapTruthyValues}
                      onChange={(e) => updateSetting({ ldapTruthyValues: e.target.value })}
                    />
                  </SettingListItem>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.ldap.invertFlag')}
                    description={t('pages.settings.ldap.invertFlagDesc')}
                  >
                    <Switch
                      checked={allSetting.ldapInvertFlag}
                      onChange={(v) => updateSetting({ ldapInvertFlag: v })}
                    />
                  </SettingListItem>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.ldap.syncSchedule')}
                    description={t('pages.settings.ldap.syncScheduleDesc')}
                  >
                    <Input
                      aria-label={t('pages.settings.ldap.syncSchedule')}
                      dir="ltr"
                      placeholder="@every 5m"
                      value={allSetting.ldapSyncCron}
                      onChange={(e) => updateSetting({ ldapSyncCron: e.target.value })}
                    />
                  </SettingListItem>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.ldap.inboundTags')}
                    description={t('pages.settings.ldap.inboundTagsDesc')}
                  >
                    <>
                      <Select
                        mode="multiple"
                        value={ldapInboundTagList}
                        onChange={setLdapInboundTagList}
                        style={{ width: '100%' }}
                        options={inboundOptions}
                      />
                      {inboundOptions.length === 0 && (
                        <div className="ldap-no-inbounds">
                          {t('pages.settings.ldap.noInbounds')}
                        </div>
                      )}
                    </>
                  </SettingListItem>
                  <SettingListItem paddings="small" title={t('pages.settings.ldap.autoCreate')}>
                    <Switch
                      checked={allSetting.ldapAutoCreate}
                      onChange={(v) => updateSetting({ ldapAutoCreate: v })}
                    />
                  </SettingListItem>
                  <SettingListItem paddings="small" title={t('pages.settings.ldap.autoDelete')}>
                    <div
                      style={{
                        display: 'flex',
                        flexDirection: 'column',
                        alignItems: 'flex-start',
                        gap: 8,
                        width: '100%',
                      }}
                    >
                      <Switch
                        aria-label={t('pages.settings.ldap.autoDelete')}
                        checked={allSetting.ldapAutoDelete}
                        onChange={(v) => updateSetting({ ldapAutoDelete: v })}
                      />
                      {allSetting.ldapAutoDelete && (
                        <Alert
                          type="warning"
                          showIcon
                          style={{ width: '100%' }}
                          title={t('pages.settings.ldap.autoDeleteWarning')}
                        />
                      )}
                    </div>
                  </SettingListItem>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.ldap.defaultTotalGb')}
                    badge={
                      <DefaultSettingTag
                        settingKey="ldapDefaultTotalGB"
                        value={allSetting.ldapDefaultTotalGB}
                      />
                    }
                  >
                    <InputNumber
                      value={allSetting.ldapDefaultTotalGB}
                      min={0}
                      style={{ width: '100%' }}
                      onChange={onNumber((v) => updateSetting({ ldapDefaultTotalGB: v }))}
                    />
                  </SettingListItem>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.ldap.defaultExpiryDays')}
                    badge={
                      <DefaultSettingTag
                        settingKey="ldapDefaultExpiryDays"
                        value={allSetting.ldapDefaultExpiryDays}
                      />
                    }
                  >
                    <InputNumber
                      value={allSetting.ldapDefaultExpiryDays}
                      min={0}
                      style={{ width: '100%' }}
                      onChange={onNumber((v) => updateSetting({ ldapDefaultExpiryDays: v }))}
                    />
                  </SettingListItem>
                  <SettingListItem
                    paddings="small"
                    title={t('pages.settings.ldap.defaultIpLimit')}
                    badge={
                      <DefaultSettingTag
                        settingKey="ldapDefaultLimitIP"
                        value={allSetting.ldapDefaultLimitIP}
                      />
                    }
                  >
                    <InputNumber
                      value={allSetting.ldapDefaultLimitIP}
                      min={0}
                      style={{ width: '100%' }}
                      onChange={onNumber((v) => updateSetting({ ldapDefaultLimitIP: v }))}
                    />
                  </SettingListItem>
                </>
              )}
            </>
          ),
        },
      ]}
    />
  );
}
