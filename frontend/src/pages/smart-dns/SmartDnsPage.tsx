import { useMemo, useState } from 'react';
import {
  Alert,
  Button,
  Card,
  Col,
  Collapse,
  ConfigProvider,
  Empty,
  Input,
  InputNumber,
  Layout,
  Modal,
  Popconfirm,
  Row,
  Segmented,
  Select,
  Space,
  Switch,
  Table,
  Tabs,
  Tag,
  Tooltip,
  Typography,
  message,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  AimOutlined,
  CheckCircleOutlined,
  ClearOutlined,
  CopyOutlined,
  DeleteOutlined,
  EditOutlined,
  EyeOutlined,
  PauseCircleOutlined,
  PlayCircleOutlined,
  PlusOutlined,
  PoweroffOutlined,
  ReloadOutlined,
  SafetyCertificateOutlined,
  SearchOutlined,
  SettingOutlined,
  ThunderboltOutlined,
  UnorderedListOutlined,
} from '@ant-design/icons';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import { useTheme } from '@/hooks/useTheme';
import AppSidebar from '@/layouts/AppSidebar';
import { HttpUtil } from '@/utils';
import SmartDnsCharts from './SmartDnsCharts';
import SmartDnsEncryptionCard from './SmartDnsEncryptionCard';
import SmartDnsLanClientsCard from './SmartDnsLanClientsCard';
import SmartDnsProtectionSection from './SmartDnsProtectionSection';
import SmartDnsQueryLogTab from './SmartDnsQueryLogTab';

const { Text } = Typography;

const postJson = <T = unknown,>(url: string, data: unknown = {}) =>
  HttpUtil.post<T>(url, data, { headers: { 'Content-Type': 'application/json' } });

interface SmartDnsSettings {
  enabled: boolean;
  dnsPort: number;
  bindXrayDns: boolean;
  upstreams: string[];
  bootstrapDns: string[];
  fallbackDns: string[];
  upstreamMode: 'fastest_addr' | 'parallel' | 'load_balance';
  upstreamTimeout: number;
  cacheSizeMb: number;
  cacheTtlMin: number;
  cacheTtlMax: number;
  optimisticCache: boolean;
  disableIpv6: boolean;
  dnssecEnabled: boolean;
  ednsCsEnabled: boolean;
  ednsCsUseCustom: boolean;
  ednsCsCustomIp: string;
  usePrivatePtrResolvers: boolean;
  localPtrUpstreams: string[];
  blockingMode: 'default' | 'null_ip' | 'nxdomain' | 'refused' | 'custom_ip';
  blockingIpv4: string;
  blockingIpv6: string;
  blockedResponseTtl: number;
  rateLimit: number;
  rateLimitWhitelist: string[];
  allowedClients: string[];
  disallowedClients: string[];
  blockedHosts: string[];
  activityMonitorEnabled: boolean;
  queryLogHours: number;
  statsDays: number;
}

interface SmartDnsStats {
  timeUnits?: string;
  numDnsQueries: number;
  numBlockedFiltering: number;
  numReplacedSafebrowsing?: number;
  numReplacedSafesearch?: number;
  numReplacedParental?: number;
  avgProcessingTimeMs: number;
  blockedPct: number;
  cacheHits?: number;
  cacheHitPct?: number;
  dnsQueries?: number[];
  blockedFiltering?: number[];
  topQueriedDomains?: Record<string, number>[];
  topBlockedDomains?: Record<string, number>[];
  topClients?: Record<string, number>[];
  topUpstreamsResponses?: Record<string, number>[];
  topUpstreamsAvgTime?: Record<string, number>[];
}

interface SmartDnsStatus {
  enabled: boolean;
  running: boolean;
  binaryAvailable: boolean;
  engineVersion?: string;
  containerIp?: string;
  dnsPort: number;
  protectionEnabled: boolean;
  protectionPauseMs?: number;
  bindXrayDns: boolean;
  lastError?: string;
  stats?: SmartDnsStats;
  settings: SmartDnsSettings;
}

interface BlocklistItem {
  id: number;
  name: string;
  url: string;
  enabled: boolean;
  rules_count: number;
  last_updated?: string;
}

interface BlocklistPreset {
  id: string;
  nameEn: string;
  nameFa: string;
  url: string;
}

interface FilteringData {
  enabled?: boolean;
  interval?: number;
  filters?: BlocklistItem[];
  whitelist_filters?: BlocklistItem[];
  user_rules?: string[];
  presets?: BlocklistPreset[];
}

interface RewriteRule {
  domain: string;
  answer: string;
  enabled?: boolean;
}

interface SmartDnsPreset {
  id: string;
  nameEn: string;
  nameFa: string;
  descEn: string;
  descFa: string;
  domains: string[];
}

interface RewritesData {
  rules?: RewriteRule[];
  presets?: SmartDnsPreset[];
}

interface DomainAppSummary {
  app: string;
  category: string;
  hits: number;
  blockedHits: number;
  uniqueClients: number;
  lastSeen: number;
  topDomains: string[];
}

interface DomainHitSummary {
  domain: string;
  app: string;
  category: string;
  hits: number;
  blocked: boolean;
  clients: string[];
  lastSeen: number;
}

interface DomainActivityResponse {
  enabled: boolean;
  hours: number;
  totalEvents: number;
  clients: string[];
  apps: DomainAppSummary[];
  domains: DomainHitSummary[];
}

function flattenTopMap(arr?: Record<string, number>[]): { name: string; count: number }[] {
  if (!arr || !arr.length) return [];
  const out: { name: string; count: number }[] = [];
  for (const item of arr) {
    for (const [k, v] of Object.entries(item)) {
      out.push({ name: k, count: v });
    }
  }
  return out.slice(0, 10);
}

