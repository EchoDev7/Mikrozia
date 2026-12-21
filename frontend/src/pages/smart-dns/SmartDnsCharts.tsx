import { Card, Col, Row, Tag, Tooltip, Typography } from 'antd';
import { useTranslation } from 'react-i18next';

const { Text } = Typography;

interface SmartDnsChartsProps {
  dnsQueries?: number[];
  blockedFiltering?: number[];
  numReplacedSafebrowsing?: number;
  numReplacedParental?: number;
  numReplacedSafesearch?: number;
}

export default function SmartDnsCharts({
  dnsQueries = [],
  blockedFiltering = [],
  numReplacedSafebrowsing = 0,
  numReplacedParental = 0,
  numReplacedSafesearch = 0,
}: SmartDnsChartsProps) {
  const { t } = useTranslation();

  const len = Math.max(dnsQueries.length, blockedFiltering.length);
  if (len === 0) return null;

  const maxVal = Math.max(1, ...dnsQueries, ...blockedFiltering);
  const bars = Array.from({ length: len }, (_, i) => {
    const q = dnsQueries[i] ?? 0;
    const b = blockedFiltering[i] ?? 0;
    const hoursAgo = len - 1 - i;
    return {
      idx: i,
      label: hoursAgo === 0 ? t('pages.smartDns.nowLabel') : `-${hoursAgo}h`,
      queries: q,
      blocked: b,
      qPct: Math.max(q > 0 ? 4 : 0, Math.round((q / maxVal) * 100)),
      bPct: Math.max(b > 0 ? 4 : 0, Math.round((b / maxVal) * 100)),
    };
  });

  return (
    <Card
      size="small"
      title={t('pages.smartDns.chart24hTitle')}
      extra={
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
          <Tag color="blue">{t('pages.smartDns.legendQueries')}</Tag>
          <Tag color="red">{t('pages.smartDns.legendBlocked')}</Tag>
          {numReplacedSafebrowsing > 0 && (
            <Tag color="volcano">
              {t('pages.smartDns.safeBrowsingLabel')}: {numReplacedSafebrowsing.toLocaleString()}
            </Tag>
          )}
          {numReplacedParental > 0 && (
            <Tag color="magenta">
              {t('pages.smartDns.parentalLabel')}: {numReplacedParental.toLocaleString()}
            </Tag>
          )}
          {numReplacedSafesearch > 0 && (
            <Tag color="purple">
              {t('pages.smartDns.safeSearchLabel')}: {numReplacedSafesearch.toLocaleString()}
            </Tag>
          )}
        </div>
      }
    >
      <div
        dir="ltr"
        style={{
          display: 'flex',
          alignItems: 'flex-end',
          gap: 3,
          height: 120,
          paddingTop: 8,
          paddingBottom: 4,
          width: '100%',
        }}
      >
        {bars.map((bar) => (
          <Tooltip
            key={bar.idx}
            title={
              <div>
                <div>{bar.label}</div>
                <div>
                  {t('pages.smartDns.legendQueries')}: {bar.queries.toLocaleString()}
                </div>
                <div>
                  {t('pages.smartDns.legendBlocked')}: {bar.blocked.toLocaleString()}
                </div>
              </div>
            }
          >
            <div
              style={{
                flex: 1,
                height: '100%',
                display: 'flex',
                alignItems: 'flex-end',
                justifyContent: 'center',
                gap: 1,
                cursor: 'pointer',
              }}
            >
              <div
                style={{
                  width: '48%',
                  height: `${bar.qPct}%`,
                  minHeight: bar.queries > 0 ? 3 : 1,
                  background: '#3b82f6',
                  borderRadius: '2px 2px 0 0',
                  opacity: bar.queries > 0 ? 0.85 : 0.15,
                  transition: 'height 0.2s ease',
                }}
              />
              <div
                style={{
                  width: '48%',
                  height: `${bar.bPct}%`,
                  minHeight: bar.blocked > 0 ? 3 : 0,
                  background: '#ef4444',
                  borderRadius: '2px 2px 0 0',
                  opacity: bar.blocked > 0 ? 0.9 : 0,
                  transition: 'height 0.2s ease',
                }}
              />
            </div>
          </Tooltip>
        ))}
      </div>
      <Row justify="space-between" style={{ marginTop: 4 }} dir="ltr">
        <Col>
          <Text type="secondary" style={{ fontSize: 11 }}>
            -{len - 1}h
          </Text>
        </Col>
        <Col>
          <Text type="secondary" style={{ fontSize: 11 }}>
            -{Math.floor((len - 1) / 2)}h
          </Text>
        </Col>
        <Col>
          <Text type="secondary" style={{ fontSize: 11 }}>
            {t('pages.smartDns.nowLabel')}
          </Text>
        </Col>
      </Row>
    </Card>
  );
}
