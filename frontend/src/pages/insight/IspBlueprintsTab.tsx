import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import {
  Alert,
  Button,
  Card,
  Descriptions,
  Empty,
  Input,
  InputNumber,
  Modal,
  Progress,
  Select,
  Space,
  Spin,
  Tag,
  message,
} from 'antd';
import {
  BulbOutlined,
  CheckCircleOutlined,
  PlusOutlined,
  WarningOutlined,
} from '@ant-design/icons';

import { HttpUtil } from '@/utils';

export interface ParameterRank {
  value: string;
  avgScore: number;
  samples: number;
  passRate: number;
  unrepliedRate: number;
}

export interface BlueprintSpec {
  nodeId: number;
  nodeName: string;
  sourceInboundId: number;
  remark: string;
  protocol: string;
  port: number;
  netProto: string;
  transport: string;
  security: string;
  flow?: string;
  sni?: string;
  target?: string;
  fingerprint?: string;
  alpn?: string;
  path?: string;
  xhttpMode?: string;
  xmuxEnabled?: boolean;
  salamander?: boolean;
}

export interface ConfigBlueprint {
  id: string;
  scope: 'global' | 'isp';
  asn: number;
  ispName: string;
  ispLabelFa: string;
  expectedScore: number;
  confidence: number;
  totalSamples: number;
  alreadyExists?: boolean;
  spec: BlueprintSpec;
  reasonsEn: string[];
  reasonsFa: string[];
  warningsEn?: string[];
  warningsFa?: string[];
}

export interface IspBlueprintResponse {
  hours: number;
  blueprints: ConfigBlueprint[];
  dimensions: {
    protocols: ParameterRank[];
    ports: ParameterRank[];
    transports: ParameterRank[];
    securities: ParameterRank[];
    nodes: ParameterRank[];
  };
}

interface ApplyBlueprintResult {
  inboundId: number;
  remark: string;
  port: number;
  protocol: string;
  nodeId: number;
}

interface IspBlueprintsTabProps {
  hours: number;
}

