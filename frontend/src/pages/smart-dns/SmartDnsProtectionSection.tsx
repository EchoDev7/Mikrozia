import { useMemo, useState } from 'react';
import {
  Button,
  Card,
  Checkbox,
  Col,
  Empty,
  Input,
  Modal,
  Popconfirm,
  Row,
  Select,
  Space,
  Switch,
  Table,
  Tag,
  Typography,
  message,
} from 'antd';
import {
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  ReloadOutlined,
  SearchOutlined,
} from '@ant-design/icons';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { HttpUtil } from '@/utils';

const { Text } = Typography;

const postJson = <T = unknown,>(url: string, data: unknown = {}) =>
  HttpUtil.post<T>(url, data, { headers: { 'Content-Type': 'application/json' } });

const WEEK_DAYS = ['sun', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat'] as const;
type WeekDay = (typeof WEEK_DAYS)[number];

interface SafeSearchConfig {
  enabled: boolean;
  bing: boolean;
  duckduckgo: boolean;
  ecosia: boolean;
  google: boolean;
  pixabay: boolean;
  yandex: boolean;
  youtube: boolean;
}

interface ProtectionModules {
  safeBrowsing: boolean;
  parental: boolean;
  safeSearch: SafeSearchConfig;
}

interface ServiceItem {
  id: string;
  name: string;
  group_id?: string;
}

interface ScheduleDayRange {
  start?: number;
  end?: number;
}

interface BlockedServicesData {
  services: ServiceItem[];
  blocked: string[];
  schedule?: Record<string, unknown>;
}

interface ParsedSchedule {
  enabled: boolean;
  startHour: number;
  endHour: number;
  days: WeekDay[];
}

interface AllowlistItem {
  id: number;
  name: string;
  url: string;
  enabled: boolean;
  rules_count: number;
  last_updated?: string;
}

interface SmartDnsProtectionSectionProps {
  running: boolean;
  isFa: boolean;
  filteringEnabled: boolean;
  filteringInterval: number;
  totalActiveRules: number;
  whitelistFilters: AllowlistItem[];
  formatIsoDate: (iso?: string) => string;
  onRefreshFiltering: () => void;
  onGoToLanClients: () => void;
}

function parseSchedule(raw?: Record<string, unknown>): ParsedSchedule {
  const days: WeekDay[] = [];
  let startHour = 0;
  let endHour = 7;
  if (raw) {
    for (const day of WEEK_DAYS) {
      const entry = raw[day] as ScheduleDayRange | undefined;
      if (
        entry &&
        typeof entry.start === 'number' &&
        typeof entry.end === 'number' &&
        entry.end > entry.start
      ) {
        days.push(day);
        if (days.length === 1) {
          startHour = Math.max(0, Math.min(23, Math.floor(entry.start / 3600000)));
          endHour = Math.max(1, Math.min(24, Math.floor(entry.end / 3600000)));
        }
      }
    }
  }
  return {
    enabled: days.length > 0,
    startHour,
    endHour,
    days: days.length > 0 ? days : [...WEEK_DAYS],
  };
}

export default function SmartDnsProtectionSection({
  running,
  filteringEnabled,
  filteringInterval,
  totalActiveRules,
  whitelistFilters,
  formatIsoDate,
  onRefreshFiltering,
  onGoToLanClients,
}: SmartDnsProtectionSectionProps) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [messageApi, contextHolder] = message.useMessage();
  const [serviceSearch, setServiceSearch] = useState('');
  const [selectedCategory, setSelectedCategory] = useState<string>('all');
  const [draftBlocked, setDraftBlocked] = useState<string[] | null>(null);
  const [draftSchedule, setDraftSchedule] = useState<ParsedSchedule | null>(null);
  const [allowName, setAllowName] = useState('');
  const [allowUrl, setAllowUrl] = useState('');
  const [editingAllow, setEditingAllow] = useState<AllowlistItem | null>(null);
  const [editAllowName, setEditAllowName] = useState('');
  const [editAllowUrl, setEditAllowUrl] = useState('');

  const protectionQuery = useQuery({
    queryKey: ['smart-dns-protection-modules'],
    enabled: running,
    queryFn: async () => {
      const res = await HttpUtil.get<ProtectionModules>('/panel/api/smart-dns/protection-modules');
      return (
        res.obj ?? {
          safeBrowsing: false,
          parental: false,
          safeSearch: {
            enabled: false,
            bing: true,
            duckduckgo: true,
            ecosia: true,
            google: true,
            pixabay: true,
            yandex: true,
            youtube: true,
          },
        }
      );
    },
  });

  const servicesQuery = useQuery({
    queryKey: ['smart-dns-blocked-services'],
    enabled: running,
    queryFn: async () => {
      const res = await HttpUtil.get<BlockedServicesData>('/panel/api/smart-dns/blocked-services');
      return res.obj ?? { services: [], blocked: [] };
    },
  });

  const savedSchedule = useMemo(
    () => parseSchedule(servicesQuery.data?.schedule),
    [servicesQuery.data?.schedule],
  );
  const effectiveSchedule = draftSchedule ?? savedSchedule;

  const saveProtectionMut = useMutation({
    mutationFn: async (payload: ProtectionModules) => {
      const res = await postJson('/panel/api/smart-dns/protection-modules', payload);
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: () => {
      messageApi.success(t('pages.smartDns.actionSuccess'));
      void queryClient.invalidateQueries({ queryKey: ['smart-dns-protection-modules'] });
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const saveServicesMut = useMutation({
    mutationFn: async ({ ids, sched }: { ids: string[]; sched: ParsedSchedule }) => {
      const schedule: Record<string, unknown> = { time_zone: 'Local' };
      if (sched.enabled && sched.endHour > sched.startHour && sched.days.length > 0) {
        const range = {
          start: sched.startHour * 3600 * 1000,
          end: sched.endHour * 3600 * 1000,
        };
        for (const day of sched.days) {
          schedule[day] = range;
        }
      }
      const res = await postJson('/panel/api/smart-dns/blocked-services', { ids, schedule });
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: () => {
      setDraftBlocked(null);
      setDraftSchedule(null);
      messageApi.success(t('pages.smartDns.actionSuccess'));
      void queryClient.invalidateQueries({ queryKey: ['smart-dns-blocked-services'] });
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const filteringConfigMut = useMutation({
    mutationFn: async (payload: { enabled: boolean; interval: number }) => {
      const res = await postJson('/panel/api/smart-dns/filtering/config', payload);
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: () => {
      messageApi.success(t('pages.smartDns.actionSuccess'));
      onRefreshFiltering();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const addAllowlistMut = useMutation({
    mutationFn: async ({ name, url }: { name: string; url: string }) => {
      const res = await postJson('/panel/api/smart-dns/filtering/add-url', {
        name,
        url,
        whitelist: true,
      });
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: () => {
      setAllowName('');
      setAllowUrl('');
      messageApi.success(t('pages.smartDns.actionSuccess'));
      onRefreshFiltering();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const updateAllowlistMut = useMutation({
    mutationFn: async (payload: {
      name: string;
      url: string;
      newUrl?: string;
      enabled: boolean;
    }) => {
      const res = await postJson('/panel/api/smart-dns/filtering/toggle-url', {
        ...payload,
        whitelist: true,
      });
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: () => {
      setEditingAllow(null);
      messageApi.success(t('pages.smartDns.actionSuccess'));
      onRefreshFiltering();
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const removeAllowlistMut = useMutation({
    mutationFn: async (url: string) => {
      const res = await postJson('/panel/api/smart-dns/filtering/remove-url', {
        url,
        whitelist: true,
      });
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: onRefreshFiltering,
    onError: (err: Error) => messageApi.error(err.message),
  });

  const currentBlocked = useMemo(
    () => draftBlocked ?? servicesQuery.data?.blocked ?? [],
    [draftBlocked, servicesQuery.data?.blocked],
  );
  const blockedSet = useMemo(() => new Set(currentBlocked), [currentBlocked]);

  const serviceCategories = useMemo(() => {
    const groups = new Set<string>();
    for (const svc of servicesQuery.data?.services ?? []) {
      if (svc.group_id) groups.add(svc.group_id);
    }
    return Array.from(groups).sort();
  }, [servicesQuery.data?.services]);

  const formatCategoryLabel = (groupId: string) => {
    const key = `pages.smartDns.serviceGroup_${groupId}`;
    const translated = t(key, { defaultValue: '' });
    if (translated) return translated;
    return groupId.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase());
  };

  const filteredServices = useMemo(() => {
    const all = servicesQuery.data?.services ?? [];
    const q = serviceSearch.trim().toLowerCase();
    return all.filter((s) => {
      if (selectedCategory !== 'all' && (s.group_id || '') !== selectedCategory) return false;
      if (!q) return true;
      return s.name.toLowerCase().includes(q) || s.id.toLowerCase().includes(q);
    });
  }, [servicesQuery.data?.services, serviceSearch, selectedCategory]);

  const toggleService = (id: string) => {
    const next = new Set(currentBlocked);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    setDraftBlocked(Array.from(next));
  };

  const blockAllVisible = () => {
    const next = new Set(currentBlocked);
    for (const svc of filteredServices) next.add(svc.id);
    setDraftBlocked(Array.from(next));
  };

  const unblockAllVisible = () => {
    const next = new Set(currentBlocked);
    for (const svc of filteredServices) next.delete(svc.id);
    setDraftBlocked(Array.from(next));
  };

  const servicesDirty = draftBlocked !== null || draftSchedule !== null;
  const mod = protectionQuery.data;

  return (
    <>
      {contextHolder}
      <Card
        size="small"
        title={
          <Space wrap size={8}>
            <span>{t('pages.smartDns.shieldsTitle')}</span>
            <Tag color={filteringEnabled ? 'green' : 'default'} style={{ marginInlineEnd: 0 }}>
              <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                {totalActiveRules.toLocaleString()}
              </span>{' '}
              {t('pages.smartDns.activeRulesBadge')}
            </Tag>
          </Space>
        }
        extra={
          <Space wrap size={12}>
            <Space size={6}>
              <Switch
                size="small"
                aria-label={t('pages.smartDns.filteringEnabledLabel')}
                disabled={!running || filteringConfigMut.isPending}
                checked={filteringEnabled}
                onChange={(checked) =>
                  filteringConfigMut.mutate({
                    enabled: checked,
                    interval: filteringInterval ?? 24,
                  })
                }
              />
              <Text style={{ fontSize: 12 }}>{t('pages.smartDns.filteringEnabledLabel')}</Text>
            </Space>
            <Space size={6}>
              <Text type="secondary" style={{ fontSize: 12 }}>
                {t('pages.smartDns.updateIntervalLabel')}:
              </Text>
              <Select
                size="small"
                style={{ width: 130 }}
                aria-label={t('pages.smartDns.updateIntervalLabel')}
                disabled={!running || filteringConfigMut.isPending}
                value={filteringInterval ?? 24}
                onChange={(v) =>
                  filteringConfigMut.mutate({
                    enabled: filteringEnabled,
                    interval: v,
                  })
                }
                options={[
                  { label: t('pages.smartDns.intervalDisabled'), value: 0 },
                  { label: t('pages.smartDns.interval1h'), value: 1 },
                  { label: t('pages.smartDns.interval12h'), value: 12 },
                  { label: t('pages.smartDns.interval24h'), value: 24 },
                  { label: t('pages.smartDns.interval72h'), value: 72 },
                  { label: t('pages.smartDns.interval168h'), value: 168 },
                ]}
              />
            </Space>
          </Space>
        }
      >
        <Row gutter={[16, 12]}>
          <Col xs={24} md={8}>
            <Space>
              <Switch
                aria-label={t('pages.smartDns.safeBrowsingLabel')}
                disabled={!running || !mod || saveProtectionMut.isPending}
                checked={mod?.safeBrowsing ?? false}
                onChange={(checked) =>
                  mod && saveProtectionMut.mutate({ ...mod, safeBrowsing: checked })
                }
              />
              <div>
                <div style={{ fontWeight: 600 }}>{t('pages.smartDns.safeBrowsingLabel')}</div>
                <div style={{ fontSize: 12, opacity: 0.7 }}>
                  {t('pages.smartDns.safeBrowsingDesc')}
                </div>
              </div>
            </Space>
          </Col>
          <Col xs={24} md={8}>
            <Space>
              <Switch
                aria-label={t('pages.smartDns.parentalLabel')}
                disabled={!running || !mod || saveProtectionMut.isPending}
                checked={mod?.parental ?? false}
                onChange={(checked) =>
                  mod && saveProtectionMut.mutate({ ...mod, parental: checked })
                }
              />
              <div>
                <div style={{ fontWeight: 600 }}>{t('pages.smartDns.parentalLabel')}</div>
                <div style={{ fontSize: 12, opacity: 0.7 }}>{t('pages.smartDns.parentalDesc')}</div>
              </div>
            </Space>
          </Col>
          <Col xs={24} md={8}>
            <Space>
              <Switch
                aria-label={t('pages.smartDns.safeSearchLabel')}
                disabled={!running || !mod || saveProtectionMut.isPending}
                checked={mod?.safeSearch?.enabled ?? false}
                onChange={(checked) =>
                  mod &&
                  saveProtectionMut.mutate({
                    ...mod,
                    safeSearch: {
                      ...mod.safeSearch,
                      enabled: checked,
                      google: checked ? true : mod.safeSearch.google,
                      youtube: checked ? true : mod.safeSearch.youtube,
                      bing: checked ? true : mod.safeSearch.bing,
                      duckduckgo: checked ? true : mod.safeSearch.duckduckgo,
                    },
                  })
                }
              />
              <div>
                <div style={{ fontWeight: 600 }}>{t('pages.smartDns.safeSearchLabel')}</div>
                <div style={{ fontSize: 12, opacity: 0.7 }}>
                  {t('pages.smartDns.safeSearchDesc')}
                </div>
              </div>
            </Space>
          </Col>
          {mod?.safeSearch?.enabled && (
            <Col xs={24}>
              <Space wrap size={12}>
                {(
                  [
                    'google',
                    'youtube',
                    'bing',
                    'duckduckgo',
                    'yandex',
                    'ecosia',
                    'pixabay',
                  ] as const
                ).map((eng) => (
                  <Checkbox
                    key={eng}
                    checked={mod.safeSearch[eng]}
                    disabled={!running || saveProtectionMut.isPending}
                    onChange={(e) =>
                      saveProtectionMut.mutate({
                        ...mod,
                        safeSearch: { ...mod.safeSearch, [eng]: e.target.checked },
                      })
                    }
                  >
                    {eng.charAt(0).toUpperCase() + eng.slice(1)}
                  </Checkbox>
                ))}
              </Space>
            </Col>
          )}
          <Col xs={24}>
            <div style={{ fontSize: 12, opacity: 0.72 }}>
              {t('pages.smartDns.perDeviceOverrideHint')}{' '}
              <Button
                type="link"
                size="small"
                style={{ padding: 0, height: 'auto', fontSize: 12 }}
                onClick={onGoToLanClients}
              >
                {t('pages.smartDns.goToLanClientsLink')}
              </Button>
            </div>
          </Col>
        </Row>
      </Card>

      <Card
        size="small"
        title={
          <Space wrap size={8}>
            <span>{t('pages.smartDns.blockedServicesTitle')}</span>
            {currentBlocked.length > 0 && <Tag color="red">{currentBlocked.length}</Tag>}
          </Space>
        }
        extra={
          <Space wrap size={6}>
            <Input
              allowClear
              size="small"
              aria-label={t('pages.smartDns.searchServicesPlaceholder')}
              prefix={<SearchOutlined aria-hidden />}
              placeholder={t('pages.smartDns.searchServicesPlaceholder')}
              value={serviceSearch}
              onChange={(e) => setServiceSearch(e.target.value)}
              style={{ width: 185 }}
            />
            <Button
              size="small"
              disabled={!running || filteredServices.length === 0}
              onClick={blockAllVisible}
            >
              {t('pages.smartDns.blockAllBtn')}
            </Button>
            <Button
              size="small"
              disabled={!running || currentBlocked.length === 0}
              onClick={unblockAllVisible}
            >
              {t('pages.smartDns.unblockAllBtn')}
            </Button>
            <Button
              size="small"
              type="primary"
              disabled={!running || !servicesDirty}
              loading={saveServicesMut.isPending}
              onClick={() =>
                saveServicesMut.mutate({ ids: currentBlocked, sched: effectiveSchedule })
              }
            >
              {t('pages.smartDns.saveServicesBtn')}
            </Button>
          </Space>
        }
      >
        {serviceCategories.length > 0 && (
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6, marginBottom: 10 }}>
            <Tag.CheckableTag
              checked={selectedCategory === 'all'}
              onChange={() => setSelectedCategory('all')}
              style={{ border: '1px solid rgba(128,128,128,0.22)' }}
            >
              {t('pages.smartDns.allCategories')} ({servicesQuery.data?.services?.length ?? 0})
            </Tag.CheckableTag>
            {serviceCategories.map((cat) => (
              <Tag.CheckableTag
                key={cat}
                checked={selectedCategory === cat}
                onChange={() => setSelectedCategory(cat)}
                style={{ border: '1px solid rgba(128,128,128,0.22)' }}
              >
                {formatCategoryLabel(cat)}
              </Tag.CheckableTag>
            ))}
          </div>
        )}

        <div
          style={{
            display: 'flex',
            flexWrap: 'wrap',
            alignItems: 'center',
            gap: 10,
            marginBottom: 10,
            paddingBottom: 8,
            borderBottom: '1px solid rgba(128,128,128,0.16)',
          }}
        >
          <Switch
            size="small"
            aria-label={t('pages.smartDns.schedulePauseLabel')}
            disabled={!running}
            checked={effectiveSchedule.enabled}
            onChange={(checked) =>
              setDraftSchedule({
                ...effectiveSchedule,
                enabled: checked,
              })
            }
          />
          <Text style={{ fontSize: 12 }}>{t('pages.smartDns.schedulePauseLabel')}</Text>
          {effectiveSchedule.enabled && (
            <>
              <Space size={6} dir="ltr">
                <Select
                  size="small"
                  style={{ width: 82 }}
                  aria-label="Schedule Start"
                  value={effectiveSchedule.startHour}
                  onChange={(v) => setDraftSchedule({ ...effectiveSchedule, startHour: v })}
                  options={Array.from({ length: 24 }, (_, h) => ({
                    label: `${String(h).padStart(2, '0')}:00`,
                    value: h,
                  }))}
                />
                <span>–</span>
                <Select
                  size="small"
                  style={{ width: 82 }}
                  aria-label="Schedule End"
                  value={effectiveSchedule.endHour}
                  onChange={(v) => setDraftSchedule({ ...effectiveSchedule, endHour: v })}
                  options={Array.from({ length: 24 }, (_, h) => ({
                    label: `${String(h + 1).padStart(2, '0')}:00`,
                    value: h + 1,
                  }))}
                />
              </Space>
              <Space wrap size={6}>
                {WEEK_DAYS.map((day) => {
                  const checked = effectiveSchedule.days.includes(day);
                  return (
                    <Checkbox
                      key={day}
                      checked={checked}
                      disabled={!running}
                      onChange={(e) => {
                        const nextDays = e.target.checked
                          ? Array.from(new Set([...effectiveSchedule.days, day]))
                          : effectiveSchedule.days.filter((d) => d !== day);
                        setDraftSchedule({ ...effectiveSchedule, days: nextDays });
                      }}
                    >
                      {t(`pages.smartDns.day_${day}`)}
                    </Checkbox>
                  );
                })}
              </Space>
            </>
          )}
        </div>

        {filteredServices.length === 0 ? (
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} />
        ) : (
          <div
            style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fill, minmax(185px, 1fr))',
              gap: 8,
              maxHeight: 260,
              overflowY: 'auto',
              padding: 2,
            }}
          >
            {filteredServices.map((svc) => {
              const active = blockedSet.has(svc.id);
              return (
                <div
                  key={svc.id}
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    gap: 8,
                    padding: '6px 10px',
                    borderRadius: 6,
                    border: active ? '1px solid #ef4444' : '1px solid rgba(128,128,128,0.22)',
                    background: active ? 'rgba(239,68,68,0.08)' : 'transparent',
                    fontSize: 13,
                  }}
                >
                  <span
                    dir="ltr"
                    title={svc.name}
                    style={{
                      unicodeBidi: 'isolate',
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                      whiteSpace: 'nowrap',
                      textAlign: 'left',
                      flex: 1,
                      minWidth: 0,
                    }}
                  >
                    {svc.name}
                  </span>
                  <Switch
                    size="small"
                    aria-label={svc.name}
                    checked={active}
                    disabled={!running}
                    onChange={() => running && toggleService(svc.id)}
                  />
                </div>
              );
            })}
          </div>
        )}
      </Card>

      <Card
        size="small"
        title={t('pages.smartDns.allowlistsTitle')}
        extra={
          <Button
            size="small"
            icon={<ReloadOutlined aria-hidden />}
            disabled={!running}
            onClick={async () => {
              await postJson('/panel/api/smart-dns/filtering/refresh', { whitelist: true });
              messageApi.success(t('pages.smartDns.actionSuccess'));
              onRefreshFiltering();
            }}
          >
            {t('pages.smartDns.refreshLists')}
          </Button>
        }
      >
        <Space direction="vertical" style={{ width: '100%' }} size={12}>
          <Space wrap style={{ width: '100%' }}>
            <Input
              aria-label={t('pages.smartDns.listNamePlaceholder')}
              placeholder={t('pages.smartDns.listNamePlaceholder')}
              value={allowName}
              onChange={(e) => setAllowName(e.target.value)}
              style={{ width: 200 }}
            />
            <Input
              dir="ltr"
              aria-label="Allowlist URL"
              placeholder="https://example.com/allowlist.txt"
              value={allowUrl}
              onChange={(e) => setAllowUrl(e.target.value)}
              style={{ width: 320 }}
            />
            <Button
              type="primary"
              icon={<PlusOutlined aria-hidden />}
              disabled={!running || !allowUrl.trim()}
              loading={addAllowlistMut.isPending}
              onClick={() => addAllowlistMut.mutate({ name: allowName || allowUrl, url: allowUrl })}
            >
              {t('pages.smartDns.addBtn')}
            </Button>
          </Space>
          <Table<AllowlistItem>
            size="small"
            rowKey="url"
            pagination={false}
            dataSource={whitelistFilters}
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
                render: (v?: string) => <Text type="secondary">{formatIsoDate(v)}</Text>,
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
                      updateAllowlistMut.mutate({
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
                      disabled={!running}
                      onClick={() => {
                        setEditingAllow(rec);
                        setEditAllowName(rec.name);
                        setEditAllowUrl(rec.url);
                      }}
                    />
                    <Popconfirm
                      title={t('pages.smartDns.confirmDelete')}
                      onConfirm={() => removeAllowlistMut.mutate(rec.url)}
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

      <Modal
        title={t('pages.smartDns.editFilterTitle')}
        open={Boolean(editingAllow)}
        onCancel={() => setEditingAllow(null)}
        onOk={() =>
          editingAllow &&
          updateAllowlistMut.mutate({
            name: editAllowName.trim() || editAllowUrl.trim(),
            url: editingAllow.url,
            newUrl: editAllowUrl.trim(),
            enabled: editingAllow.enabled,
          })
        }
        okButtonProps={{
          disabled: !editAllowUrl.trim(),
          loading: updateAllowlistMut.isPending,
        }}
      >
        <Space direction="vertical" style={{ width: '100%' }} size={12}>
          <div>
            <Text strong>{t('pages.smartDns.colName')}</Text>
            <Input
              aria-label={t('pages.smartDns.colName')}
              value={editAllowName}
              onChange={(e) => setEditAllowName(e.target.value)}
            />
          </div>
          <div>
            <Text strong>URL</Text>
            <Input
              dir="ltr"
              aria-label="Filter URL"
              value={editAllowUrl}
              onChange={(e) => setEditAllowUrl(e.target.value)}
            />
          </div>
        </Space>
      </Modal>
    </>
  );
}
