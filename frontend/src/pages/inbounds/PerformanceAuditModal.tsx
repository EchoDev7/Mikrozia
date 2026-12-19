import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import {
  Alert,
  Button,
  Col,
  Empty,
  Modal,
  Progress,
  Row,
  Space,
  Spin,
  Statistic,
  Tag,
  Typography,
  message,
} from 'antd';
import {
  CheckCircleOutlined,
  EditOutlined,
  ExclamationCircleOutlined,
  InfoCircleOutlined,
  ReloadOutlined,
  SafetyCertificateOutlined,
  ThunderboltOutlined,
  WarningOutlined,
} from '@ant-design/icons';

import { HttpUtil } from '@/utils';

export interface PerformanceAuditItem {
  id: string;
  severity: 'critical' | 'warning' | 'info' | 'pass';
  category: string;
  inboundId?: number;
  nodeName?: string;
  remark?: string;
  protocol?: string;
  port?: number;
  code: string;
  current?: string;
  recommended?: string;
  fixable?: boolean;
}

export interface PerformanceAuditSummary {
  totalInbounds: number;
  enabledInbounds: number;
  tcpCount: number;
  udpCount: number;
  passCount: number;
  warningCount: number;
  criticalCount: number;
  infoCount: number;
}

export interface PerformanceAuditResponse {
  score: number;
  grade: 'A' | 'B' | 'C' | 'D';
  summary: PerformanceAuditSummary;
  items: PerformanceAuditItem[];
  generatedAt: number;
}

interface PerformanceAuditModalProps {
  open: boolean;
  onClose: () => void;
  onEditInbound?: (inboundId: number) => void;
}

const SEVERITY_COLOR: Record<PerformanceAuditItem['severity'], string> = {
  critical: 'error',
  warning: 'warning',
  info: 'processing',
  pass: 'success',
};

function severityIcon(severity: PerformanceAuditItem['severity']) {
  switch (severity) {
    case 'critical':
      return <ExclamationCircleOutlined aria-hidden />;
    case 'warning':
      return <WarningOutlined aria-hidden />;
    case 'info':
      return <InfoCircleOutlined aria-hidden />;
    case 'pass':
      return <CheckCircleOutlined aria-hidden />;
  }
}

