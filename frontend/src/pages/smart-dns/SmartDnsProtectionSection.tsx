import { useMemo, useState } from 'react';
import {
  Button,
  Card,
  Checkbox,
  Col,
  Empty,
  Input,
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
import { DeleteOutlined, PlusOutlined, ReloadOutlined, SearchOutlined } from '@ant-design/icons';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { HttpUtil } from '@/utils';

const { Text } = Typography;

const postJson = <T = unknown,>(url: string, data: unknown = {}) =>
  HttpUtil.post<T>(url, data, { headers: { 'Content-Type': 'application/json' } });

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

interface BlockedServicesData {
  services: ServiceItem[];
  blocked: string[];
  schedule?: Record<string, unknown>;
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
  whitelistFilters: AllowlistItem[];
  formatIsoDate: (iso?: string) => string;
  onRefreshFiltering: () => void;
}

export default function SmartDnsProtectionSection({
  running,
  filteringEnabled,
  filteringInterval,
  whitelistFilters,
  formatIsoDate,
  onRefreshFiltering,
}: SmartDnsProtectionSectionProps) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [messageApi, contextHolder] = message.useMessage();
  const [serviceSearch, setServiceSearch] = useState('');
  const [draftBlocked, setDraftBlocked] = useState<string[] | null>(null);
  const [schedEnabled, setSchedEnabled] = useState(false);
  const [schedStartHour, setSchedStartHour] = useState(0);
  const [schedEndHour, setSchedEndHour] = useState(7);
  const [allowName, setAllowName] = useState('');
  const [allowUrl, setAllowUrl] = useState('');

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
    mutationFn: async (ids: string[]) => {
      const schedule: Record<string, unknown> = { time_zone: 'Local' };
      if (schedEnabled && schedEndHour > schedStartHour) {
        const range = {
          start: schedStartHour * 3600 * 1000,
          end: schedEndHour * 3600 * 1000,
        };
        for (const day of ['sun', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat']) {
          schedule[day] = range;
        }
      }
      const res = await postJson('/panel/api/smart-dns/blocked-services', { ids, schedule });
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: () => {
      setDraftBlocked(null);
      messageApi.success(t('pages.smartDns.actionSuccess'));
      void queryClient.invalidateQueries({ queryKey: ['smart-dns-blocked-services'] });
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const intervalMut = useMutation({
    mutationFn: async (interval: number) => {
      const res = await postJson('/panel/api/smart-dns/filtering/config', {
        enabled: filteringEnabled,
        interval,
      });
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

  const toggleAllowlistMut = useMutation({
    mutationFn: async (item: AllowlistItem) => {
      const res = await postJson('/panel/api/smart-dns/filtering/toggle-url', {
        name: item.name,
        url: item.url,
        enabled: !item.enabled,
        whitelist: true,
      });
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: onRefreshFiltering,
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
  const filteredServices = useMemo(() => {
    const all = servicesQuery.data?.services ?? [];
    const q = serviceSearch.trim().toLowerCase();
    if (!q) return all;
    return all.filter((s) => s.name.toLowerCase().includes(q) || s.id.toLowerCase().includes(q));
  }, [servicesQuery.data?.services, serviceSearch]);

  const toggleService = (id: string) => {
    const next = new Set(currentBlocked);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    setDraftBlocked(Array.from(next));
  };

  const mod = protectionQuery.data;

  return (
    <>
      {contextHolder}
      <Card
        size="small"
        title={t('pages.smartDns.shieldsTitle')}
        extra={
          <Space>
            <Text type="secondary" style={{ fontSize: 12 }}>
              {t('pages.smartDns.updateIntervalLabel')}:
            </Text>
            <Select
              size="small"
              style={{ width: 120 }}
              aria-label={t('pages.smartDns.updateIntervalLabel')}
              disabled={!running || intervalMut.isPending}
              value={filteringInterval || 24}
              onChange={(v) => intervalMut.mutate(v)}
              options={[
                { label: t('pages.smartDns.interval1h'), value: 1 },
                { label: t('pages.smartDns.interval12h'), value: 12 },
                { label: t('pages.smartDns.interval24h'), value: 24 },
                { label: t('pages.smartDns.interval72h'), value: 72 },
                { label: t('pages.smartDns.interval168h'), value: 168 },
              ]}
            />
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
        </Row>
      </Card>

      <Card
        size="small"
        title={
          <Space>
            <span>{t('pages.smartDns.blockedServicesTitle')}</span>
            {currentBlocked.length > 0 && <Tag color="red">{currentBlocked.length}</Tag>}
          </Space>
        }
        extra={
          <Space wrap>
            <Input
              allowClear
              size="small"
              aria-label={t('pages.smartDns.searchServicesPlaceholder')}
              prefix={<SearchOutlined aria-hidden />}
              placeholder={t('pages.smartDns.searchServicesPlaceholder')}
              value={serviceSearch}
              onChange={(e) => setServiceSearch(e.target.value)}
              style={{ width: 200 }}
            />
            <Button
              size="small"
              type="primary"
              disabled={!running || (draftBlocked === null && !schedEnabled)}
              loading={saveServicesMut.isPending}
              onClick={() => saveServicesMut.mutate(currentBlocked)}
            >
              {t('pages.smartDns.saveServicesBtn')}
            </Button>
          </Space>
        }
      >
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
            checked={schedEnabled}
            onChange={(checked) => {
              setSchedEnabled(checked);
              if (draftBlocked === null) setDraftBlocked(currentBlocked);
            }}
          />
          <Text style={{ fontSize: 12 }}>{t('pages.smartDns.schedulePauseLabel')}</Text>
          {schedEnabled && (
            <Space size={6} dir="ltr">
              <Select
                size="small"
                style={{ width: 82 }}
                aria-label="Schedule Start"
                value={schedStartHour}
                onChange={setSchedStartHour}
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
                value={schedEndHour}
                onChange={setSchedEndHour}
                options={Array.from({ length: 24 }, (_, h) => ({
                  label: `${String(h).padStart(2, '0')}:00`,
                  value: h,
                }))}
              />
            </Space>
          )}
        </div>
        {filteredServices.length === 0 ? (
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} />
        ) : (
          <div
            style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fill, minmax(150px, 1fr))',
              gap: 8,
              maxHeight: 240,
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
                    padding: '6px 10px',
                    borderRadius: 6,
                    border: active ? '1px solid #ef4444' : '1px solid rgba(128,128,128,0.22)',
                    background: active ? 'rgba(239,68,68,0.08)' : 'transparent',
                    fontSize: 13,
                  }}
                >
                  <span
                    style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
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
              { title: t('pages.smartDns.colName'), dataIndex: 'name' },
              {
                title: t('pages.smartDns.colRules'),
                dataIndex: 'rules_count',
                width: 110,
                render: (n: number) => (n ?? 0).toLocaleString(),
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
                    onChange={() => toggleAllowlistMut.mutate(rec)}
                  />
                ),
              },
              {
                title: '',
                key: 'del',
                width: 60,
                render: (_, rec) => (
                  <Popconfirm
                    title={t('pages.smartDns.confirmDelete')}
                    onConfirm={() => removeAllowlistMut.mutate(rec.url)}
                  >
                    <Button size="small" danger icon={<DeleteOutlined aria-hidden />} />
                  </Popconfirm>
                ),
              },
            ]}
          />
        </Space>
      </Card>
    </>
  );
}