export default function IspBlueprintsTab({ hours }: IspBlueprintsTabProps) {
  const { t, i18n } = useTranslation();
  const isFa = i18n.language.startsWith('fa');
  const queryClient = useQueryClient();
  const [messageApi, messageContextHolder] = message.useMessage();

  const [applyDraft, setApplyDraft] = useState<BlueprintSpec | null>(null);
  const [selectedGroup, setSelectedGroup] = useState<string>('');

  const { data: groups } = useQuery<Array<{ name: string }>>({
    queryKey: ['insight-client-groups'],
    enabled: applyDraft !== null,
    queryFn: async () => {
      const res = await HttpUtil.get<Array<{ name?: string }>>(
        '/panel/api/clients/groups',
        undefined,
        { silent: true },
      );
      return res.success && Array.isArray(res.obj)
        ? res.obj.filter((g): g is { name: string } => Boolean(g?.name))
        : [];
    },
  });

  const { data, isLoading } = useQuery<IspBlueprintResponse>({
    queryKey: ['insight-blueprints', hours],
    queryFn: async () => {
      const res = await HttpUtil.get<IspBlueprintResponse>(
        `/panel/api/insight/blueprints?hours=${hours}`,
      );
      if (!res.success || !res.obj) {
        throw new Error(res.msg || 'Failed to load blueprints');
      }
      return res.obj;
    },
    refetchInterval: 60_000,
  });

  const applyMutation = useMutation({
    mutationFn: async (payload: { spec: BlueprintSpec; groupName?: string }) => {
      const res = await HttpUtil.post<ApplyBlueprintResult>(
        '/panel/api/insight/apply-blueprint',
        payload,
        { headers: { 'Content-Type': 'application/json' } },
      );
      if (!res.success || !res.obj) {
        throw new Error(res.msg || 'Failed to apply blueprint');
      }
      return res.obj;
    },
    onSuccess: (created) => {
      void messageApi.success(
        t('pages.insight.applySuccess', { remark: created.remark, port: created.port }),
        5,
      );
      setApplyDraft(null);
      setSelectedGroup('');
      void queryClient.invalidateQueries({ queryKey: ['inbounds'] });
      void queryClient.invalidateQueries({ queryKey: ['insight-matrix'] });
    },
    onError: (err) => {
      const detail = err instanceof Error && err.message ? err.message : '';
      void messageApi.error(detail || t('pages.insight.applyFailed'), 5);
    },
  });

  if (isLoading) {
    return (
      <div style={{ padding: 48, textAlign: 'center' }}>
        <Spin size="large" />
      </div>
    );
  }

  const blueprints = data?.blueprints ?? [];
  const dims = data?.dimensions;

  if (blueprints.length === 0) {
    return <Empty description={t('pages.insight.emptyBlueprints')} style={{ padding: 48 }} />;
  }

  const renderDimCard = (title: string, items: ParameterRank[]) => {
    if (!items || items.length === 0) return null;
    return (
      <Card size="small" title={title}>
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
          {items.slice(0, 5).map((item) => (
            <div key={item.value}>
              <div
                style={{
                  display: 'flex',
                  justifyContent: 'space-between',
                  alignItems: 'center',
                  gap: 8,
                  fontSize: 12.5,
                  marginBottom: 2,
                }}
              >
                <span
                  dir="ltr"
                  title={item.value}
                  style={{
                    fontWeight: 600,
                    minWidth: 0,
                    overflow: 'hidden',
                    textOverflow: 'ellipsis',
                    whiteSpace: 'nowrap',
                  }}
                >
                  {item.value}
                </span>
                <span style={{ opacity: 0.78, whiteSpace: 'nowrap', flexShrink: 0 }}>
                  {item.avgScore}/100 · {item.samples} {t('pages.insight.samplesUnit')}
                </span>
              </div>
              <Progress
                percent={item.avgScore}
                showInfo={false}
                size="small"
                strokeColor={
                  item.avgScore >= 75 ? '#10b981' : item.avgScore >= 45 ? '#f59e0b' : '#ef4444'
                }
              />
            </div>
          ))}
        </div>
      </Card>
    );
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      {messageContextHolder}
      <Alert
        type="info"
        showIcon
        icon={<BulbOutlined aria-hidden />}
        title={t('pages.insight.blueprintHint')}
      />

      {dims && (
        <div
          style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))',
            gap: 12,
          }}
        >
          {renderDimCard(t('pages.insight.dimPorts'), dims.ports)}
          {renderDimCard(t('pages.insight.dimProtocols'), dims.protocols)}
          {renderDimCard(t('pages.insight.dimTransports'), dims.transports)}
          {renderDimCard(t('pages.insight.dimSecurities'), dims.securities)}
          {renderDimCard(t('pages.insight.dimNodes'), dims.nodes)}
        </div>
      )}

      <div
        style={{
          display: 'grid',
          gridTemplateColumns: 'repeat(auto-fit, minmax(460px, 1fr))',
          gap: 14,
        }}
      >
        {blueprints.map((bp) => {
          const title =
            bp.scope === 'global'
              ? t('pages.insight.globalBlueprint')
              : isFa && bp.ispLabelFa
                ? bp.ispLabelFa
                : bp.ispName;
          const reasons = isFa ? bp.reasonsFa : bp.reasonsEn;
          const warnings = isFa ? (bp.warningsFa ?? []) : (bp.warningsEn ?? []);

          return (
            <Card
              key={bp.id}
              title={
                <div style={{ display: 'flex', alignItems: 'center', gap: 6, minWidth: 0 }}>
                  <CheckCircleOutlined aria-hidden style={{ color: '#10b981', flexShrink: 0 }} />
                  <span
                    style={{
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                      whiteSpace: 'nowrap',
                    }}
                    title={title}
                  >
                    {title}
                  </span>
                  {bp.asn > 0 && (
                    <Tag dir="ltr" style={{ marginInlineEnd: 0, flexShrink: 0 }}>
                      AS{bp.asn}
                    </Tag>
                  )}
                </div>
              }
              extra={
                <Space size={6}>
                  {bp.alreadyExists && (
                    <Tag color="success" style={{ marginInlineEnd: 0 }}>
                      {t('pages.insight.blueprintAlreadyActive')}
                    </Tag>
                  )}
                  <Tag color="green" style={{ fontWeight: 700, marginInlineEnd: 0 }} dir="ltr">
                    {bp.expectedScore}/100 ({bp.confidence}%)
                  </Tag>
                </Space>
              }
              actions={[
                <Button
                  key="apply"
                  type={bp.alreadyExists ? 'default' : 'primary'}
                  icon={<PlusOutlined aria-hidden />}
                  onClick={() => setApplyDraft({ ...bp.spec })}
                >
                  {bp.alreadyExists
                    ? t('pages.insight.cloneFromBlueprint')
                    : t('pages.insight.createFromBlueprint')}
                </Button>,
              ]}
            >
              <Descriptions
                size="small"
                column={{ xs: 1, sm: 2 }}
                bordered
                style={{ tableLayout: 'auto', width: '100%' }}
                styles={{
                  label: { whiteSpace: 'nowrap', width: '1%' },
                  content: { wordBreak: 'normal', overflowWrap: 'break-word' },
                }}
              >
                <Descriptions.Item label={t('pages.insight.specNode')}>
                  <span
                    dir="ltr"
                    title={bp.spec.nodeName}
                    style={{
                      display: 'inline-block',
                      maxWidth: '100%',
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                      whiteSpace: 'nowrap',
                      verticalAlign: 'bottom',
                    }}
                  >
                    {bp.spec.nodeName}
                  </span>
                </Descriptions.Item>
                <Descriptions.Item label={t('pages.insight.specProtocol')}>
                  <span dir="ltr" style={{ whiteSpace: 'nowrap' }}>
                    {bp.spec.protocol.toUpperCase()}
                  </span>
                </Descriptions.Item>
                <Descriptions.Item label={t('pages.insight.specPort')}>
                  <span dir="ltr" style={{ whiteSpace: 'nowrap' }}>
                    {bp.spec.port}/{bp.spec.netProto.toUpperCase()}
                  </span>
                </Descriptions.Item>
                <Descriptions.Item label={t('pages.insight.specTransport')}>
                  <span dir="ltr" style={{ overflowWrap: 'anywhere' }}>
                    {bp.spec.transport.toUpperCase()}
                    {bp.spec.xhttpMode ? ` (${bp.spec.xhttpMode})` : ''}
                    {bp.spec.xmuxEnabled ? ' + XMUX' : ''}
                  </span>
                </Descriptions.Item>
                <Descriptions.Item label={t('pages.insight.specSecurity')}>
                  <span dir="ltr" style={{ overflowWrap: 'anywhere' }}>
                    {(bp.spec.security || 'none').toUpperCase()}
                    {bp.spec.salamander ? ' + Salamander' : ''}
                  </span>
                </Descriptions.Item>
                {bp.spec.flow && (
                  <Descriptions.Item label="Flow">
                    <span dir="ltr" style={{ overflowWrap: 'anywhere' }}>
                      {bp.spec.flow}
                    </span>
                  </Descriptions.Item>
                )}
                {bp.spec.sni && (
                  <Descriptions.Item label="SNI" span={2}>
                    <span
                      dir="ltr"
                      title={bp.spec.sni}
                      style={{
                        display: 'inline-block',
                        maxWidth: '100%',
                        overflow: 'hidden',
                        textOverflow: 'ellipsis',
                        whiteSpace: 'nowrap',
                        verticalAlign: 'bottom',
                      }}
                    >
                      {bp.spec.sni}
                    </span>
                  </Descriptions.Item>
                )}
                {bp.spec.fingerprint && (
                  <Descriptions.Item label="uTLS Fingerprint">
                    <span dir="ltr" style={{ whiteSpace: 'nowrap' }}>
                      {bp.spec.fingerprint}
                    </span>
                  </Descriptions.Item>
                )}
                {bp.spec.alpn && (
                  <Descriptions.Item label="ALPN">
                    <span dir="ltr">{bp.spec.alpn}</span>
                  </Descriptions.Item>
                )}
              </Descriptions>

              <div style={{ marginTop: 12, display: 'flex', flexDirection: 'column', gap: 6 }}>
                {reasons.map((r) => (
                  <div key={r} style={{ fontSize: 12.5 }}>
                    • {r}
                  </div>
                ))}
              </div>

              {warnings.length > 0 && (
                <Alert
                  style={{ marginTop: 10 }}
                  type="warning"
                  showIcon
                  icon={<WarningOutlined aria-hidden />}
                  title={warnings.join(' · ')}
                />
              )}
            </Card>
          );
        })}
      </div>

      <Modal
        open={applyDraft !== null}
        onCancel={() => setApplyDraft(null)}
        title={t('pages.insight.createFromBlueprint')}
        okText={t('pages.insight.confirmCreate')}
        confirmLoading={applyMutation.isPending}
        onOk={() => {
          if (applyDraft) {
            applyMutation.mutate({
              spec: applyDraft,
              groupName: selectedGroup || undefined,
            });
          }
        }}
      >
        {applyDraft && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 12, marginTop: 8 }}>
            <div>
              <div style={{ fontSize: 12.5, marginBottom: 4 }}>{t('pages.insight.specRemark')}</div>
              <Input
                aria-label={t('pages.insight.specRemark')}
                value={applyDraft.remark}
                onChange={(e) => setApplyDraft({ ...applyDraft, remark: e.target.value })}
              />
            </div>
            <div>
              <div style={{ fontSize: 12.5, marginBottom: 4 }}>
                {t('pages.insight.specPort')} ({applyDraft.netProto.toUpperCase()})
              </div>
              <InputNumber
                aria-label={t('pages.insight.specPort')}
                min={1}
                max={65535}
                style={{ width: '100%' }}
                value={applyDraft.port}
                onChange={(v) => setApplyDraft({ ...applyDraft, port: Number(v) || 443 })}
              />
            </div>
            <div>
              <div style={{ fontSize: 12.5, marginBottom: 4 }}>
                {t('pages.insight.attachGroupOptional')}
              </div>
              <Select
                aria-label={t('pages.insight.attachGroupOptional')}
                allowClear
                style={{ width: '100%' }}
                placeholder={t('pages.insight.attachGroupPlaceholder')}
                value={selectedGroup || undefined}
                onChange={(val) => setSelectedGroup(val ?? '')}
                options={(groups ?? []).map((g) => ({ value: g.name, label: g.name }))}
              />
            </div>
            <Alert type="info" showIcon title={t('pages.insight.applyPortHint')} />
          </div>
        )}
      </Modal>
    </div>
  );
}