export default function PerformanceAuditModal({
  open,
  onClose,
  onEditInbound,
}: PerformanceAuditModalProps) {
  const { t } = useTranslation();
  const [messageApi, messageContextHolder] = message.useMessage();
  const [fixingId, setFixingId] = useState<string | null>(null);
  const {
    data: report = null,
    isFetching: loading,
    error: queryError,
    refetch,
  } = useQuery<PerformanceAuditResponse>({
    queryKey: ['insight', 'performance-audit'],
    enabled: open,
    staleTime: 0,
    queryFn: async () => {
      const msg = await HttpUtil.get('/panel/api/insight/performance-audit');
      if (msg?.success && msg.obj) {
        return msg.obj as PerformanceAuditResponse;
      }
      throw new Error(msg?.msg || t('somethingWentWrong'));
    },
  });
  const error = queryError instanceof Error ? queryError.message : '';
  const fetchAudit = () => refetch();

  const applyQuickFix = async (item: PerformanceAuditItem) => {
    setFixingId(item.id);
    try {
      const res = await HttpUtil.post(
        '/panel/api/insight/performance-audit/fix',
        {
          inboundId: item.inboundId ?? 0,
          code: item.code,
        },
        { headers: { 'Content-Type': 'application/json' } },
      );
      if (res?.success) {
        messageApi.success(t('pages.inbounds.audit.fixApplied'));
        await refetch();
      } else {
        messageApi.error(res?.msg || t('somethingWentWrong'));
      }
    } finally {
      setFixingId(null);
    }
  };

  const scoreColor = !report
    ? '#1677ff'
    : report.score >= 90
      ? '#52c41a'
      : report.score >= 75
        ? '#1677ff'
        : report.score >= 55
          ? '#faad14'
          : '#ff4d4f';

  return (
    <>
      {messageContextHolder}
      <Modal
        open={open}
        onCancel={onClose}
        width={780}
        title={
          <Space>
            <SafetyCertificateOutlined aria-hidden style={{ color: scoreColor }} />
            <span>{t('pages.inbounds.audit.title')}</span>
            {report && (
              <Tag color={scoreColor} style={{ marginInlineStart: 4, fontWeight: 700 }}>
                {report.grade} · {report.score}/100
              </Tag>
            )}
          </Space>
        }
        footer={
          <Space>
            <Button
              icon={<ReloadOutlined aria-hidden />}
              onClick={() => void fetchAudit()}
              loading={loading}
            >
              {t('refresh')}
            </Button>
            <Button type="primary" onClick={onClose}>
              {t('close')}
            </Button>
          </Space>
        }
      >
        <Spin spinning={loading}>
          {error ? (
            <Alert type="error" showIcon message={error} />
          ) : !report ? (
            <div style={{ minHeight: 140 }} />
          ) : (
            <Space orientation="vertical" size="middle" style={{ width: '100%' }}>
              <Alert type="info" showIcon message={t('pages.inbounds.audit.readOnlyNotice')} />

              <Row gutter={[16, 12]} align="middle">
                <Col xs={24} sm={6} style={{ textAlign: 'center' }}>
                  <Progress
                    type="dashboard"
                    percent={report.score}
                    strokeColor={scoreColor}
                    size={104}
                    format={() => (
                      <div style={{ lineHeight: 1.1 }}>
                        <div style={{ fontSize: 22, fontWeight: 700 }}>{report.score}</div>
                        <div style={{ fontSize: 12, opacity: 0.7 }}>
                          {t('pages.inbounds.audit.gradeLabel', { grade: report.grade })}
                        </div>
                      </div>
                    )}
                  />
                </Col>
                <Col xs={12} sm={6}>
                  <Statistic
                    title={t('pages.inbounds.audit.enabledInbounds')}
                    value={report.summary.enabledInbounds}
                    suffix={`/ ${report.summary.totalInbounds}`}
                  />
                </Col>
                <Col xs={12} sm={6}>
                  <Statistic
                    title={t('pages.inbounds.audit.transportMix')}
                    value={`${report.summary.tcpCount} TCP / ${report.summary.udpCount} UDP`}
                    styles={{ content: { fontSize: 16 } }}
                  />
                </Col>
                <Col xs={24} sm={6}>
                  <Space wrap size={[4, 4]}>
                    <Tag color="success">
                      {t('pages.inbounds.audit.passedCount', { count: report.summary.passCount })}
                    </Tag>
                    <Tag color="warning">
                      {t('pages.inbounds.audit.warningsCount', {
                        count: report.summary.warningCount,
                      })}
                    </Tag>
                    {report.summary.criticalCount > 0 && (
                      <Tag color="error">
                        {t('pages.inbounds.audit.criticalCount', {
                          count: report.summary.criticalCount,
                        })}
                      </Tag>
                    )}
                  </Space>
                </Col>
              </Row>

              {report.items.length === 0 ? (
                <Empty description={t('pages.inbounds.audit.noItems')} />
              ) : (
                <div
                  style={{
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 10,
                    maxHeight: 420,
                    overflowY: 'auto',
                  }}
                >
                  {report.items.map((item) => (
                    <div
                      key={item.id}
                      style={{
                        padding: '10px 12px',
                        borderRadius: 10,
                        border:
                          '1px solid var(--ant-color-border-secondary, rgba(148,163,184,0.25))',
                        display: 'flex',
                        justifyContent: 'space-between',
                        alignItems: 'flex-start',
                        gap: 12,
                      }}
                    >
                      <div style={{ flex: 1, minWidth: 0 }}>
                        <Space wrap size={[6, 4]} style={{ marginBottom: 4 }}>
                          <Tag
                            icon={severityIcon(item.severity)}
                            color={SEVERITY_COLOR[item.severity]}
                          >
                            {t(`pages.inbounds.audit.severity.${item.severity}`)}
                          </Tag>
                          {item.remark && <Typography.Text strong>{item.remark}</Typography.Text>}
                          {item.nodeName && <Tag>{item.nodeName}</Tag>}
                          {item.port ? (
                            <Tag style={{ direction: 'ltr' }}>
                              {(item.protocol || '').toUpperCase()}:{item.port}
                            </Tag>
                          ) : null}
                        </Space>
                        <div style={{ fontSize: 13 }}>
                          {t(`pages.inbounds.audit.rules.${item.code}.title`)}
                        </div>
                        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                          {t(`pages.inbounds.audit.rules.${item.code}.desc`)}
                        </Typography.Text>
                        {(item.current || item.recommended) && (
                          <div style={{ marginTop: 6, fontSize: 12 }}>
                            {item.current && (
                              <Tag style={{ direction: 'ltr' }}>
                                {t('pages.inbounds.audit.current')}: {item.current}
                              </Tag>
                            )}
                            {item.recommended && (
                              <Tag color="blue" style={{ direction: 'ltr' }}>
                                {t('pages.inbounds.audit.recommended')}: {item.recommended}
                              </Tag>
                            )}
                          </div>
                        )}
                      </div>
                      <Space size={6}>
                        {item.fixable && item.severity !== 'pass' && (
                          <Button
                            size="small"
                            type="primary"
                            icon={<ThunderboltOutlined aria-hidden />}
                            loading={fixingId === item.id}
                            onClick={() => void applyQuickFix(item)}
                          >
                            {t('pages.inbounds.audit.quickFix')}
                          </Button>
                        )}
                        {item.inboundId && onEditInbound && item.severity !== 'pass' && (
                          <Button
                            size="small"
                            icon={<EditOutlined aria-hidden />}
                            onClick={() => {
                              onClose();
                              onEditInbound(item.inboundId!);
                            }}
                          >
                            {t('edit')}
                          </Button>
                        )}
                      </Space>
                    </div>
                  ))}
                </div>
              )}
            </Space>
          )}
        </Spin>
      </Modal>
    </>
  );
}
