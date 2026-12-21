import { Card, Col, Row, Tag, Tooltip, Typography } from 'antd';
import { useTranslation } from 'react-i18next';

const { Text } = Typography;

interface SmartDnsChartsProps {
  timeUnits?: string;
  statsDays?: number;
  dnsQueries?: number[];
  blockedFiltering?: number[];
  numReplacedSafebrowsing?: number;
  numReplacedParental?: number;
  numReplacedSafesearch?: number;
}

export default function SmartDnsCharts({
  timeUnits = 'hours',
  statsDays = 1,
  dnsQueries = [],
  blockedFiltering = [],
  numReplacedSafebrowsing = 0,
  numReplacedParental = 0,
  numReplacedSafesearch = 0,
}: SmartDnsChartsProps) {
  const { t } = useTranslation();

  const len = Math.max(dnsQueries.length, blockedFiltering.length);
  if (len === 0) return null;

  const isDays = timeUnits === 'days';
  const unitSuffix = isDays ? 'd' : 'h';
  const maxVal = Math.max(1, ...dnsQueries, ...blockedFiltering);
  const bars = Array.from({ length: len }, (_, i) => {
    const q = dnsQueries[i] ?? 0;
    const b = blockedFiltering[i] ?? 0;
    const ago = len - 1 - i;
    return {
      idx: i,
      label: ago === 0 ? t('pages.smartDns.nowLabel') : `-${ago}${unitSuffix}`,
      isNow: ago === 0,
      queries: q,
      blocked: b,
      qPct: Math.max(q > 0 ? 4 : 0, Math.round((q / maxVal) * 100)),
      bPct: Math.max(b > 0 ? 4 : 0, Math.round((b / maxVal) * 100)),
    };
  });

  const chartTitle =
    statsDays === 30
      ? t('pages.smartDns.chart30dTitle')
      : statsDays === 7
        ? isDays
          ? t('pages.smartDns.chart7dTitle')
          : t('pages.smartDns.chart7dHourlyTitle')
        : t('pages.smartDns.chart24hTitle');

  return (
    <Card
      size="small"
      title={chartTitle}
      extra={
        <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: 6 }}>
          <Tag
            style={{
              background: 'rgba(59, 130, 246, 0.14)',
              borderColor: '#3b82f6',
              color: '#3b82f6',
            }}
          >
            {t('pages.smartDns.legendQueries')}
          </Tag>
          <Tag
            style={{
              background: 'rgba(239, 68, 68, 0.14)',
              borderColor: '#ef4444',
              color: '#ef4444',
            }}
          >
            {t('pages.smartDns.legendBlocked')}
          </Tag>
          <Tag color={numReplacedSafebrowsing > 0 ? 'volcano' : 'default'}>
            {t('pages.smartDns.safeBrowsingLabel')}:{' '}
            <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
              {numReplacedSafebrowsing.toLocaleString()}
            </span>
          </Tag>
          <Tag color={numReplacedParental > 0 ? 'magenta' : 'default'}>
            {t('pages.smartDns.parentalLabel')}:{' '}
            <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
              {numReplacedParental.toLocaleString()}
            </span>
          </Tag>
          <Tag color={numReplacedSafesearch > 0 ? 'purple' : 'default'}>
            {t('pages.smartDns.safeSearchLabel')}:{' '}
            <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
              {numReplacedSafesearch.toLocaleString()}
            </span>
          </Tag>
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
                <div style={{ fontWeight: 600 }}>
                  {bar.isNow ? (
                    bar.label
                  ) : (
                    <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                      {bar.label}
                    </span>
                  )}
                </div>
                <div>
                  {t('pages.smartDns.legendQueries')}:{' '}
                  <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                    {bar.queries.toLocaleString()}
                  </span>
                </div>
                <div>
                  {t('pages.smartDns.legendBlocked')}:{' '}
                  <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                    {bar.blocked.toLocaleString()}
                  </span>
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
            <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
              -{len - 1}
              {unitSuffix}
            </span>
          </Text>
        </Col>
        <Col>
          <Text type="secondary" style={{ fontSize: 11 }}>
            <span dir="ltr" style={{ unicodeBidi: 'isolate' }}>
              -{Math.floor((len - 1) / 2)}
              {unitSuffix}
            </span>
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
