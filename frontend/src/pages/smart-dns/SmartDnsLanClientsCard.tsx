import { useMemo, useState } from 'react';
import {
  Button,
  Card,
  Empty,
  Input,
  Modal,
  Popconfirm,
  Select,
  Space,
  Switch,
  Table,
  Tag,
  Typography,
  message,
} from 'antd';
import { DeleteOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { HttpUtil } from '@/utils';

const { Text } = Typography;

const postJson = <T = unknown,>(url: string, data: unknown = {}) =>
  HttpUtil.post<T>(url, data, { headers: { 'Content-Type': 'application/json' } });

interface PersistentClient {
  name: string;
  ids: string[];
  tags?: string[];
  upstreams?: string[];
  use_global_settings: boolean;
  filtering_enabled: boolean;
  parental_enabled: boolean;
  safebrowsing_enabled: boolean;
  use_global_blocked_services: boolean;
  blocked_services?: string[];
  ignore_querylog?: boolean;
  ignore_statistics?: boolean;
}

interface AutoClient {
  ip: string;
  name?: string;
  source?: string;
}

interface ClientsResponse {
  clients?: PersistentClient[];
  auto_clients?: AutoClient[];
  supported_tags?: string[];
}

interface BlockedServicesList {
  services?: { id: string; name: string }[];
}

export default function SmartDnsLanClientsCard({ running }: { running: boolean }) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [messageApi, contextHolder] = message.useMessage();
  const [open, setOpen] = useState(false);
  const [editingOriginalName, setEditingOriginalName] = useState<string | null>(null);
  const [name, setName] = useState('');
  const [idsText, setIdsText] = useState('');
  const [tags, setTags] = useState<string[]>([]);
  const [upstreamsText, setUpstreamsText] = useState('');
  const [useGlobal, setUseGlobal] = useState(true);
  const [filtering, setFiltering] = useState(true);
  const [safeBrowsing, setSafeBrowsing] = useState(false);
  const [parental, setParental] = useState(false);
  const [useGlobalServices, setUseGlobalServices] = useState(true);
  const [blockedServices, setBlockedServices] = useState<string[]>([]);
  const [ignoreQuerylog, setIgnoreQuerylog] = useState(false);
  const [ignoreStats, setIgnoreStats] = useState(false);

  const clientsQuery = useQuery({
    queryKey: ['smart-dns-lan-clients'],
    enabled: running,
    queryFn: async () => {
      const res = await HttpUtil.get<ClientsResponse>('/panel/api/smart-dns/clients');
      return res.obj ?? { clients: [], auto_clients: [], supported_tags: [] };
    },
  });

  const allServicesQuery = useQuery({
    queryKey: ['smart-dns-blocked-services'],
    enabled: running && open,
    queryFn: async () => {
      const res = await HttpUtil.get<BlockedServicesList>('/panel/api/smart-dns/blocked-services');
      return res.obj ?? { services: [] };
    },
  });

  const persistentIds = useMemo(() => {
    const s = new Set<string>();
    for (const c of clientsQuery.data?.clients ?? []) {
      for (const id of c.ids ?? []) s.add(id.toLowerCase());
    }
    return s;
  }, [clientsQuery.data?.clients]);

  const discoveredDevices = useMemo(() => {
    return (clientsQuery.data?.auto_clients ?? []).filter((ac) => {
      const ip = (ac.ip || '').toLowerCase();
      if (
        !ip ||
        ip === '127.0.0.1' ||
        ip === '::1' ||
        ip.startsWith('ff') ||
        ip.startsWith('fe00:')
      ) {
        return false;
      }
      return !persistentIds.has(ip);
    });
  }, [clientsQuery.data?.auto_clients, persistentIds]);

  const openAddModal = (prefillIp = '', prefillName = '') => {
    setEditingOriginalName(null);
    setName(prefillName);
    setIdsText(prefillIp);
    setTags([]);
    setUpstreamsText('');
    setUseGlobal(true);
    setFiltering(true);
    setSafeBrowsing(false);
    setParental(false);
    setUseGlobalServices(true);
    setBlockedServices([]);
    setIgnoreQuerylog(false);
    setIgnoreStats(false);
    setOpen(true);
  };

  const openEditModal = (rec: PersistentClient) => {
    setEditingOriginalName(rec.name);
    setName(rec.name);
    setIdsText((rec.ids ?? []).join('\n'));
    setTags(rec.tags ?? []);
    setUpstreamsText((rec.upstreams ?? []).join('\n'));
    setUseGlobal(rec.use_global_settings);
    setFiltering(rec.filtering_enabled);
    setSafeBrowsing(rec.safebrowsing_enabled);
    setParental(rec.parental_enabled);
    setUseGlobalServices(rec.use_global_blocked_services ?? true);
    setBlockedServices(rec.blocked_services ?? []);
    setIgnoreQuerylog(rec.ignore_querylog ?? false);
    setIgnoreStats(rec.ignore_statistics ?? false);
    setOpen(true);
  };

  const saveClientMut = useMutation({
    mutationFn: async () => {
      const ids = idsText
        .split(/[\n,]/)
        .map((s) => s.trim())
        .filter(Boolean);
      const upstreams = upstreamsText
        .split('\n')
        .map((s) => s.trim())
        .filter(Boolean);
      const data = {
        name: name.trim(),
        ids,
        tags,
        upstreams,
        use_global_settings: useGlobal,
        filtering_enabled: filtering,
        safebrowsing_enabled: safeBrowsing,
        parental_enabled: parental,
        use_global_blocked_services: useGlobalServices,
        blocked_services: useGlobalServices ? [] : blockedServices,
        ignore_querylog: ignoreQuerylog,
        ignore_statistics: ignoreStats,
      };
      const res = editingOriginalName
        ? await postJson('/panel/api/smart-dns/clients/update', {
            name: editingOriginalName,
            data,
          })
        : await postJson('/panel/api/smart-dns/clients/add', data);
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: () => {
      setOpen(false);
      messageApi.success(t('pages.smartDns.actionSuccess'));
      void queryClient.invalidateQueries({ queryKey: ['smart-dns-lan-clients'] });
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  const deleteClientMut = useMutation({
    mutationFn: async (clientName: string) => {
      const res = await postJson('/panel/api/smart-dns/clients/delete', { name: clientName });
      if (!res.success) throw new Error(res.msg || 'Failed');
    },
    onSuccess: () => {
      messageApi.success(t('pages.smartDns.actionSuccess'));
      void queryClient.invalidateQueries({ queryKey: ['smart-dns-lan-clients'] });
    },
    onError: (err: Error) => messageApi.error(err.message),
  });

  return (
    <>
      {contextHolder}
      <Card
        size="small"
        title={t('pages.smartDns.lanClientsTitle')}
        extra={
          <Button
            size="small"
            type="primary"
            icon={<PlusOutlined aria-hidden />}
            disabled={!running}
            onClick={() => openAddModal()}
          >
            {t('pages.smartDns.addLanClientBtn')}
          </Button>
        }
      >
        <div style={{ fontSize: 12, opacity: 0.7, marginBottom: 10 }}>
          {t('pages.smartDns.lanClientsDesc')}
        </div>
        <Table<PersistentClient>
          size="small"
          rowKey="name"
          pagination={false}
          dataSource={clientsQuery.data?.clients ?? []}
          locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
          columns={[
            {
              title: t('pages.smartDns.colName'),
              dataIndex: 'name',
              render: (v: string, rec) => (
                <Space size={4} wrap>
                  <span>{v}</span>
                  {(rec.tags ?? []).slice(0, 2).map((tg) => (
                    <Tag key={tg} style={{ fontSize: 11, marginInlineEnd: 0 }}>
                      {tg}
                    </Tag>
                  ))}
                </Space>
              ),
            },
            {
              title: t('pages.smartDns.colIdentifiers'),
              dataIndex: 'ids',
              render: (ids: string[]) => (
                <Space size={4} wrap>
                  {(ids ?? []).map((id) => (
                    <Tag key={id}>
                      <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                        {id}
                      </span>
                    </Tag>
                  ))}
                </Space>
              ),
            },
            {
              title: t('pages.smartDns.colPolicy'),
              key: 'policy',
              render: (_, rec) => (
                <Space size={4} wrap>
                  {rec.use_global_settings ? (
                    <Tag color="blue">{t('pages.smartDns.globalPolicyBadge')}</Tag>
                  ) : (
                    <>
                      {rec.filtering_enabled && <Tag color="green">AdBlock</Tag>}
                      {rec.safebrowsing_enabled && <Tag color="volcano">SafeBrowsing</Tag>}
                      {rec.parental_enabled && <Tag color="magenta">Parental</Tag>}
                    </>
                  )}
                  {!rec.use_global_blocked_services && (rec.blocked_services?.length ?? 0) > 0 && (
                    <Tag color="red">
                      {rec.blocked_services?.length} {t('pages.smartDns.blockedServicesShort')}
                    </Tag>
                  )}
                  {(rec.upstreams?.length ?? 0) > 0 && (
                    <Tag color="purple">{t('pages.smartDns.customUpstreamBadge')}</Tag>
                  )}
                </Space>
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
                    icon={<EditOutlined aria-hidden />}
                    aria-label={t('pages.smartDns.editLanClientBtn')}
                    disabled={!running}
                    onClick={() => openEditModal(rec)}
                  />
                  <Popconfirm
                    title={t('pages.smartDns.confirmDelete')}
                    onConfirm={() => deleteClientMut.mutate(rec.name)}
                  >
                    <Button
                      size="small"
                      danger
                      icon={<DeleteOutlined aria-hidden />}
                      aria-label={t('pages.smartDns.confirmDelete')}
                    />
                  </Popconfirm>
                </Space>
              ),
            },
          ]}
        />

        {discoveredDevices.length > 0 && (
          <div style={{ marginTop: 14 }}>
            <div style={{ fontWeight: 600, fontSize: 13, marginBottom: 6 }}>
              {t('pages.smartDns.discoveredLanTitle')}
            </div>
            <Table<AutoClient>
              size="small"
              rowKey="ip"
              pagination={false}
              dataSource={discoveredDevices}
              columns={[
                {
                  title: t('pages.smartDns.colIdentifiers'),
                  dataIndex: 'ip',
                  render: (ip: string) => (
                    <Text code>
                      <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                        {ip}
                      </span>
                    </Text>
                  ),
                },
                {
                  title: t('pages.smartDns.colName'),
                  dataIndex: 'name',
                  render: (n?: string) => n || '—',
                },
                {
                  title: t('pages.smartDns.colSource'),
                  dataIndex: 'source',
                  width: 120,
                  render: (s?: string) =>
                    s ? (
                      <Tag>
                        <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                          {s}
                        </span>
                      </Tag>
                    ) : (
                      '—'
                    ),
                },
                {
                  title: t('pages.smartDns.colAction'),
                  key: 'promote',
                  width: 160,
                  render: (_, rec) => (
                    <Button
                      size="small"
                      icon={<PlusOutlined aria-hidden />}
                      disabled={!running}
                      onClick={() => openAddModal(rec.ip, rec.name || '')}
                    >
                      {t('pages.smartDns.promoteDeviceBtn')}
                    </Button>
                  ),
                },
              ]}
            />
          </div>
        )}
      </Card>

      <Modal
        title={
          editingOriginalName
            ? t('pages.smartDns.editLanClientBtn')
            : t('pages.smartDns.addLanClientBtn')
        }
        open={open}
        onCancel={() => setOpen(false)}
        onOk={() => saveClientMut.mutate()}
        okButtonProps={{
          disabled: !name.trim() || !idsText.trim(),
          loading: saveClientMut.isPending,
        }}
      >
        <Space direction="vertical" style={{ width: '100%' }} size={12}>
          <div>
            <Text strong>{t('pages.smartDns.colName')}</Text>
            <Input
              aria-label={t('pages.smartDns.colName')}
              placeholder="Living Room TV / PS5"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </div>
          <div>
            <Text strong>{t('pages.smartDns.colIdentifiers')}</Text>
            <Input.TextArea
              aria-label={t('pages.smartDns.colIdentifiers')}
              dir="ltr"
              rows={2}
              placeholder="192.168.88.25"
              value={idsText}
              onChange={(e) => setIdsText(e.target.value)}
            />
          </div>
          {(clientsQuery.data?.supported_tags?.length ?? 0) > 0 && (
            <div>
              <Text strong>{t('pages.smartDns.clientTagsLabel')}</Text>
              <Select
                mode="multiple"
                style={{ width: '100%', marginTop: 4 }}
                aria-label={t('pages.smartDns.clientTagsLabel')}
                value={tags}
                onChange={setTags}
                options={(clientsQuery.data?.supported_tags ?? []).map((tg) => ({
                  label: tg,
                  value: tg,
                }))}
              />
            </div>
          )}
          <div>
            <Text strong>{t('pages.smartDns.clientUpstreamsLabel')}</Text>
            <Input.TextArea
              aria-label={t('pages.smartDns.clientUpstreamsLabel')}
              dir="ltr"
              rows={2}
              placeholder="https://dns.cloudflare.com/dns-query"
              value={upstreamsText}
              onChange={(e) => setUpstreamsText(e.target.value)}
            />
          </div>
          <Space>
            <Switch
              aria-label={t('pages.smartDns.useGlobalSettingsLabel')}
              checked={useGlobal}
              onChange={setUseGlobal}
            />
            <span>{t('pages.smartDns.useGlobalSettingsLabel')}</span>
          </Space>
          {!useGlobal && (
            <Space direction="vertical" size={8}>
              <Space>
                <Switch
                  aria-label={t('pages.smartDns.tabFiltering')}
                  checked={filtering}
                  onChange={setFiltering}
                />
                <span>{t('pages.smartDns.tabFiltering')}</span>
              </Space>
              <Space>
                <Switch
                  aria-label={t('pages.smartDns.safeBrowsingLabel')}
                  checked={safeBrowsing}
                  onChange={setSafeBrowsing}
                />
                <span>{t('pages.smartDns.safeBrowsingLabel')}</span>
              </Space>
              <Space>
                <Switch
                  aria-label={t('pages.smartDns.parentalLabel')}
                  checked={parental}
                  onChange={setParental}
                />
                <span>{t('pages.smartDns.parentalLabel')}</span>
              </Space>
            </Space>
          )}
          <Space>
            <Switch
              aria-label={t('pages.smartDns.useGlobalServicesLabel')}
              checked={useGlobalServices}
              onChange={setUseGlobalServices}
            />
            <span>{t('pages.smartDns.useGlobalServicesLabel')}</span>
          </Space>
          {!useGlobalServices && (
            <div>
              <Text strong>{t('pages.smartDns.blockedServicesTitle')}</Text>
              <Select
                mode="multiple"
                style={{ width: '100%', marginTop: 4 }}
                aria-label={t('pages.smartDns.blockedServicesTitle')}
                placeholder={t('pages.smartDns.searchServicesPlaceholder')}
                value={blockedServices}
                onChange={setBlockedServices}
                options={(allServicesQuery.data?.services ?? []).map((s) => ({
                  label: s.name,
                  value: s.id,
                }))}
              />
            </div>
          )}
          <Space wrap>
            <Space>
              <Switch
                size="small"
                aria-label={t('pages.smartDns.ignoreQuerylogLabel')}
                checked={ignoreQuerylog}
                onChange={setIgnoreQuerylog}
              />
              <span style={{ fontSize: 12 }}>{t('pages.smartDns.ignoreQuerylogLabel')}</span>
            </Space>
            <Space>
              <Switch
                size="small"
                aria-label={t('pages.smartDns.ignoreStatsLabel')}
                checked={ignoreStats}
                onChange={setIgnoreStats}
              />
              <span style={{ fontSize: 12 }}>{t('pages.smartDns.ignoreStatsLabel')}</span>
            </Space>
          </Space>
        </Space>
      </Modal>
    </>
  );
}