export default function SmartDnsPage() {
  const { t, i18n } = useTranslation();
  const { isDark, isUltra, antdThemeConfig } = useTheme();
  const isMobile = useMediaQuery(768);
  const isFa = i18n.language.startsWith('fa');
  const queryClient = useQueryClient();
  const [messageApi, contextHolder] = message.useMessage();
  const [activeTab, setActiveTab] = useState('overview');
  const [queryLogInitialSearch, setQueryLogInitialSearch] = useState('');

  // Activity filters
  const [activityClient, setActivityClient] = useState<string>('all');
  const [activityHours, setActivityHours] = useState<number>(24);
  const [activitySearch, setActivitySearch] = useState<string>('');
  const [activityAppFilter, setActivityAppFilter] = useState<string>('');

  // Filtering / Rewrites form state
  const [newListName, setNewListName] = useState('');
  const [newListUrl, setNewListUrl] = useState('');
  const [editingBlocklist, setEditingBlocklist] = useState<BlocklistItem | null>(null);
  const [editBlocklistName, setEditBlocklistName] = useState('');
  const [editBlocklistUrl, setEditBlocklistUrl] = useState('');
  const [customRulesText, setCustomRulesText] = useState<string | null>(null);
  const [testHost, setTestHost] = useState('');
  const [testHostResult, setTestHostResult] = useState<Record<string, unknown> | null>(null);
  const [rewriteDomain, setRewriteDomain] = useState('');
  const [rewriteAnswer, setRewriteAnswer] = useState('');
  const [rewriteSearch, setRewriteSearch] = useState('');
  const [editingRewrite, setEditingRewrite] = useState<RewriteRule | null>(null);
  const [editRewriteDomain, setEditRewriteDomain] = useState('');
  const [editRewriteAnswer, setEditRewriteAnswer] = useState('');
  const [presetTargetIp, setPresetTargetIp] = useState('');
  const [detectingServerIp, setDetectingServerIp] = useState(false);

  // Settings form draft
  const [draftSettings, setDraftSettings] = useState<SmartDnsSettings | null>(null);
  const [upstreamTestRes, setUpstreamTestRes] = useState<Record<string, string> | null>(null);

  const statusQuery = useQuery({
    queryKey: ['smart-dns-status'],
    queryFn: async () => {
      const res = await HttpUtil.get<SmartDnsStatus>('/panel/api/smart-dns/status');
      if (!res.success || !res.obj) throw new Error(res.msg || 'Failed to load Smart DNS status');
      return res.obj;
    },
    refetchInterval: 15000,
  });

  const filteringQuery = useQuery({
    queryKey: ['smart-dns-filtering'],
    enabled: activeTab === 'filtering',
    queryFn: async () => {
      const res = await HttpUtil.get<FilteringData>('/panel/api/smart-dns/filtering');
      return res.obj ?? {};
    },
  });

  const rewritesQuery = useQuery({
    queryKey: ['smart-dns-rewrites'],
    enabled: activeTab === 'filtering',
    queryFn: async () => {
      const res = await HttpUtil.get<RewritesData>('/panel/api/smart-dns/rewrites');
      return res.obj ?? {};
    },
  });

  const activityQuery = useQuery({
    queryKey: ['smart-dns-activity', activityClient, activityHours],
    enabled: activeTab === 'activity',
    refetchInterval: 15000,
    queryFn: async () => {
      const params = new URLSearchParams({
        email: activityClient === 'all' ? '' : activityClient,
        hours: String(activityHours),
      });
      const res = await HttpUtil.get<DomainActivityResponse>(
        `/panel/api/smart-dns/activity?${params.toString()}`,
      );
      return (
        res.obj ?? {
          enabled: false,
          hours: activityHours,
          totalEvents: 0,
          clients: [],
          apps: [],
          domains: [],
        }
      );
    },
  });

  const status = statusQuery.data;
  const effectiveSettings = draftSettings ?? status?.settings;

  const invalidateAll = () => {
    void queryClient.invalidateQueries({ queryKey: ['smart-dns-status'] });
    void queryClient.invalidateQueries({ queryKey: ['smart-dns-filtering'] });
    void queryClient.invalidateQueries({ queryKey: ['smart-dns-rewrites'] });
    void queryClient.invalidateQueries({ queryKey: ['smart-dns-activity'] });
  };

  const toggleEngineMut = useMutation({
    mutationFn: async (action: 'start' | 'stop' | 'restart') => {
      const res = await postJson(`/panel/api/smart-dns/${action}`, {});
      if (!res.success) throw new Error(res.msg || 'Operation failed');
    },
    onSuccess: invalidateAll,
    onError: (err: Error) => messageApi.error(err.message),
  });

  const protectionMut = useMutation({
    mutationFn: async (payload: { enabled: boolean; durationMs?: number }) => {
      const res = await postJson('/panel/api/smart-dns/protection', payload);
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: invalidateAll,
    onError: (err: Error) => messageApi.error(err.message),
  });

  const clearCacheMut = useMutation({
    mutationFn: async () => {
      const res = await postJson('/panel/api/smart-dns/cache-clear', {});
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: invalidateAll,
    onError: (err: Error) => messageApi.error(err.message),
  });

  const resetStatsMut = useMutation({
    mutationFn: async () => {
      const res = await postJson('/panel/api/smart-dns/stats/reset', {});
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: invalidateAll,
    onError: (err: Error) => messageApi.error(err.message),
  });

  const statsIntervalMut = useMutation({
    mutationFn: async (days: number) => {
      const res = await postJson('/panel/api/smart-dns/stats/config', { days });
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: invalidateAll,
    onError: (err: Error) => messageApi.error(err.message),
  });

  const updateRewriteMut = useMutation({
    mutationFn: async ({ target, update }: { target: RewriteRule; update: RewriteRule }) => {
      const res = await postJson('/panel/api/smart-dns/rewrites/update', { target, update });
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: () => {
      setEditingRewrite(null);
      messageApi.success(t('pages.smartDns.actionSuccess'));
      invalidateAll();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const saveSettingsMut = useMutation({
    mutationFn: async (st: SmartDnsSettings) => {
      const res = await postJson<SmartDnsSettings>('/panel/api/smart-dns/settings', st);
      if (!res.success) throw new Error(res.msg || 'Failed to save settings');
      return res.obj;
    },
    onSuccess: () => {
      setDraftSettings(null);
      messageApi.success(t('pages.smartDns.settingsSaved'));
      invalidateAll();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const addBlocklistMut = useMutation({
    mutationFn: async ({ name, url }: { name: string; url: string }) => {
      const res = await postJson('/panel/api/smart-dns/filtering/add-url', { name, url });
      if (!res.success) throw new Error(res.msg || 'Failed to add blocklist');
    },
    onSuccess: () => {
      setNewListName('');
      setNewListUrl('');
      invalidateAll();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const removeBlocklistMut = useMutation({
    mutationFn: async (url: string) => {
      const res = await postJson('/panel/api/smart-dns/filtering/remove-url', { url });
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: invalidateAll,
    onError: (err: Error) => messageApi.error(err.message),
  });

  const toggleBlocklistMut = useMutation({
    mutationFn: async (payload: {
      name: string;
      url: string;
      newUrl?: string;
      enabled: boolean;
    }) => {
      const res = await postJson('/panel/api/smart-dns/filtering/toggle-url', payload);
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: () => {
      setEditingBlocklist(null);
      invalidateAll();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const saveRulesMut = useMutation({
    mutationFn: async (rules: string[]) => {
      const res = await postJson('/panel/api/smart-dns/filtering/rules', { rules });
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: () => {
      setCustomRulesText(null);
      messageApi.success(t('pages.smartDns.actionSuccess'));
      invalidateAll();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const addRewriteMut = useMutation({
    mutationFn: async ({ domain, answer }: { domain: string; answer: string }) => {
      const res = await postJson('/panel/api/smart-dns/rewrites/add', { domain, answer });
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: () => {
      setRewriteDomain('');
      setRewriteAnswer('');
      messageApi.success(t('pages.smartDns.actionSuccess'));
      invalidateAll();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const deleteRewriteMut = useMutation({
    mutationFn: async (rule: RewriteRule) => {
      const res = await postJson('/panel/api/smart-dns/rewrites/delete', rule);
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: invalidateAll,
    onError: (err: Error) => messageApi.error(err.message),
  });

  const applyPresetMut = useMutation({
    mutationFn: async ({ presetId, targetIp }: { presetId: string; targetIp: string }) => {
      const res = await postJson<{ added: number }>('/panel/api/smart-dns/rewrites/preset', {
        presetId,
        targetIp,
      });
      if (!res.success) throw new Error(res.msg || 'Failed');
      return res.obj?.added ?? 0;
    },
    onSuccess: (added) => {
      messageApi.success(t('pages.smartDns.presetApplied', { count: added }));
      invalidateAll();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const loadCurrentUserRules = async (): Promise<string[]> => {
    if (filteringQuery.data?.user_rules) {
      return filteringQuery.data.user_rules;
    }
    const res = await HttpUtil.get<FilteringData>('/panel/api/smart-dns/filtering');
    return res.obj?.user_rules ?? [];
  };

  const handleQuickBlockDomain = async (domain: string) => {
    const existing = await loadCurrentUserRules();
    const allowRule = `@@||${domain}^`;
    const rule = `||${domain}^`;
    const cleaned = existing.filter((r) => r.trim() !== allowRule);
    if (cleaned.includes(rule)) {
      messageApi.info(t('pages.smartDns.alreadyBlocked'));
      return;
    }
    await saveRulesMut.mutateAsync([...cleaned, rule]);
  };

  const handleQuickUnblockDomain = async (domain: string) => {
    const existing = await loadCurrentUserRules();
    const blockRule = `||${domain}^`;
    const allowRule = `@@||${domain}^`;
    const withoutBlock = existing.filter((r) => r.trim() !== blockRule);
    if (withoutBlock.length !== existing.length) {
      await saveRulesMut.mutateAsync(withoutBlock);
      return;
    }
    if (withoutBlock.includes(allowRule)) {
      messageApi.info(t('pages.smartDns.alreadyAllowed'));
      return;
    }
    await saveRulesMut.mutateAsync([...withoutBlock, allowRule]);
  };

  const handleCheckHost = async () => {
    if (!testHost.trim()) return;
    const res = await HttpUtil.get<Record<string, unknown>>(
      `/panel/api/smart-dns/filtering/check-host?host=${encodeURIComponent(testHost.trim())}`,
    );
    if (res.success && res.obj) {
      setTestHostResult(res.obj);
    } else {
      messageApi.error(res.msg || 'Check failed');
    }
  };

  const handleTestUpstreams = async () => {
    const ups = effectiveSettings?.upstreams ?? [];
    const boot = effectiveSettings?.bootstrapDns ?? [];
    const res = await postJson<Record<string, string>>('/panel/api/smart-dns/test-upstreams', {
      upstreams: ups,
      bootstrapDns: boot,
    });
    if (res.success && res.obj) {
      setUpstreamTestRes(res.obj);
    } else {
      messageApi.error(res.msg || 'Upstream test failed');
    }
  };

  const topQueried = useMemo(
    () => flattenTopMap(status?.stats?.topQueriedDomains),
    [status?.stats?.topQueriedDomains],
  );
  const topBlocked = useMemo(
    () => flattenTopMap(status?.stats?.topBlockedDomains),
    [status?.stats?.topBlockedDomains],
  );
  const topClients = useMemo(
    () => flattenTopMap(status?.stats?.topClients),
    [status?.stats?.topClients],
  );
  const topUpstreams = useMemo(() => {
    const respList = flattenTopMap(status?.stats?.topUpstreamsResponses);
    const avgMap = new Map<string, number>();
    for (const item of status?.stats?.topUpstreamsAvgTime ?? []) {
      for (const [k, v] of Object.entries(item)) {
        avgMap.set(k, v * 1000);
      }
    }
    return respList.map((r) => ({
      name: r.name,
      count: r.count,
      avgMs: avgMap.get(r.name),
    }));
  }, [status?.stats?.topUpstreamsResponses, status?.stats?.topUpstreamsAvgTime]);

  const filteredActivityDomains = useMemo(() => {
    const rows = activityQuery.data?.domains ?? [];
    const needle = activitySearch.trim().toLowerCase();
    return rows.filter((r) => {
      if (activityAppFilter && r.app !== activityAppFilter) return false;
      if (!needle) return true;
      return (
        r.domain.toLowerCase().includes(needle) ||
        r.app.toLowerCase().includes(needle) ||
        r.clients.some((c) => c.toLowerCase().includes(needle))
      );
    });
  }, [activityQuery.data?.domains, activitySearch, activityAppFilter]);

  const formatTimestamp = (unixSec?: number) => {
    if (!unixSec) return '—';
    try {
      return new Date(unixSec * 1000).toLocaleTimeString(isFa ? 'fa-IR' : 'en-US', {
        hour: '2-digit',
        minute: '2-digit',
      });
    } catch {
      return '—';
    }
  };

  const formatIsoDate = (iso?: string) => {
    if (!iso || iso.startsWith('0001-')) return '—';
    try {
      return new Date(iso).toLocaleString(isFa ? 'fa-IR' : 'en-US', {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
      });
    } catch {
      return '—';
    }
  };

  const formatCheckHostReason = (reason: string) => {
    switch (reason) {
      case 'FilteredBlackList':
        return t('pages.smartDns.reasonBlockedList');
      case 'FilteredSafeBrowsing':
        return t('pages.smartDns.reasonSafeBrowsing');
      case 'FilteredParental':
        return t('pages.smartDns.reasonParental');
      case 'FilteredInvalid':
        return t('pages.smartDns.reasonBlockedInvalid');
      case 'NotFilteredWhiteList':
        return t('pages.smartDns.reasonAllowedList');
      case 'NotFilteredNotFound':
      default:
        return t('pages.smartDns.reasonNotFiltered');
    }
  };

  const installedFilterUrls = useMemo(
    () => new Set((filteringQuery.data?.filters ?? []).map((f) => f.url.trim().toLowerCase())),
    [filteringQuery.data?.filters],
  );

  const totalActiveRules = useMemo(() => {
    const blocks = (filteringQuery.data?.filters ?? [])
      .filter((f) => f.enabled)
      .reduce((acc, f) => acc + (f.rules_count ?? 0), 0);
    const allows = (filteringQuery.data?.whitelist_filters ?? [])
      .filter((f) => f.enabled)
      .reduce((acc, f) => acc + (f.rules_count ?? 0), 0);
    return blocks + allows;
  }, [filteringQuery.data?.filters, filteringQuery.data?.whitelist_filters]);

  const savedCustomRulesText = useMemo(
    () => (filteringQuery.data?.user_rules ?? []).join('\n'),
    [filteringQuery.data?.user_rules],
  );
  const customRulesDirty = customRulesText !== null && customRulesText !== savedCustomRulesText;

  const rewriteDomainSet = useMemo(
    () => new Set((rewritesQuery.data?.rules ?? []).map((r) => r.domain.trim().toLowerCase())),
    [rewritesQuery.data?.rules],
  );

  const filteredRewrites = useMemo(() => {
    const rows = rewritesQuery.data?.rules ?? [];
    const q = rewriteSearch.trim().toLowerCase();
    if (!q) return rows;
    return rows.filter(
      (r) => r.domain.toLowerCase().includes(q) || r.answer.toLowerCase().includes(q),
    );
  }, [rewritesQuery.data?.rules, rewriteSearch]);

  const handleUseServerIp = async () => {
    setDetectingServerIp(true);
    try {
      const res = await HttpUtil.get<{ publicIP?: { ipv4?: string } }>('/panel/api/server/status');
      const pubV4 = res.obj?.publicIP?.ipv4?.trim();
      if (pubV4 && pubV4 !== 'N/A' && /^\d{1,3}(\.\d{1,3}){3}$/.test(pubV4)) {
        setPresetTargetIp(pubV4);
        return;
      }
      if (status?.containerIp) {
        setPresetTargetIp(status.containerIp);
        return;
      }
      messageApi.warning(t('pages.smartDns.serverIpNotFound'));
    } catch {
      if (status?.containerIp) {
        setPresetTargetIp(status.containerIp);
      } else {
        messageApi.warning(t('pages.smartDns.serverIpNotFound'));
      }
    } finally {
      setDetectingServerIp(false);
    }
  };

  const activityCols: ColumnsType<DomainHitSummary> = [
    {
      title: t('pages.smartDns.colDomain'),
      dataIndex: 'domain',
      key: 'domain',
      render: (d: string) => <Text code>{d}</Text>,
    },
    {
      title: t('pages.smartDns.colApp'),
      dataIndex: 'app',
      key: 'app',
      render: (app: string) => <Tag color="blue">{app}</Tag>,
    },
    {
      title: t('pages.smartDns.colClients'),
      dataIndex: 'clients',
      key: 'clients',
      render: (clients: string[]) => (
        <Space size={4} wrap>
          {clients.slice(0, 4).map((c) => (
            <Tag key={c}>{c}</Tag>
          ))}
        </Space>
      ),
    },
    {
      title: t('pages.smartDns.colHits'),
      dataIndex: 'hits',
      key: 'hits',
      width: 80,
    },
    {
      title: t('pages.smartDns.colLastSeen'),
      dataIndex: 'lastSeen',
      key: 'lastSeen',
      width: 100,
      render: (ts: number) => (
        <Text type="secondary" dir="ltr">
          {formatTimestamp(ts)}
        </Text>
      ),
    },
    {
      title: t('pages.smartDns.colAction'),
      key: 'action',
      width: 170,
      render: (_, rec) =>
        rec.blocked ? (
          <Space size={4}>
            <Tag color="red" style={{ marginInlineEnd: 0 }}>
              {t('pages.smartDns.blockedBadge')}
            </Tag>
            <Button
              size="small"
              disabled={!status?.running || saveRulesMut.isPending}
              onClick={() => void handleQuickUnblockDomain(rec.domain)}
            >
              {t('pages.smartDns.unblockBtn')}
            </Button>
          </Space>
        ) : (
          <Button
            size="small"
            danger
            disabled={!status?.running || saveRulesMut.isPending}
            onClick={() => void handleQuickBlockDomain(rec.domain)}
          >
            {t('pages.smartDns.blockBtn')}
          </Button>
        ),
    },
  ];

  const detectedLanHost =
    status?.containerIp ||
    (typeof window !== 'undefined' && /^\d{1,3}(\.\d{1,3}){3}$/.test(window.location.hostname)
      ? window.location.hostname
      : '<CONTAINER_IP>');
  const activeDnsPort = status?.dnsPort ?? 5353;
  const mikrotikLanCmd = `/ip/dns/set servers=${detectedLanHost} allow-remote-requests=yes`;
  const mikrotikNatCmd = `/ip/firewall/nat/add chain=dstnat protocol=udp dst-port=53 action=dst-nat to-addresses=${detectedLanHost} to-ports=${activeDnsPort} comment="Mikrozia Smart DNS"`;

  const totalDnsQueries = status?.stats?.numDnsQueries ?? 0;
  const statsDays = status?.settings.statsDays || 1;
  const kpiQueriesTitle =
    statsDays === 30
      ? t('pages.smartDns.kpiQueries30d')
      : statsDays === 7
        ? t('pages.smartDns.kpiQueries7d')
        : t('pages.smartDns.kpiQueries');

  const jumpToQueryLog = (domain: string) => {
    if (document.activeElement instanceof HTMLElement) {
      document.activeElement.blur();
    }
    setQueryLogInitialSearch(domain);
    setActiveTab('querylog');
  };

  const renderCountWithBar = (count: number, total: number, barColor: string) => {
    const pct = total > 0 ? Math.min(100, (count * 100) / total) : 0;
    return (
      <div style={{ minWidth: 90 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 12, gap: 6 }}>
          <span dir="ltr" style={{ unicodeBidi: 'isolate', fontWeight: 600 }}>
            {count.toLocaleString()}
          </span>
          <span dir="ltr" style={{ unicodeBidi: 'isolate', opacity: 0.65 }}>
            {pct.toFixed(1)}%
          </span>
        </div>
        <div
          style={{
            height: 4,
            borderRadius: 2,
            background: 'rgba(128,128,128,0.16)',
            marginTop: 3,
            overflow: 'hidden',
          }}
        >
          <div
            style={{
              width: `${Math.max(count > 0 ? 3 : 0, pct)}%`,
              height: '100%',
              background: barColor,
              borderRadius: 2,
            }}
          />
        </div>
      </div>
    );
  };

  return (
    <ConfigProvider theme={antdThemeConfig}>
      {contextHolder}
      <Layout
        hasSider
        style={{ minHeight: '100vh' }}
        className={isDark ? (isUltra ? 'dark ultra' : 'dark') : ''}
      >
        <AppSidebar />
        <Layout>
          <Layout.Content style={{ padding: isMobile ? 12 : 24 }}>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
              <div
                style={{
                  display: 'flex',
                  flexWrap: 'wrap',
                  justifyContent: 'space-between',
                  alignItems: 'center',
                  gap: 12,
                }}
              >
                <div>
                  <Space align="center" size={10}>
                    <SafetyCertificateOutlined
                      aria-hidden
                      style={{ fontSize: 22, color: '#10b981' }}
                    />
                    <Typography.Title level={4} style={{ margin: 0 }}>
                      {t('pages.smartDns.title')}
                    </Typography.Title>
                    {status?.running ? (
                      <Tag color="green" icon={<CheckCircleOutlined aria-hidden />}>
                        {t('pages.smartDns.statusRunning')} ·{' '}
                        <span dir="ltr">:{status.dnsPort}</span>
                      </Tag>
                    ) : (
                      <Tag color="default">{t('pages.smartDns.statusStopped')}</Tag>
                    )}
                    {status?.bindXrayDns && status?.running && (
                      <Tag color="geekblue">{t('pages.smartDns.xrayConnectedBadge')}</Tag>
                    )}
                    {status?.running && !status.protectionEnabled && (
                      <Tag color="orange" icon={<PauseCircleOutlined aria-hidden />}>
                        {status.protectionPauseMs && status.protectionPauseMs > 0
                          ? t('pages.smartDns.protectionPausedMins', {
                              mins: Math.max(1, Math.ceil(status.protectionPauseMs / 60000)),
                            })
                          : t('pages.smartDns.protectionPausedBadge')}
                      </Tag>
                    )}
                  </Space>
                  <div style={{ opacity: 0.72, fontSize: 13, marginTop: 4 }}>
                    {t('pages.smartDns.subtitle')}
                  </div>
                </div>

                <Space wrap>
                  {status?.running ? (
                    <>
                      <Select
                        size="middle"
                        style={{ width: 105 }}
                        aria-label={t('pages.smartDns.statsRangeLabel')}
                        value={status.settings.statsDays || 1}
                        loading={statsIntervalMut.isPending}
                        onChange={(v) => statsIntervalMut.mutate(v)}
                        options={[
                          { label: '24h', value: 1 },
                          { label: '7d', value: 7 },
                          { label: '30d', value: 30 },
                        ]}
                      />
                      <Popconfirm
                        title={t('pages.smartDns.confirmResetStats')}
                        onConfirm={() => resetStatsMut.mutate()}
                      >
                        <Button
                          icon={<DeleteOutlined aria-hidden />}
                          loading={resetStatsMut.isPending}
                        >
                          {t('pages.smartDns.resetStatsBtn')}
                        </Button>
                      </Popconfirm>
                      <Button
                        icon={<ClearOutlined aria-hidden />}
                        loading={clearCacheMut.isPending}
                        onClick={() => clearCacheMut.mutate()}
                      >
                        {t('pages.smartDns.clearCache')}
                      </Button>
                      {status.protectionEnabled ? (
                        <Button
                          icon={<PauseCircleOutlined aria-hidden />}
                          loading={protectionMut.isPending}
                          onClick={() =>
                            protectionMut.mutate({ enabled: false, durationMs: 15 * 60000 })
                          }
                        >
                          {t('pages.smartDns.pause15m')}
                        </Button>
                      ) : (
                        <Button
                          type="primary"
                          icon={<PlayCircleOutlined aria-hidden />}
                          loading={protectionMut.isPending}
                          onClick={() => protectionMut.mutate({ enabled: true })}
                        >
                          {t('pages.smartDns.resumeProtection')}
                        </Button>
                      )}
                      <Button
                        icon={<ReloadOutlined aria-hidden />}
                        loading={toggleEngineMut.isPending}
                        onClick={() => toggleEngineMut.mutate('restart')}
                      >
                        {t('pages.smartDns.restart')}
                      </Button>
                      <Popconfirm
                        title={t('pages.smartDns.confirmStopEngine')}
                        onConfirm={() => toggleEngineMut.mutate('stop')}
                      >
                        <Button
                          danger
                          icon={<PoweroffOutlined aria-hidden />}
                          loading={toggleEngineMut.isPending}
                        >
                          {t('pages.smartDns.stop')}
                        </Button>
                      </Popconfirm>
                    </>
                  ) : (
                    <>
                      <Button
                        type="primary"
                        icon={<PlayCircleOutlined aria-hidden />}
                        disabled={!status?.binaryAvailable}
                        loading={toggleEngineMut.isPending}
                        onClick={() => toggleEngineMut.mutate('start')}
                      >
                        {t('pages.smartDns.enableAndStart')}
                      </Button>
                      {status?.enabled && (
                        <Button
                          danger
                          icon={<PoweroffOutlined aria-hidden />}
                          loading={toggleEngineMut.isPending}
                          onClick={() => toggleEngineMut.mutate('stop')}
                        >
                          {t('pages.smartDns.stop')}
                        </Button>
                      )}
                    </>
                  )}
                </Space>
              </div>

              {status && !status.binaryAvailable && (
                <Alert
                  type="info"
                  showIcon
                  message={t('pages.smartDns.binaryMissingTitle')}
                  description={t('pages.smartDns.binaryMissingDesc')}
                />
              )}

              {status?.lastError && !status.running && status.binaryAvailable && (
                <Alert type="warning" showIcon message={status.lastError} />
              )}

              <Tabs
                activeKey={activeTab}
                onChange={setActiveTab}
                items={[
                  {
                    key: 'overview',
                    label: (
                      <span>
                        <ThunderboltOutlined aria-hidden /> {t('pages.smartDns.tabOverview')}
                      </span>
                    ),
                    children: (
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
                        <Row gutter={[12, 12]}>
                          <Col xs={12} md={6}>
                            <Card size="small" style={{ height: '100%' }}>
                              <div style={{ opacity: 0.65, fontSize: 12 }}>{kpiQueriesTitle}</div>
                              <div style={{ fontSize: 24, fontWeight: 700 }}>
                                <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                  {totalDnsQueries.toLocaleString()}
                                </span>
                              </div>
                            </Card>
                          </Col>
                          <Col xs={12} md={6}>
                            <Card size="small" style={{ height: '100%' }}>
                              <div style={{ opacity: 0.65, fontSize: 12 }}>
                                {t('pages.smartDns.kpiBlocked')}
                              </div>
                              <div style={{ fontSize: 24, fontWeight: 700, color: '#ef4444' }}>
                                <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                  {(status?.stats?.numBlockedFiltering ?? 0).toLocaleString()}
                                </span>{' '}
                                <span
                                  dir="ltr"
                                  style={{ fontSize: 13, opacity: 0.75, unicodeBidi: 'isolate' }}
                                >
                                  ({(status?.stats?.blockedPct ?? 0).toFixed(1)}%)
                                </span>
                              </div>
                            </Card>
                          </Col>
                          <Col xs={12} md={6}>
                            <Card size="small" style={{ height: '100%' }}>
                              <div style={{ opacity: 0.65, fontSize: 12 }}>
                                {t('pages.smartDns.kpiAvgSpeed')}
                              </div>
                              <div style={{ fontSize: 24, fontWeight: 700, color: '#10b981' }}>
                                <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                  {(status?.stats?.avgProcessingTimeMs ?? 0).toFixed(1)} ms
                                </span>
                              </div>
                            </Card>
                          </Col>
                          <Col xs={12} md={6}>
                            <Card size="small" style={{ height: '100%' }}>
                              <div style={{ opacity: 0.65, fontSize: 12 }}>
                                {t('pages.smartDns.kpiCache')}
                              </div>
                              <div
                                style={{
                                  fontSize: 24,
                                  fontWeight: 700,
                                  display: 'flex',
                                  alignItems: 'center',
                                  flexWrap: 'wrap',
                                  gap: 6,
                                }}
                              >
                                <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                  {status?.settings.cacheSizeMb ?? 4} MB
                                </span>
                                {(status?.stats?.cacheHitPct ?? 0) > 0 && (
                                  <Tag color="cyan" style={{ marginInlineEnd: 0 }}>
                                    <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                      {(status?.stats?.cacheHitPct ?? 0).toFixed(0)}%
                                    </span>{' '}
                                    {t('pages.smartDns.cacheHitBadge')}
                                  </Tag>
                                )}
                                {status?.settings.optimisticCache && (
                                  <Tag color="green" style={{ marginInlineEnd: 0 }}>
                                    {t('pages.smartDns.optimisticBadge')}
                                  </Tag>
                                )}
                              </div>
                            </Card>
                          </Col>
                        </Row>

                        <SmartDnsCharts
                          timeUnits={status?.stats?.timeUnits}
                          statsDays={statsDays}
                          dnsQueries={status?.stats?.dnsQueries}
                          blockedFiltering={status?.stats?.blockedFiltering}
                          numReplacedSafebrowsing={status?.stats?.numReplacedSafebrowsing}
                          numReplacedParental={status?.stats?.numReplacedParental}
                          numReplacedSafesearch={status?.stats?.numReplacedSafesearch}
                        />

                        <Row gutter={[12, 12]}>
                          <Col xs={24} lg={12}>
                            <Card
                              size="small"
                              style={{ height: '100%' }}
                              title={t('pages.smartDns.topQueried')}
                            >
                              <Table
                                size="small"
                                rowKey="name"
                                pagination={false}
                                dataSource={topQueried}
                                locale={{
                                  emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} />,
                                }}
                                columns={[
                                  {
                                    title: t('pages.smartDns.colDomain'),
                                    dataIndex: 'name',
                                    render: (v: string) => (
                                      <Button
                                        type="link"
                                        size="small"
                                        style={{ padding: 0, height: 'auto' }}
                                        onClick={() => jumpToQueryLog(v)}
                                      >
                                        <Text code>
                                          <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                            {v}
                                          </span>
                                        </Text>
                                      </Button>
                                    ),
                                  },
                                  {
                                    title: t('pages.smartDns.colHits'),
                                    dataIndex: 'count',
                                    width: 140,
                                    render: (c: number) =>
                                      renderCountWithBar(c, totalDnsQueries, '#3b82f6'),
                                  },
                                ]}
                              />
                            </Card>
                          </Col>
                          <Col xs={24} lg={12}>
                            <Card
                              size="small"
                              style={{ height: '100%' }}
                              title={t('pages.smartDns.topBlocked')}
                            >
                              <Table
                                size="small"
                                rowKey="name"
                                pagination={false}
                                dataSource={topBlocked}
                                locale={{
                                  emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} />,
                                }}
                                columns={[
                                  {
                                    title: t('pages.smartDns.colDomain'),
                                    dataIndex: 'name',
                                    render: (v: string) => (
                                      <Button
                                        type="link"
                                        size="small"
                                        style={{ padding: 0, height: 'auto' }}
                                        onClick={() => jumpToQueryLog(v)}
                                      >
                                        <Text code>
                                          <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                            {v}
                                          </span>
                                        </Text>
                                      </Button>
                                    ),
                                  },
                                  {
                                    title: t('pages.smartDns.colHits'),
                                    dataIndex: 'count',
                                    width: 140,
                                    render: (c: number) =>
                                      renderCountWithBar(
                                        c,
                                        status?.stats?.numBlockedFiltering ?? totalDnsQueries,
                                        '#ef4444',
                                      ),
                                  },
                                ]}
                              />
                            </Card>
                          </Col>
                        </Row>

                        <Row gutter={[12, 12]}>
                          <Col xs={24} lg={12}>
                            <Card
                              size="small"
                              style={{ height: '100%' }}
                              title={t('pages.smartDns.topClientsTitle')}
                            >
                              <Table
                                size="small"
                                rowKey="name"
                                pagination={false}
                                dataSource={topClients}
                                locale={{
                                  emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} />,
                                }}
                                columns={[
                                  {
                                    title: t('pages.smartDns.colClient'),
                                    dataIndex: 'name',
                                    render: (v: string) => (
                                      <Space size={6} wrap>
                                        <Text code>
                                          <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                            {v}
                                          </span>
                                        </Text>
                                        {(v === '127.0.0.1' || v === '::1') && (
                                          <Tag color="geekblue" style={{ marginInlineEnd: 0 }}>
                                            {t('pages.smartDns.xrayLoopbackLabel')}
                                          </Tag>
                                        )}
                                      </Space>
                                    ),
                                  },
                                  {
                                    title: t('pages.smartDns.colHits'),
                                    dataIndex: 'count',
                                    width: 140,
                                    render: (c: number) =>
                                      renderCountWithBar(c, totalDnsQueries, '#10b981'),
                                  },
                                ]}
                              />
                            </Card>
                          </Col>
                          <Col xs={24} lg={12}>
                            <Card
                              size="small"
                              style={{ height: '100%' }}
                              title={t('pages.smartDns.topUpstreamsTitle')}
                            >
                              <Table
                                size="small"
                                rowKey="name"
                                pagination={false}
                                dataSource={topUpstreams}
                                locale={{
                                  emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} />,
                                }}
                                columns={[
                                  {
                                    title: t('pages.smartDns.colUpstream'),
                                    dataIndex: 'name',
                                    render: (v: string) => (
                                      <Text code>
                                        <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                          {v}
                                        </span>
                                      </Text>
                                    ),
                                  },
                                  {
                                    title: t('pages.smartDns.colHits'),
                                    dataIndex: 'count',
                                    width: 110,
                                    render: (c: number) => (
                                      <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                        {c.toLocaleString()}
                                      </span>
                                    ),
                                  },
                                  {
                                    title: t('pages.smartDns.colLatency'),
                                    dataIndex: 'avgMs',
                                    width: 95,
                                    render: (ms?: number) => (
                                      <span
                                        dir="ltr"
                                        style={{
                                          unicodeBidi: 'isolate',
                                          opacity: 0.75,
                                          fontWeight: 500,
                                        }}
                                      >
                                        {typeof ms === 'number' ? `${ms.toFixed(1)} ms` : '—'}
                                      </span>
                                    ),
                                  },
                                ]}
                              />
                            </Card>
                          </Col>
                        </Row>

                        <Card size="small" title={t('pages.smartDns.mikrotikLanTitle')}>
                          <Space direction="vertical" style={{ width: '100%' }} size={8}>
                            <Text type="secondary">{t('pages.smartDns.mikrotikLanDesc')}</Text>
                            {activeDnsPort !== 53 && (
                              <Alert
                                type="info"
                                showIcon
                                message={t('pages.smartDns.mikrotikPort53Hint', {
                                  port: activeDnsPort,
                                })}
                              />
                            )}
                            <Space wrap>
                              <Text code>
                                <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                  {activeDnsPort === 53 ? mikrotikLanCmd : mikrotikNatCmd}
                                </span>
                              </Text>
                              <Button
                                size="small"
                                icon={<CopyOutlined aria-hidden />}
                                onClick={() => {
                                  void navigator.clipboard.writeText(
                                    activeDnsPort === 53 ? mikrotikLanCmd : mikrotikNatCmd,
                                  );
                                  messageApi.success(t('pages.smartDns.copied'));
                                }}
                              >
                                {t('pages.smartDns.copyBtn')}
                              </Button>
                            </Space>
                          </Space>
                        </Card>
                      </div>
                    ),
                  },
                  {
                    key: 'querylog',
                    label: (
                      <span>
                        <UnorderedListOutlined aria-hidden /> {t('pages.smartDns.tabQueryLog')}
                      </span>
                    ),
                    children: (
                      <SmartDnsQueryLogTab
                        running={status?.running ?? false}
                        active={activeTab === 'querylog'}
                        isFa={isFa}
                        isMobile={isMobile.isMobile}
                        mutatingRules={saveRulesMut.isPending}
                        search={queryLogInitialSearch}
                        onSearchChange={setQueryLogInitialSearch}
                        onQuickBlock={handleQuickBlockDomain}
                        onQuickUnblock={handleQuickUnblockDomain}
                        onClearLog={async () => {
                          await postJson('/panel/api/smart-dns/querylog/clear', {});
                          messageApi.success(t('pages.smartDns.actionSuccess'));
                        }}
                      />
                    ),
                  },
                  {
                    key: 'activity',
                    label: (
                      <span>
                        <EyeOutlined aria-hidden /> {t('pages.smartDns.tabActivity')}
                      </span>
                    ),
                    children: (
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
                        <Card size="small">
                          <div
                            style={{
                              display: 'flex',
                              flexWrap: 'wrap',
                              justifyContent: 'space-between',
                              alignItems: 'center',
                              gap: 12,
                            }}
                          >
                            <Space wrap>
                              <Switch
                                aria-label={t('pages.smartDns.activityToggleLabel')}
                                checked={effectiveSettings?.activityMonitorEnabled ?? false}
                                loading={saveSettingsMut.isPending}
                                onChange={(checked) => {
                                  if (!effectiveSettings) return;
                                  saveSettingsMut.mutate({
                                    ...effectiveSettings,
                                    activityMonitorEnabled: checked,
                                  });
                                }}
                              />
                              <Text strong>{t('pages.smartDns.activityToggleLabel')}</Text>
                              <Tag color="cyan">{t('pages.smartDns.ramOnlyBadge')}</Tag>
                            </Space>

                            <Space wrap>
                              <Select
                                style={{ minWidth: 180 }}
                                aria-label={t('pages.smartDns.allClients')}
                                value={activityClient}
                                onChange={setActivityClient}
                                options={[
                                  { label: t('pages.smartDns.allClients'), value: 'all' },
                                  ...(activityQuery.data?.clients ?? []).map((c) => ({
                                    label: c,
                                    value: c,
                                  })),
                                ]}
                              />
                              <Segmented
                                value={activityHours}
                                onChange={(v) => setActivityHours(Number(v))}
                                options={[
                                  { label: '1h', value: 1 },
                                  { label: '6h', value: 6 },
                                  { label: '24h', value: 24 },
                                ]}
                              />
                              <Button
                                size="small"
                                icon={<DeleteOutlined aria-hidden />}
                                onClick={async () => {
                                  await postJson('/panel/api/smart-dns/activity/clear', {});
                                  invalidateAll();
                                }}
                              >
                                {t('pages.smartDns.clearActivity')}
                              </Button>
                            </Space>
                          </div>
                          <div style={{ fontSize: 12, opacity: 0.7, marginTop: 8 }}>
                            {t('pages.smartDns.activityPrivacyHint')}
                          </div>
                        </Card>

                        {(activityQuery.data?.apps?.length ?? 0) > 0 && (
                          <Card size="small" title={t('pages.smartDns.detectedAppsTitle')}>
                            <Space size={[8, 8]} wrap>
                              {activityQuery.data?.apps.map((a) => {
                                const selected = activityAppFilter === a.app;
                                return (
                                  <Tag
                                    key={a.app}
                                    color={selected ? 'blue' : 'processing'}
                                    style={{
                                      padding: '4px 10px',
                                      fontSize: 13,
                                      cursor: 'pointer',
                                      fontWeight: selected ? 600 : undefined,
                                    }}
                                    onClick={() => setActivityAppFilter(selected ? '' : a.app)}
                                  >
                                    <span dir="ltr">
                                      <strong>{a.app}</strong> · {a.hits}
                                    </span>{' '}
                                    ({a.uniqueClients} {t('pages.smartDns.clientsUnit')})
                                  </Tag>
                                );
                              })}
                            </Space>
                          </Card>
                        )}

                        <Card
                          size="small"
                          title={t('pages.smartDns.visitedDomainsTitle')}
                          extra={
                            <Input
                              allowClear
                              size="small"
                              prefix={<SearchOutlined aria-hidden />}
                              aria-label={t('pages.smartDns.activitySearchPlaceholder')}
                              placeholder={t('pages.smartDns.activitySearchPlaceholder')}
                              value={activitySearch}
                              onChange={(e) => setActivitySearch(e.target.value)}
                              style={{ width: isMobile ? 180 : 280 }}
                            />
                          }
                        >
                          <Table<DomainHitSummary>
                            size="small"
                            rowKey="domain"
                            columns={activityCols}
                            dataSource={filteredActivityDomains}
                            pagination={{ pageSize: 15, hideOnSinglePage: true }}
                            locale={{
                              emptyText: (
                                <Empty
                                  image={Empty.PRESENTED_IMAGE_SIMPLE}
                                  description={
                                    effectiveSettings?.activityMonitorEnabled
                                      ? t('pages.smartDns.activityEmpty')
                                      : t('pages.smartDns.activityDisabledHint')
                                  }
                                />
                              ),
                            }}
                          />
                        </Card>
                      </div>
                    ),
                  },
                  {
                    key: 'filtering',
                    label: (
                      <span>
                        <SafetyCertificateOutlined aria-hidden /> {t('pages.smartDns.tabFiltering')}
                      </span>
                    ),
                    children: (
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
                        <SmartDnsProtectionSection
                          running={status?.running ?? false}
                          isFa={isFa}
                          filteringEnabled={filteringQuery.data?.enabled ?? true}
                          filteringInterval={filteringQuery.data?.interval ?? 24}
                          totalActiveRules={totalActiveRules}
                          whitelistFilters={filteringQuery.data?.whitelist_filters ?? []}
                          formatIsoDate={formatIsoDate}
                          onRefreshFiltering={invalidateAll}
                          onGoToLanClients={() => setActiveTab('settings')}
                        />
                        <Card
                          size="small"
                          title={t('pages.smartDns.blocklistsTitle')}
                          extra={
                            <Button
                              size="small"
                              icon={<ReloadOutlined aria-hidden />}
                              disabled={!status?.running}
                              onClick={async () => {
                                await postJson('/panel/api/smart-dns/filtering/refresh', {});
                                messageApi.success(t('pages.smartDns.actionSuccess'));
                                invalidateAll();
                              }}
                            >
                              {t('pages.smartDns.refreshLists')}
                            </Button>
                          }
                        >
                          <Space direction="vertical" style={{ width: '100%' }} size={12}>
                            <Space wrap>
                              {(filteringQuery.data?.presets ?? []).map((p) => {
                                const alreadyAdded = installedFilterUrls.has(
                                  p.url.trim().toLowerCase(),
                                );
                                return (
                                  <Button
                                    key={p.id}
                                    size="small"
                                    icon={
                                      alreadyAdded ? (
                                        <CheckCircleOutlined aria-hidden />
                                      ) : (
                                        <PlusOutlined aria-hidden />
                                      )
                                    }
                                    disabled={!status?.running || alreadyAdded}
                                    onClick={() =>
                                      addBlocklistMut.mutate({
                                        name: isFa ? p.nameFa : p.nameEn,
                                        url: p.url,
                                      })
                                    }
                                  >
                                    {isFa ? p.nameFa : p.nameEn}
                                    {alreadyAdded ? ` (${t('pages.smartDns.addedBadge')})` : ''}
                                  </Button>
                                );
                              })}
                            </Space>
                            <Space wrap style={{ width: '100%' }}>
                              <Input
                                aria-label={t('pages.smartDns.listNamePlaceholder')}
                                placeholder={t('pages.smartDns.listNamePlaceholder')}
                                value={newListName}
                                onChange={(e) => setNewListName(e.target.value)}
                                style={{ width: 200 }}
                              />
                              <Input
                                dir="ltr"
                                aria-label="Blocklist URL"
                                placeholder="https://small.oisd.nl/"
                                value={newListUrl}
                                onChange={(e) => setNewListUrl(e.target.value)}
                                style={{ width: 320 }}
                              />
                              <Button
                                type="primary"
                                icon={<PlusOutlined aria-hidden />}
                                disabled={!status?.running || !newListUrl.trim()}
                                loading={addBlocklistMut.isPending}
                                onClick={() =>
                                  addBlocklistMut.mutate({
                                    name: newListName || newListUrl,
                                    url: newListUrl,
                                  })
                                }
                              >
                                {t('pages.smartDns.addBtn')}
                              </Button>
                            </Space>
                            <Table<BlocklistItem>
                              size="small"
                              rowKey="url"
                              pagination={false}
                              dataSource={filteringQuery.data?.filters ?? []}
                              locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
                              columns={[
                                {
                                  title: t('pages.smartDns.colName'),
                                  dataIndex: 'name',
                                  render: (name: string, rec) => (
                                    <div style={{ minWidth: 0 }}>
                                      <div style={{ fontWeight: 500 }}>{name}</div>
                                      <a
                                        href={rec.url}
                                        target="_blank"
                                        rel="noopener noreferrer"
                                        dir="ltr"
                                        title={rec.url}
                                        style={{
                                          display: 'inline-block',
                                          maxWidth: 380,
                                          overflow: 'hidden',
                                          textOverflow: 'ellipsis',
                                          whiteSpace: 'nowrap',
                                          fontSize: 11,
                                          opacity: 0.72,
                                          unicodeBidi: 'isolate',
                                        }}
                                      >
                                        {rec.url}
                                      </a>
                                    </div>
                                  ),
                                },
                                {
                                  title: t('pages.smartDns.colRules'),
                                  dataIndex: 'rules_count',
                                  width: 110,
                                  render: (n: number) => (
                                    <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                      {(n ?? 0).toLocaleString()}
                                    </span>
                                  ),
                                },
                                {
                                  title: t('pages.smartDns.colUpdated'),
                                  dataIndex: 'last_updated',
                                  width: 150,
                                  render: (v?: string) => (
                                    <Text type="secondary">{formatIsoDate(v)}</Text>
                                  ),
                                },
                                {
                                  title: t('pages.smartDns.colEnabled'),
                                  dataIndex: 'enabled',
                                  width: 90,
                                  render: (_, rec) => (
                                    <Switch
                                      size="small"
                                      aria-label={rec.name}
                                      checked={rec.enabled}
                                      onChange={() =>
                                        toggleBlocklistMut.mutate({
                                          name: rec.name,
                                          url: rec.url,
                                          enabled: !rec.enabled,
                                        })
                                      }
                                    />
                                  ),
                                },
                                {
                                  title: t('pages.smartDns.colAction'),
                                  key: 'actions',
                                  width: 96,
                                  render: (_, rec) => (
                                    <Space size={4}>
                                      <Button
                                        size="small"
                                        aria-label={t('pages.smartDns.editFilterTitle')}
                                        icon={<EditOutlined aria-hidden />}
                                        disabled={!status?.running}
                                        onClick={() => {
                                          setEditingBlocklist(rec);
                                          setEditBlocklistName(rec.name);
                                          setEditBlocklistUrl(rec.url);
                                        }}
                                      />
                                      <Popconfirm
                                        title={t('pages.smartDns.confirmDelete')}
                                        onConfirm={() => removeBlocklistMut.mutate(rec.url)}
                                      >
                                        <Button
                                          size="small"
                                          danger
                                          aria-label={t('pages.smartDns.deleteBtn')}
                                          icon={<DeleteOutlined aria-hidden />}
                                        />
                                      </Popconfirm>
                                    </Space>
                                  ),
                                },
                              ]}
                            />
                          </Space>
                        </Card>

                        <Row gutter={[12, 12]}>
                          <Col xs={24} lg={12}>
                            <Card size="small" title={t('pages.smartDns.hostTestTitle')}>
                              <Space.Compact style={{ width: '100%' }}>
                                <Input
                                  allowClear
                                  dir="ltr"
                                  aria-label={t('pages.smartDns.hostTestTitle')}
                                  placeholder="ads.google.com"
                                  value={testHost}
                                  onChange={(e) => setTestHost(e.target.value)}
                                  onPressEnter={() => void handleCheckHost()}
                                />
                                <Button
                                  type="primary"
                                  icon={<SearchOutlined aria-hidden />}
                                  disabled={!status?.running}
                                  onClick={() => void handleCheckHost()}
                                >
                                  {t('pages.smartDns.checkBtn')}
                                </Button>
                              </Space.Compact>
                              {testHostResult && (
                                <div style={{ marginTop: 10 }}>
                                  <Tag
                                    color={
                                      String(testHostResult.reason ?? '').startsWith('Filtered')
                                        ? 'red'
                                        : 'green'
                                    }
                                  >
                                    {formatCheckHostReason(
                                      String(testHostResult.reason ?? 'NotFilteredNotFound'),
                                    )}
                                  </Tag>
                                  {(() => {
                                    const rulesArr = Array.isArray(testHostResult.rules)
                                      ? (testHostResult.rules as {
                                          text?: string;
                                          filter_list_id?: number;
                                        }[])
                                      : [];
                                    const matchedRule =
                                      rulesArr[0]?.text ||
                                      (testHostResult.rule ? String(testHostResult.rule) : '');
                                    const listId = rulesArr[0]?.filter_list_id;
                                    const listName =
                                      typeof listId === 'number'
                                        ? filteringQuery.data?.filters?.find((f) => f.id === listId)
                                            ?.name
                                        : undefined;
                                    return (
                                      <>
                                        {matchedRule && (
                                          <Text code style={{ marginInlineStart: 8 }}>
                                            {matchedRule}
                                          </Text>
                                        )}
                                        {listName && (
                                          <Tag style={{ marginInlineStart: 8 }}>{listName}</Tag>
                                        )}
                                      </>
                                    );
                                  })()}
                                </div>
                              )}
                            </Card>
                          </Col>
                          <Col xs={24} lg={12}>
                            <Card size="small" title={t('pages.smartDns.customRulesTitle')}>
                              <Input.TextArea
                                dir="ltr"
                                rows={4}
                                aria-label={t('pages.smartDns.customRulesTitle')}
                                placeholder={'||ads.example.com^\n@@||trusted.example.com^'}
                                value={customRulesText ?? savedCustomRulesText}
                                onChange={(e) => setCustomRulesText(e.target.value)}
                              />
                              <Space style={{ marginTop: 8 }}>
                                <Button
                                  type="primary"
                                  disabled={!status?.running || !customRulesDirty}
                                  loading={saveRulesMut.isPending}
                                  onClick={() => {
                                    const lines = (customRulesText ?? savedCustomRulesText)
                                      .split('\n')
                                      .map((l) => l.trim())
                                      .filter(Boolean);
                                    saveRulesMut.mutate(lines);
                                  }}
                                >
                                  {t('pages.smartDns.saveRulesBtn')}
                                </Button>
                                {customRulesDirty && (
                                  <Button onClick={() => setCustomRulesText(null)}>
                                    {t('pages.smartDns.discardChangesBtn')}
                                  </Button>
                                )}
                              </Space>
                              <Collapse
                                ghost
                                size="small"
                                style={{ marginTop: 6 }}
                                items={[
                                  {
                                    key: 'syntax',
                                    label: (
                                      <Text type="secondary" style={{ fontSize: 12 }}>
                                        {t('pages.smartDns.syntaxGuideTitle')}
                                      </Text>
                                    ),
                                    children: (
                                      <div
                                        style={{
                                          display: 'flex',
                                          flexDirection: 'column',
                                          gap: 4,
                                          fontSize: 12,
                                        }}
                                      >
                                        <div>
                                          <Text code dir="ltr">
                                            ||ads.example.com^
                                          </Text>{' '}
                                          — {t('pages.smartDns.syntaxBlockDomain')}
                                        </div>
                                        <div>
                                          <Text code dir="ltr">
                                            @@||trusted.example.com^
                                          </Text>{' '}
                                          — {t('pages.smartDns.syntaxAllowDomain')}
                                        </div>
                                        <div>
                                          <Text code dir="ltr">
                                            127.0.0.1 local.test
                                          </Text>{' '}
                                          — {t('pages.smartDns.syntaxHostsEntry')}
                                        </div>
                                        <div>
                                          <Text code dir="ltr">
                                            ||example.com^$client=&apos;192.168.88.50&apos;
                                          </Text>{' '}
                                          — {t('pages.smartDns.syntaxClientRule')}
                                        </div>
                                        <div>
                                          <Text code dir="ltr">
                                            ||example.com^$dnstype=AAAA
                                          </Text>{' '}
                                          — {t('pages.smartDns.syntaxDnsType')}
                                        </div>
                                        <div>
                                          <Text code dir="ltr">
                                            ! comment
                                          </Text>{' '}
                                          — {t('pages.smartDns.syntaxComment')}
                                        </div>
                                      </div>
                                    ),
                                  },
                                ]}
                              />
                            </Card>
                          </Col>
                        </Row>

                        <Card
                          size="small"
                          title={t('pages.smartDns.rewritesTitle')}
                          extra={
                            <Input
                              allowClear
                              size="small"
                              aria-label={t('pages.smartDns.searchRewritesPlaceholder')}
                              prefix={<SearchOutlined aria-hidden />}
                              placeholder={t('pages.smartDns.searchRewritesPlaceholder')}
                              value={rewriteSearch}
                              onChange={(e) => setRewriteSearch(e.target.value)}
                              style={{ width: 200 }}
                            />
                          }
                        >
                          <Space direction="vertical" style={{ width: '100%' }} size={12}>
                            <Space wrap>
                              <Input
                                dir="ltr"
                                aria-label={t('pages.smartDns.presetTargetPlaceholder')}
                                placeholder={t('pages.smartDns.presetTargetPlaceholder')}
                                value={presetTargetIp}
                                onChange={(e) => setPresetTargetIp(e.target.value)}
                                style={{ width: 220 }}
                              />
                              <Button
                                size="small"
                                icon={<AimOutlined aria-hidden />}
                                loading={detectingServerIp}
                                onClick={() => void handleUseServerIp()}
                              >
                                {t('pages.smartDns.useServerIpBtn')}
                              </Button>
                              {(rewritesQuery.data?.presets ?? []).map((p) => {
                                const applied =
                                  p.domains.length > 0 &&
                                  p.domains.every((d) => rewriteDomainSet.has(d.toLowerCase()));
                                return (
                                  <Tooltip
                                    key={p.id}
                                    title={
                                      <div>
                                        <div>{isFa ? p.descFa : p.descEn}</div>
                                        <div
                                          dir="ltr"
                                          style={{
                                            marginTop: 4,
                                            fontSize: 11,
                                            opacity: 0.85,
                                            fontFamily: 'monospace',
                                          }}
                                        >
                                          {p.domains.join(', ')}
                                        </div>
                                      </div>
                                    }
                                  >
                                    <Button
                                      size="small"
                                      icon={
                                        applied ? (
                                          <CheckCircleOutlined
                                            aria-hidden
                                            style={{ color: '#10b981' }}
                                          />
                                        ) : undefined
                                      }
                                      disabled={!status?.running || !presetTargetIp.trim()}
                                      loading={applyPresetMut.isPending}
                                      onClick={() =>
                                        applyPresetMut.mutate({
                                          presetId: p.id,
                                          targetIp: presetTargetIp.trim(),
                                        })
                                      }
                                    >
                                      {isFa ? p.nameFa : p.nameEn}
                                      {applied ? ` (${t('pages.smartDns.addedBadge')})` : ''}
                                    </Button>
                                  </Tooltip>
                                );
                              })}
                            </Space>
                            <Space wrap>
                              <Input
                                dir="ltr"
                                aria-label={t('pages.smartDns.colDomain')}
                                placeholder="*.playstation.net"
                                value={rewriteDomain}
                                onChange={(e) => setRewriteDomain(e.target.value)}
                                style={{ width: 220 }}
                              />
                              <Input
                                dir="ltr"
                                aria-label={t('pages.smartDns.colAnswer')}
                                placeholder="1.2.3.4"
                                value={rewriteAnswer}
                                onChange={(e) => setRewriteAnswer(e.target.value)}
                                style={{ width: 180 }}
                              />
                              <Button
                                type="primary"
                                icon={<PlusOutlined aria-hidden />}
                                disabled={
                                  !status?.running || !rewriteDomain.trim() || !rewriteAnswer.trim()
                                }
                                loading={addRewriteMut.isPending}
                                onClick={() =>
                                  addRewriteMut.mutate({
                                    domain: rewriteDomain,
                                    answer: rewriteAnswer,
                                  })
                                }
                              >
                                {t('pages.smartDns.addRewriteBtn')}
                              </Button>
                            </Space>
                            <Table<RewriteRule>
                              size="small"
                              rowKey={(r) => `${r.domain}-${r.answer}`}
                              pagination={{ pageSize: 20, hideOnSinglePage: true }}
                              dataSource={filteredRewrites}
                              locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
                              columns={[
                                {
                                  title: t('pages.smartDns.colDomain'),
                                  dataIndex: 'domain',
                                  render: (v: string) => (
                                    <Text code>
                                      <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                        {v}
                                      </span>
                                    </Text>
                                  ),
                                },
                                {
                                  title: t('pages.smartDns.colAnswer'),
                                  dataIndex: 'answer',
                                  render: (v: string) => (
                                    <Text code>
                                      <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                        {v}
                                      </span>
                                    </Text>
                                  ),
                                },
                                {
                                  title: t('pages.smartDns.colEnabled'),
                                  key: 'enabled',
                                  width: 85,
                                  render: (_, rec) => (
                                    <Switch
                                      size="small"
                                      aria-label={rec.domain}
                                      checked={rec.enabled !== false}
                                      disabled={!status?.running || updateRewriteMut.isPending}
                                      onChange={(checked) =>
                                        updateRewriteMut.mutate({
                                          target: rec,
                                          update: {
                                            domain: rec.domain,
                                            answer: rec.answer,
                                            enabled: checked,
                                          },
                                        })
                                      }
                                    />
                                  ),
                                },
                                {
                                  title: t('pages.smartDns.colAction'),
                                  key: 'actions',
                                  width: 96,
                                  render: (_, rec) => (
                                    <Space size={4}>
                                      <Button
                                        size="small"
                                        aria-label={t('pages.smartDns.editRewriteTitle')}
                                        icon={<EditOutlined aria-hidden />}
                                        disabled={!status?.running}
                                        onClick={() => {
                                          setEditingRewrite(rec);
                                          setEditRewriteDomain(rec.domain);
                                          setEditRewriteAnswer(rec.answer);
                                        }}
                                      />
                                      <Popconfirm
                                        title={t('pages.smartDns.confirmDelete')}
                                        onConfirm={() => deleteRewriteMut.mutate(rec)}
                                      >
                                        <Button
                                          size="small"
                                          danger
                                          aria-label={t('pages.smartDns.deleteBtn')}
                                          icon={<DeleteOutlined aria-hidden />}
                                        />
                                      </Popconfirm>
                                    </Space>
                                  ),
                                },
                              ]}
                            />
                          </Space>
                        </Card>
                      </div>
                    ),
                  },
                  {
                    key: 'settings',
                    label: (
                      <span>
                        <SettingOutlined aria-hidden /> {t('pages.smartDns.tabSettings')}
                      </span>
                    ),
                    children: effectiveSettings ? (
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
                        <Card
                          size="small"
                          title={t('pages.smartDns.sectionPerformanceTitle')}
                          extra={
                            <Space>
                              {draftSettings && (
                                <Button size="small" onClick={() => setDraftSettings(null)}>
                                  {t('pages.smartDns.discardChangesBtn')}
                                </Button>
                              )}
                              <Button
                                size="small"
                                type="primary"
                                disabled={!draftSettings}
                                loading={saveSettingsMut.isPending}
                                onClick={() => saveSettingsMut.mutate(effectiveSettings)}
                              >
                                {t('pages.smartDns.saveSettingsBtn')}
                              </Button>
                            </Space>
                          }
                        >
                          <Row gutter={[16, 16]}>
                            <Col xs={24} md={6}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.dnsPortLabel')}
                              </div>
                              <InputNumber
                                min={1}
                                max={65535}
                                style={{ width: '100%' }}
                                aria-label={t('pages.smartDns.dnsPortLabel')}
                                value={effectiveSettings.dnsPort}
                                onChange={(v) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    dnsPort: Number(v || 5353),
                                  })
                                }
                              />
                            </Col>
                            <Col xs={24} md={6}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.cacheSizeLabel')}
                              </div>
                              <InputNumber
                                min={1}
                                max={64}
                                suffix="MB"
                                style={{ width: '100%' }}
                                aria-label={t('pages.smartDns.cacheSizeLabel')}
                                value={effectiveSettings.cacheSizeMb}
                                onChange={(v) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    cacheSizeMb: Number(v || 4),
                                  })
                                }
                              />
                            </Col>
                            <Col xs={24} md={6}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.cacheTtlMinLabel')}
                              </div>
                              <InputNumber
                                min={0}
                                max={86400}
                                suffix="s"
                                style={{ width: '100%' }}
                                aria-label={t('pages.smartDns.cacheTtlMinLabel')}
                                value={effectiveSettings.cacheTtlMin ?? 60}
                                onChange={(v) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    cacheTtlMin: Number(v ?? 60),
                                  })
                                }
                              />
                            </Col>
                            <Col xs={24} md={6}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.cacheTtlMaxLabel')}
                              </div>
                              <InputNumber
                                min={60}
                                max={604800}
                                suffix="s"
                                style={{ width: '100%' }}
                                aria-label={t('pages.smartDns.cacheTtlMaxLabel')}
                                value={effectiveSettings.cacheTtlMax ?? 86400}
                                onChange={(v) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    cacheTtlMax: Number(v ?? 86400),
                                  })
                                }
                              />
                            </Col>
                            <Col xs={24} md={12}>
                              <Space>
                                <Switch
                                  aria-label={t('pages.smartDns.optimisticCacheLabel')}
                                  checked={effectiveSettings.optimisticCache}
                                  onChange={(checked) =>
                                    setDraftSettings({
                                      ...effectiveSettings,
                                      optimisticCache: checked,
                                    })
                                  }
                                />
                                <span>{t('pages.smartDns.optimisticCacheLabel')}</span>
                              </Space>
                            </Col>
                            <Col xs={24} md={12}>
                              <Space>
                                <Switch
                                  aria-label={t('pages.smartDns.bindXrayDnsLabel')}
                                  checked={effectiveSettings.bindXrayDns}
                                  onChange={(checked) =>
                                    setDraftSettings({ ...effectiveSettings, bindXrayDns: checked })
                                  }
                                />
                                <span>{t('pages.smartDns.bindXrayDnsLabel')}</span>
                              </Space>
                            </Col>
                            <Col xs={24}>
                              <div style={{ fontSize: 12, opacity: 0.7 }}>
                                {t('pages.smartDns.restartImpactHint')}
                              </div>
                            </Col>
                          </Row>
                        </Card>

                        <Card size="small" title={t('pages.smartDns.sectionUpstreamsTitle')}>
                          <Row gutter={[16, 16]}>
                            <Col xs={24} md={8}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.upstreamModeLabel')}
                              </div>
                              <Select
                                style={{ width: '100%' }}
                                aria-label={t('pages.smartDns.upstreamModeLabel')}
                                value={effectiveSettings.upstreamMode}
                                onChange={(v) =>
                                  setDraftSettings({ ...effectiveSettings, upstreamMode: v })
                                }
                                options={[
                                  { label: t('pages.smartDns.modeFastest'), value: 'fastest_addr' },
                                  { label: t('pages.smartDns.modeParallel'), value: 'parallel' },
                                  {
                                    label: t('pages.smartDns.modeLoadBalance'),
                                    value: 'load_balance',
                                  },
                                ]}
                              />
                            </Col>
                            <Col xs={24} md={8}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.upstreamTimeoutLabel')}
                              </div>
                              <InputNumber
                                min={1}
                                max={60}
                                suffix="s"
                                style={{ width: '100%' }}
                                aria-label={t('pages.smartDns.upstreamTimeoutLabel')}
                                value={effectiveSettings.upstreamTimeout ?? 10}
                                onChange={(v) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    upstreamTimeout: Number(v ?? 10),
                                  })
                                }
                              />
                            </Col>
                            <Col xs={24} md={8}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.queryLogHoursLabel')}
                              </div>
                              <Select
                                style={{ width: '100%' }}
                                aria-label={t('pages.smartDns.queryLogHoursLabel')}
                                value={effectiveSettings.queryLogHours || 24}
                                onChange={(v) =>
                                  setDraftSettings({ ...effectiveSettings, queryLogHours: v })
                                }
                                options={[
                                  { label: '6h', value: 6 },
                                  { label: '24h', value: 24 },
                                  { label: '72h', value: 72 },
                                  { label: '168h (7d)', value: 168 },
                                ]}
                              />
                            </Col>
                            <Col xs={24}>
                              <Space wrap size={6} style={{ marginBottom: 8 }}>
                                <Text type="secondary" style={{ fontSize: 12 }}>
                                  {t('pages.smartDns.upstreamPresetsLabel')}:
                                </Text>
                                <Button
                                  size="small"
                                  onClick={() =>
                                    setDraftSettings({
                                      ...effectiveSettings,
                                      upstreamMode: 'parallel',
                                      upstreams: [
                                        '1.1.1.1',
                                        '8.8.8.8',
                                        'https://dns.cloudflare.com/dns-query',
                                      ],
                                    })
                                  }
                                >
                                  Cloudflare + Google Fast
                                </Button>
                                <Button
                                  size="small"
                                  onClick={() =>
                                    setDraftSettings({
                                      ...effectiveSettings,
                                      upstreamMode: 'parallel',
                                      upstreams: [
                                        'https://dns.cloudflare.com/dns-query',
                                        'https://dns.google/dns-query',
                                        'tls://1.1.1.1',
                                      ],
                                    })
                                  }
                                >
                                  DoH / DoT Encrypted
                                </Button>
                                <Button
                                  size="small"
                                  onClick={() =>
                                    setDraftSettings({
                                      ...effectiveSettings,
                                      upstreamMode: 'parallel',
                                      upstreams: [
                                        'https://dns.quad9.net/dns-query',
                                        'https://dns.cloudflare.com/dns-query',
                                      ],
                                    })
                                  }
                                >
                                  Quad9 Security
                                </Button>
                              </Space>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.upstreamsLabel')}
                              </div>
                              <Input.TextArea
                                dir="ltr"
                                rows={3}
                                aria-label={t('pages.smartDns.upstreamsLabel')}
                                value={effectiveSettings.upstreams.join('\n')}
                                onChange={(e) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    upstreams: e.target.value.split('\n'),
                                  })
                                }
                              />
                              <Space style={{ marginTop: 8 }} wrap>
                                <Button
                                  size="small"
                                  disabled={!status?.running}
                                  onClick={() => void handleTestUpstreams()}
                                >
                                  {t('pages.smartDns.testUpstreamsBtn')}
                                </Button>
                                {upstreamTestRes && (
                                  <Space size={4} wrap>
                                    {Object.entries(upstreamTestRes).map(([k, v]) => (
                                      <Tag key={k} color={v === 'OK' ? 'green' : 'red'}>
                                        <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                                          {k}: {v}
                                        </span>
                                      </Tag>
                                    ))}
                                  </Space>
                                )}
                              </Space>
                            </Col>
                            <Col xs={24} md={12}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.bootstrapDnsLabel')}
                              </div>
                              <Input.TextArea
                                dir="ltr"
                                rows={2}
                                aria-label={t('pages.smartDns.bootstrapDnsLabel')}
                                value={(
                                  effectiveSettings.bootstrapDns ?? ['1.1.1.1', '8.8.8.8']
                                ).join('\n')}
                                onChange={(e) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    bootstrapDns: e.target.value.split('\n'),
                                  })
                                }
                              />
                            </Col>
                            <Col xs={24} md={12}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.fallbackDnsLabel')}
                              </div>
                              <Input.TextArea
                                dir="ltr"
                                rows={2}
                                placeholder="9.9.9.9"
                                aria-label={t('pages.smartDns.fallbackDnsLabel')}
                                value={(effectiveSettings.fallbackDns ?? []).join('\n')}
                                onChange={(e) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    fallbackDns: e.target.value.split('\n'),
                                  })
                                }
                              />
                            </Col>
                          </Row>
                        </Card>

                        <Card size="small" title={t('pages.smartDns.sectionSecurityTitle')}>
                          <Row gutter={[16, 16]}>
                            <Col xs={24} md={8}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.blockingModeLabel')}
                              </div>
                              <Select
                                style={{ width: '100%' }}
                                aria-label={t('pages.smartDns.blockingModeLabel')}
                                value={effectiveSettings.blockingMode || 'default'}
                                onChange={(v) =>
                                  setDraftSettings({ ...effectiveSettings, blockingMode: v })
                                }
                                options={[
                                  { label: t('pages.smartDns.blockingDefault'), value: 'default' },
                                  { label: t('pages.smartDns.blockingNullIp'), value: 'null_ip' },
                                  {
                                    label: t('pages.smartDns.blockingNxdomain'),
                                    value: 'nxdomain',
                                  },
                                  { label: t('pages.smartDns.blockingRefused'), value: 'refused' },
                                  {
                                    label: t('pages.smartDns.blockingCustomIp'),
                                    value: 'custom_ip',
                                  },
                                ]}
                              />
                            </Col>
                            <Col xs={24} md={8}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.blockedTtlLabel')}
                              </div>
                              <InputNumber
                                min={0}
                                max={86400}
                                suffix="s"
                                style={{ width: '100%' }}
                                aria-label={t('pages.smartDns.blockedTtlLabel')}
                                value={effectiveSettings.blockedResponseTtl ?? 10}
                                onChange={(v) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    blockedResponseTtl: Number(v ?? 10),
                                  })
                                }
                              />
                            </Col>
                            <Col xs={24} md={8}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.rateLimitLabel')}
                              </div>
                              <InputNumber
                                min={0}
                                max={10000}
                                style={{ width: '100%' }}
                                aria-label={t('pages.smartDns.rateLimitLabel')}
                                value={effectiveSettings.rateLimit}
                                onChange={(v) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    rateLimit: Number(v ?? 60),
                                  })
                                }
                              />
                            </Col>
                            {effectiveSettings.blockingMode === 'custom_ip' && (
                              <>
                                <Col xs={24} md={12}>
                                  <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                    {t('pages.smartDns.blockingIpv4Label')}
                                  </div>
                                  <Input
                                    dir="ltr"
                                    aria-label={t('pages.smartDns.blockingIpv4Label')}
                                    placeholder="0.0.0.0"
                                    value={effectiveSettings.blockingIpv4 ?? ''}
                                    onChange={(e) =>
                                      setDraftSettings({
                                        ...effectiveSettings,
                                        blockingIpv4: e.target.value,
                                      })
                                    }
                                  />
                                </Col>
                                <Col xs={24} md={12}>
                                  <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                    {t('pages.smartDns.blockingIpv6Label')}
                                  </div>
                                  <Input
                                    dir="ltr"
                                    aria-label={t('pages.smartDns.blockingIpv6Label')}
                                    placeholder="::"
                                    value={effectiveSettings.blockingIpv6 ?? ''}
                                    onChange={(e) =>
                                      setDraftSettings({
                                        ...effectiveSettings,
                                        blockingIpv6: e.target.value,
                                      })
                                    }
                                  />
                                </Col>
                              </>
                            )}
                            <Col xs={24} md={12}>
                              <Space>
                                <Switch
                                  aria-label={t('pages.smartDns.disableIpv6Label')}
                                  checked={effectiveSettings.disableIpv6 ?? false}
                                  onChange={(checked) =>
                                    setDraftSettings({
                                      ...effectiveSettings,
                                      disableIpv6: checked,
                                    })
                                  }
                                />
                                <span>{t('pages.smartDns.disableIpv6Label')}</span>
                              </Space>
                            </Col>
                            <Col xs={24} md={12}>
                              <Space>
                                <Switch
                                  aria-label={t('pages.smartDns.dnssecLabel')}
                                  checked={effectiveSettings.dnssecEnabled ?? false}
                                  onChange={(checked) =>
                                    setDraftSettings({
                                      ...effectiveSettings,
                                      dnssecEnabled: checked,
                                    })
                                  }
                                />
                                <span>{t('pages.smartDns.dnssecLabel')}</span>
                              </Space>
                            </Col>
                            <Col xs={24} md={12}>
                              <Space wrap>
                                <Switch
                                  aria-label={t('pages.smartDns.ednsCsLabel')}
                                  checked={effectiveSettings.ednsCsEnabled ?? false}
                                  onChange={(checked) =>
                                    setDraftSettings({
                                      ...effectiveSettings,
                                      ednsCsEnabled: checked,
                                    })
                                  }
                                />
                                <span>{t('pages.smartDns.ednsCsLabel')}</span>
                                {effectiveSettings.ednsCsEnabled && (
                                  <Input
                                    size="small"
                                    dir="ltr"
                                    style={{ width: 150 }}
                                    aria-label={t('pages.smartDns.ednsCustomIpLabel')}
                                    placeholder={t('pages.smartDns.ednsCustomIpLabel')}
                                    value={effectiveSettings.ednsCsCustomIp ?? ''}
                                    onChange={(e) =>
                                      setDraftSettings({
                                        ...effectiveSettings,
                                        ednsCsUseCustom: e.target.value.trim() !== '',
                                        ednsCsCustomIp: e.target.value,
                                      })
                                    }
                                  />
                                )}
                              </Space>
                            </Col>
                            <Col xs={24} md={12}>
                              <Space>
                                <Switch
                                  aria-label={t('pages.smartDns.privatePtrLabel')}
                                  checked={effectiveSettings.usePrivatePtrResolvers ?? false}
                                  onChange={(checked) =>
                                    setDraftSettings({
                                      ...effectiveSettings,
                                      usePrivatePtrResolvers: checked,
                                    })
                                  }
                                />
                                <span>{t('pages.smartDns.privatePtrLabel')}</span>
                              </Space>
                            </Col>
                            <Col xs={24} md={12}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.allowedClientsLabel')}
                              </div>
                              <Input.TextArea
                                dir="ltr"
                                rows={5}
                                aria-label={t('pages.smartDns.allowedClientsLabel')}
                                value={effectiveSettings.allowedClients.join('\n')}
                                onChange={(e) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    allowedClients: e.target.value.split('\n'),
                                  })
                                }
                              />
                              <div style={{ fontSize: 12, opacity: 0.7, marginTop: 4 }}>
                                {t('pages.smartDns.allowedClientsHint')}
                              </div>
                            </Col>
                            <Col xs={24} md={12}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.disallowedClientsLabel')}
                              </div>
                              <Input.TextArea
                                dir="ltr"
                                rows={5}
                                placeholder="192.168.88.99"
                                aria-label={t('pages.smartDns.disallowedClientsLabel')}
                                value={(effectiveSettings.disallowedClients ?? []).join('\n')}
                                onChange={(e) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    disallowedClients: e.target.value.split('\n'),
                                  })
                                }
                              />
                            </Col>
                            <Col xs={24} md={8}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.rateLimitWhitelistLabel')}
                              </div>
                              <Input.TextArea
                                dir="ltr"
                                rows={3}
                                placeholder={'127.0.0.1\n::1\n172.16.10.1'}
                                aria-label={t('pages.smartDns.rateLimitWhitelistLabel')}
                                value={(
                                  effectiveSettings.rateLimitWhitelist ?? ['127.0.0.1', '::1']
                                ).join('\n')}
                                onChange={(e) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    rateLimitWhitelist: e.target.value.split('\n'),
                                  })
                                }
                              />
                            </Col>
                            <Col xs={24} md={8}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.blockedHostsLabel')}
                              </div>
                              <Input.TextArea
                                dir="ltr"
                                rows={3}
                                aria-label={t('pages.smartDns.blockedHostsLabel')}
                                value={(effectiveSettings.blockedHosts ?? []).join('\n')}
                                onChange={(e) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    blockedHosts: e.target.value.split('\n'),
                                  })
                                }
                              />
                            </Col>
                            <Col xs={24} md={8}>
                              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                                {t('pages.smartDns.localPtrUpstreamsLabel')}
                              </div>
                              <Input.TextArea
                                dir="ltr"
                                rows={3}
                                placeholder="192.168.88.1"
                                aria-label={t('pages.smartDns.localPtrUpstreamsLabel')}
                                value={(effectiveSettings.localPtrUpstreams ?? []).join('\n')}
                                onChange={(e) =>
                                  setDraftSettings({
                                    ...effectiveSettings,
                                    localPtrUpstreams: e.target.value.split('\n'),
                                  })
                                }
                              />
                            </Col>
                            <Col xs={24}>
                              <Space>
                                <Button
                                  type="primary"
                                  disabled={!draftSettings}
                                  loading={saveSettingsMut.isPending}
                                  onClick={() => saveSettingsMut.mutate(effectiveSettings)}
                                >
                                  {t('pages.smartDns.saveSettingsBtn')}
                                </Button>
                                {draftSettings && (
                                  <Button onClick={() => setDraftSettings(null)}>
                                    {t('pages.smartDns.discardChangesBtn')}
                                  </Button>
                                )}
                              </Space>
                            </Col>
                          </Row>
                        </Card>

                        <SmartDnsEncryptionCard running={status?.running ?? false} />
                        <SmartDnsLanClientsCard running={status?.running ?? false} />
                      </div>
                    ) : null,
                  },
                ]}
              />
            </div>
          </Layout.Content>
        </Layout>
      </Layout>

      <Modal
        title={t('pages.smartDns.editRewriteTitle')}
        open={Boolean(editingRewrite)}
        onCancel={() => setEditingRewrite(null)}
        onOk={() =>
          editingRewrite &&
          updateRewriteMut.mutate({
            target: editingRewrite,
            update: {
              domain: editRewriteDomain.trim(),
              answer: editRewriteAnswer.trim(),
              enabled: editingRewrite.enabled !== false,
            },
          })
        }
        okButtonProps={{
          disabled: !editRewriteDomain.trim() || !editRewriteAnswer.trim(),
          loading: updateRewriteMut.isPending,
        }}
      >
        <Space direction="vertical" style={{ width: '100%' }} size={12}>
          <div>
            <Text strong>{t('pages.smartDns.colDomain')}</Text>
            <Input
              dir="ltr"
              aria-label={t('pages.smartDns.colDomain')}
              value={editRewriteDomain}
              onChange={(e) => setEditRewriteDomain(e.target.value)}
            />
          </div>
          <div>
            <Text strong>{t('pages.smartDns.colAnswer')}</Text>
            <Input
              dir="ltr"
              aria-label={t('pages.smartDns.colAnswer')}
              value={editRewriteAnswer}
              onChange={(e) => setEditRewriteAnswer(e.target.value)}
            />
          </div>
        </Space>
      </Modal>
      <Modal
        title={t('pages.smartDns.editFilterTitle')}
        open={Boolean(editingBlocklist)}
        onCancel={() => setEditingBlocklist(null)}
        onOk={() =>
          editingBlocklist &&
          toggleBlocklistMut.mutate({
            name: editBlocklistName.trim() || editBlocklistUrl.trim(),
            url: editingBlocklist.url,
            newUrl: editBlocklistUrl.trim(),
            enabled: editingBlocklist.enabled,
          })
        }
        okButtonProps={{
          disabled: !editBlocklistUrl.trim(),
          loading: toggleBlocklistMut.isPending,
        }}
      >
        <Space direction="vertical" style={{ width: '100%' }} size={12}>
          <div>
            <Text strong>{t('pages.smartDns.colName')}</Text>
            <Input
              aria-label={t('pages.smartDns.colName')}
              value={editBlocklistName}
              onChange={(e) => setEditBlocklistName(e.target.value)}
            />
          </div>
          <div>
            <Text strong>URL</Text>
            <Input
              dir="ltr"
              aria-label="Filter URL"
              value={editBlocklistUrl}
              onChange={(e) => setEditBlocklistUrl(e.target.value)}
            />
          </div>
        </Space>
      </Modal>
    </ConfigProvider>
  );
}
