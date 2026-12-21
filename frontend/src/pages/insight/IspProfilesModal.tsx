import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import {
  Alert,
  Button,
  Card,
  Col,
  Empty,
  Input,
  InputNumber,
  Modal,
  Popconfirm,
  Row,
  Select,
  Space,
  Spin,
  Switch,
  Tag,
  Typography,
  message,
} from 'antd';
import {
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  SlidersOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';

import { HttpUtil } from '@/utils';

export interface IspSubProfile {
  id: string;
  asn: number;
  name: string;
  enabled: boolean;
  fragmentEnabled: boolean;
  fragmentPackets: string;
  fragmentLength: string;
  fragmentInterval: string;
  noiseEnabled: boolean;
  noiseType: 'rand' | 'str' | 'base64';
  noisePacket: string;
  noiseDelay: string;
  xmuxEnabled: boolean;
  xmuxMaxConc: string;
  xmuxCMaxReuse: string;
  xmuxHMaxReq: string;
  finalMaskJson?: string;
}

export interface ObservedIspOption {
  asn: number;
  name: string;
}

interface IspProfilesModalProps {
  open: boolean;
  onClose: () => void;
  observedIsps: ObservedIspOption[];
}

function emptyDraft(): IspSubProfile {
  return {
    id: '',
    asn: 0,
    name: '',
    enabled: true,
    fragmentEnabled: true,
    fragmentPackets: 'tlshello',
    fragmentLength: '10-20',
    fragmentInterval: '10-20',
    noiseEnabled: false,
    noiseType: 'rand',
    noisePacket: '10-20',
    noiseDelay: '10-16',
    xmuxEnabled: false,
    xmuxMaxConc: '8-16',
    xmuxCMaxReuse: '32-64',
    xmuxHMaxReq: '600-900',
    finalMaskJson: '',
  };
}

export default function IspProfilesModal({ open, onClose, observedIsps }: IspProfilesModalProps) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [messageApi, messageContextHolder] = message.useMessage();
  const [editing, setEditing] = useState<IspSubProfile | null>(null);

  const { data: profiles = [], isFetching } = useQuery<IspSubProfile[]>({
    queryKey: ['insight', 'isp-profiles'],
    enabled: open,
    queryFn: async () => {
      const msg = await HttpUtil.get('/panel/api/insight/isp-profiles');
      if (msg?.success && Array.isArray(msg.obj)) {
        return msg.obj as IspSubProfile[];
      }
      return [];
    },
  });

  const saveMutation = useMutation({
    mutationFn: async (next: IspSubProfile[]) => {
      const msg = await HttpUtil.post(
        '/panel/api/insight/isp-profiles',
        { profiles: next },
        { headers: { 'Content-Type': 'application/json' } },
      );
      if (!msg?.success) {
        throw new Error(msg?.msg || t('pages.insight.saveFailed'));
      }
      return (msg.obj as IspSubProfile[]) ?? next;
    },
    onSuccess: (saved) => {
      queryClient.setQueryData(['insight', 'isp-profiles'], saved);
      messageApi.success(t('pages.insight.ispProfiles.saved'));
      setEditing(null);
    },
    onError: (err) => {
      messageApi.error(err instanceof Error ? err.message : t('pages.insight.saveFailed'));
    },
  });

  const handleToggleEnabled = (id: string, enabled: boolean) => {
    const next = profiles.map((p) => (p.id === id ? { ...p, enabled } : p));
    saveMutation.mutate(next);
  };

  const handleDelete = (id: string) => {
    const next = profiles.filter((p) => p.id !== id);
    saveMutation.mutate(next);
  };

  const handleSaveDraft = () => {
    if (!editing) return;
    if (editing.finalMaskJson && editing.finalMaskJson.trim() !== '') {
      try {
        const parsed = JSON.parse(editing.finalMaskJson);
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
          messageApi.error(t('pages.insight.ispProfiles.invalidFinalMask'));
          return;
        }
      } catch {
        messageApi.error(t('pages.insight.ispProfiles.invalidFinalMask'));
        return;
      }
    }
    const exists = editing.id && profiles.some((p) => p.id === editing.id);
    const next = exists
      ? profiles.map((p) => (p.id === editing.id ? editing : p))
      : [...profiles, { ...editing, id: editing.id || `isp-prof-${Date.now()}` }];
    saveMutation.mutate(next);
  };

  const applyPreset = (kind: 'tlshello' | 'cellular' | 'xhttp') => {
    if (!editing) return;
    if (kind === 'tlshello') {
      setEditing({
        ...editing,
        fragmentEnabled: true,
        fragmentPackets: 'tlshello',
        fragmentLength: '10-20',
        fragmentInterval: '10-20',
        noiseEnabled: false,
      });
    } else if (kind === 'cellular') {
      setEditing({
        ...editing,
        fragmentEnabled: true,
        fragmentPackets: '1-3',
        fragmentLength: '10-30',
        fragmentInterval: '10-20',
        noiseEnabled: true,
        noiseType: 'rand',
        noisePacket: '10-20',
        noiseDelay: '10-16',
      });
    } else {
      setEditing({
        ...editing,
        xmuxEnabled: true,
        xmuxMaxConc: '8-16',
        xmuxCMaxReuse: '32-64',
        xmuxHMaxReq: '600-900',
      });
    }
  };

  const uniqueObserved = observedIsps.filter(
    (item, idx, arr) => item.asn > 0 && arr.findIndex((x) => x.asn === item.asn) === idx,
  );

  return (
    <>
      {messageContextHolder}
      <Modal
        open={open}
        onCancel={() => {
          setEditing(null);
          onClose();
        }}
        width={780}
        title={
          <Space>
            <SlidersOutlined aria-hidden />
            <span>{t('pages.insight.ispProfiles.title')}</span>
            <Tag color="blue">
              <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                {profiles.filter((p) => p.enabled).length} / {profiles.length}
              </span>
            </Tag>
          </Space>
        }
        footer={
          editing ? (
            <Space>
              <Button onClick={() => setEditing(null)}>{t('cancel')}</Button>
              <Button type="primary" loading={saveMutation.isPending} onClick={handleSaveDraft}>
                {t('save')}
              </Button>
            </Space>
          ) : (
            <Space>
              <Button
                type="primary"
                icon={<PlusOutlined aria-hidden />}
                onClick={() => setEditing(emptyDraft())}
              >
                {t('pages.insight.ispProfiles.addBtn')}
              </Button>
              <Button onClick={onClose}>{t('close')}</Button>
            </Space>
          )
        }
      >
        <Spin spinning={isFetching || saveMutation.isPending}>
          <Space orientation="vertical" size="middle" style={{ width: '100%' }}>
            <Alert type="info" showIcon message={t('pages.insight.ispProfiles.desc')} />

            {editing ? (
              <Card
                size="small"
                title={
                  editing.id
                    ? t('pages.insight.ispProfiles.editTitle')
                    : t('pages.insight.ispProfiles.addTitle')
                }
              >
                <Space orientation="vertical" size="middle" style={{ width: '100%' }}>
                  <Space wrap size={[6, 6]}>
                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                      <ThunderboltOutlined aria-hidden />{' '}
                      {t('pages.insight.ispProfiles.quickPresets')}:
                    </Typography.Text>
                    <Button size="small" onClick={() => applyPreset('tlshello')}>
                      {t('pages.insight.ispProfiles.presetTlsHello')}
                    </Button>
                    <Button size="small" onClick={() => applyPreset('cellular')}>
                      {t('pages.insight.ispProfiles.presetCellular')}
                    </Button>
                    <Button size="small" onClick={() => applyPreset('xhttp')}>
                      {t('pages.insight.ispProfiles.presetXhttp')}
                    </Button>
                  </Space>

                  <Row gutter={[12, 12]}>
                    <Col xs={24} sm={10}>
                      <Typography.Text strong style={{ display: 'block', marginBottom: 4 }}>
                        {t('pages.insight.ispProfiles.asnLabel')}
                      </Typography.Text>
                      <Space.Compact style={{ width: '100%' }}>
                        <InputNumber
                          aria-label={t('pages.insight.ispProfiles.asnLabel')}
                          min={0}
                          style={{ width: '100%', direction: 'ltr' }}
                          value={editing.asn}
                          onChange={(v) => setEditing({ ...editing, asn: Number(v) || 0 })}
                          placeholder="0 = Global"
                        />
                      </Space.Compact>
                      {uniqueObserved.length > 0 && (
                        <Select
                          aria-label={t('pages.insight.ispProfiles.pickObservedIsp')}
                          size="small"
                          allowClear
                          style={{ width: '100%', marginTop: 6 }}
                          placeholder={t('pages.insight.ispProfiles.pickObservedIsp')}
                          options={[
                            { value: 0, label: t('pages.insight.ispProfiles.globalFallback') },
                            ...uniqueObserved.map((isp) => ({
                              value: isp.asn,
                              label: `${isp.name} (AS${isp.asn})`,
                            })),
                          ]}
                          onChange={(v) => {
                            if (typeof v !== 'number') return;
                            const found = uniqueObserved.find((x) => x.asn === v);
                            setEditing({
                              ...editing,
                              asn: v,
                              name:
                                editing.name ||
                                (v === 0
                                  ? t('pages.insight.ispProfiles.globalFallback')
                                  : `${found?.name ?? `AS${v}`} (AS${v})`),
                            });
                          }}
                        />
                      )}
                    </Col>
                    <Col xs={24} sm={14}>
                      <Typography.Text strong style={{ display: 'block', marginBottom: 4 }}>
                        {t('pages.insight.ispProfiles.nameLabel')}
                      </Typography.Text>
                      <Input
                        aria-label={t('pages.insight.ispProfiles.nameLabel')}
                        value={editing.name}
                        onChange={(e) => setEditing({ ...editing, name: e.target.value })}
                        placeholder={t('pages.insight.ispProfiles.namePlaceholder')}
                      />
                    </Col>
                  </Row>

                  {/* Fragment */}
                  <div
                    style={{
                      padding: 10,
                      borderRadius: 8,
                      border: '1px solid var(--ant-color-border-secondary, rgba(148,163,184,0.25))',
                    }}
                  >
                    <Space style={{ justifyContent: 'space-between', width: '100%' }}>
                      <Typography.Text strong>
                        {t('pages.insight.ispProfiles.fragmentSection')}
                      </Typography.Text>
                      <Switch
                        size="small"
                        aria-label={t('pages.insight.ispProfiles.fragmentSection')}
                        checked={editing.fragmentEnabled}
                        onChange={(checked) => setEditing({ ...editing, fragmentEnabled: checked })}
                      />
                    </Space>
                    {editing.fragmentEnabled && (
                      <Row gutter={[10, 8]} style={{ marginTop: 10 }}>
                        <Col xs={24} sm={8}>
                          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                            packets
                          </Typography.Text>
                          <Input
                            aria-label="fragment packets"
                            dir="ltr"
                            value={editing.fragmentPackets}
                            onChange={(e) =>
                              setEditing({ ...editing, fragmentPackets: e.target.value })
                            }
                            placeholder="tlshello"
                          />
                        </Col>
                        <Col xs={24} sm={8}>
                          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                            length
                          </Typography.Text>
                          <Input
                            aria-label="fragment length"
                            dir="ltr"
                            value={editing.fragmentLength}
                            onChange={(e) =>
                              setEditing({ ...editing, fragmentLength: e.target.value })
                            }
                            placeholder="10-20"
                          />
                        </Col>
                        <Col xs={24} sm={8}>
                          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                            interval (ms)
                          </Typography.Text>
                          <Input
                            aria-label="fragment interval"
                            dir="ltr"
                            value={editing.fragmentInterval}
                            onChange={(e) =>
                              setEditing({ ...editing, fragmentInterval: e.target.value })
                            }
                            placeholder="10-20"
                          />
                        </Col>
                      </Row>
                    )}
                  </div>

                  {/* Noise */}
                  <div
                    style={{
                      padding: 10,
                      borderRadius: 8,
                      border: '1px solid var(--ant-color-border-secondary, rgba(148,163,184,0.25))',
                    }}
                  >
                    <Space style={{ justifyContent: 'space-between', width: '100%' }}>
                      <Typography.Text strong>
                        {t('pages.insight.ispProfiles.noiseSection')}
                      </Typography.Text>
                      <Switch
                        size="small"
                        aria-label={t('pages.insight.ispProfiles.noiseSection')}
                        checked={editing.noiseEnabled}
                        onChange={(checked) => setEditing({ ...editing, noiseEnabled: checked })}
                      />
                    </Space>
                    {editing.noiseEnabled && (
                      <Row gutter={[10, 8]} style={{ marginTop: 10 }}>
                        <Col xs={24} sm={8}>
                          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                            type
                          </Typography.Text>
                          <Select
                            aria-label="noise type"
                            style={{ width: '100%' }}
                            value={editing.noiseType}
                            onChange={(v) => setEditing({ ...editing, noiseType: v })}
                            options={[
                              { value: 'rand', label: 'rand' },
                              { value: 'str', label: 'str' },
                              { value: 'base64', label: 'base64' },
                            ]}
                          />
                        </Col>
                        <Col xs={24} sm={8}>
                          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                            packet
                          </Typography.Text>
                          <Input
                            aria-label="noise packet"
                            dir="ltr"
                            value={editing.noisePacket}
                            onChange={(e) =>
                              setEditing({ ...editing, noisePacket: e.target.value })
                            }
                            placeholder="10-20"
                          />
                        </Col>
                        <Col xs={24} sm={8}>
                          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                            delay (ms)
                          </Typography.Text>
                          <Input
                            aria-label="noise delay"
                            dir="ltr"
                            value={editing.noiseDelay}
                            onChange={(e) => setEditing({ ...editing, noiseDelay: e.target.value })}
                            placeholder="10-16"
                          />
                        </Col>
                      </Row>
                    )}
                  </div>

                  {/* XMUX */}
                  <div
                    style={{
                      padding: 10,
                      borderRadius: 8,
                      border: '1px solid var(--ant-color-border-secondary, rgba(148,163,184,0.25))',
                    }}
                  >
                    <Space style={{ justifyContent: 'space-between', width: '100%' }}>
                      <Typography.Text strong>
                        {t('pages.insight.ispProfiles.xmuxSection')}
                      </Typography.Text>
                      <Switch
                        size="small"
                        aria-label={t('pages.insight.ispProfiles.xmuxSection')}
                        checked={editing.xmuxEnabled}
                        onChange={(checked) => setEditing({ ...editing, xmuxEnabled: checked })}
                      />
                    </Space>
                    {editing.xmuxEnabled && (
                      <Row gutter={[10, 8]} style={{ marginTop: 10 }}>
                        <Col xs={24} sm={8}>
                          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                            maxConcurrency
                          </Typography.Text>
                          <Input
                            aria-label="xmux maxConcurrency"
                            dir="ltr"
                            value={editing.xmuxMaxConc}
                            onChange={(e) =>
                              setEditing({ ...editing, xmuxMaxConc: e.target.value })
                            }
                            placeholder="8-16"
                          />
                        </Col>
                        <Col xs={24} sm={8}>
                          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                            cMaxReuseTimes
                          </Typography.Text>
                          <Input
                            aria-label="xmux cMaxReuseTimes"
                            dir="ltr"
                            value={editing.xmuxCMaxReuse}
                            onChange={(e) =>
                              setEditing({ ...editing, xmuxCMaxReuse: e.target.value })
                            }
                            placeholder="32-64"
                          />
                        </Col>
                        <Col xs={24} sm={8}>
                          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                            hMaxRequestTimes
                          </Typography.Text>
                          <Input
                            aria-label="xmux hMaxRequestTimes"
                            dir="ltr"
                            value={editing.xmuxHMaxReq}
                            onChange={(e) =>
                              setEditing({ ...editing, xmuxHMaxReq: e.target.value })
                            }
                            placeholder="600-900"
                          />
                        </Col>
                      </Row>
                    )}
                  </div>

                  {/* Optional FinalMask JSON */}
                  <div>
                    <Typography.Text strong style={{ display: 'block', marginBottom: 4 }}>
                      {t('pages.insight.ispProfiles.finalMaskLabel')}
                    </Typography.Text>
                    <Input.TextArea
                      aria-label={t('pages.insight.ispProfiles.finalMaskLabel')}
                      dir="ltr"
                      rows={2}
                      value={editing.finalMaskJson ?? ''}
                      onChange={(e) => setEditing({ ...editing, finalMaskJson: e.target.value })}
                      placeholder='{"tcp":[{"type":"header-http"}]}'
                    />
                  </div>
                </Space>
              </Card>
            ) : profiles.length === 0 ? (
              <Empty description={t('pages.insight.ispProfiles.empty')} />
            ) : (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                {profiles.map((prof) => (
                  <div
                    key={prof.id}
                    style={{
                      padding: '10px 12px',
                      borderRadius: 10,
                      border: '1px solid var(--ant-color-border-secondary, rgba(148,163,184,0.25))',
                      display: 'flex',
                      justifyContent: 'space-between',
                      alignItems: 'center',
                      gap: 12,
                      flexWrap: 'wrap',
                    }}
                  >
                    <div>
                      <Space wrap size={[6, 4]}>
                        <Tag
                          color={prof.asn === 0 ? 'default' : 'blue'}
                          style={{ direction: 'ltr' }}
                        >
                          {prof.asn === 0
                            ? t('pages.insight.ispProfiles.globalTag')
                            : `AS${prof.asn}`}
                        </Tag>
                        <Typography.Text strong>{prof.name}</Typography.Text>
                      </Space>
                      <div style={{ marginTop: 6 }}>
                        <Space wrap size={[4, 4]}>
                          {prof.fragmentEnabled && (
                            <Tag color="cyan" style={{ direction: 'ltr' }}>
                              Fragment: {prof.fragmentPackets} ({prof.fragmentLength})
                            </Tag>
                          )}
                          {prof.noiseEnabled && (
                            <Tag color="purple" style={{ direction: 'ltr' }}>
                              Noise: {prof.noiseType} {prof.noisePacket}
                            </Tag>
                          )}
                          {prof.xmuxEnabled && (
                            <Tag color="geekblue" style={{ direction: 'ltr' }}>
                              XMUX: {prof.xmuxMaxConc}
                            </Tag>
                          )}
                          {prof.finalMaskJson && <Tag color="gold">FinalMask</Tag>}
                        </Space>
                      </div>
                    </div>
                    <Space>
                      <Switch
                        size="small"
                        aria-label={prof.name}
                        checked={prof.enabled}
                        onChange={(checked) => handleToggleEnabled(prof.id, checked)}
                      />
                      <Button
                        size="small"
                        icon={<EditOutlined aria-hidden />}
                        aria-label={t('edit')}
                        onClick={() => setEditing(prof)}
                      />
                      <Popconfirm
                        title={t('pages.insight.ispProfiles.deleteConfirm')}
                        onConfirm={() => handleDelete(prof.id)}
                      >
                        <Button
                          size="small"
                          danger
                          icon={<DeleteOutlined aria-hidden />}
                          aria-label={t('delete')}
                        />
                      </Popconfirm>
                    </Space>
                  </div>
                ))}
              </div>
            )}
          </Space>
        </Spin>
      </Modal>
    </>
  );
}
