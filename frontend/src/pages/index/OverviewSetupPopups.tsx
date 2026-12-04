import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Typography } from 'antd';
import { ApiOutlined, CloseOutlined, SafetyCertificateOutlined } from '@ant-design/icons';

import type { Status } from '@/models/status';
import type { RouterOSAPIStatus } from '@/api/queries/useRouterOSAPIStatus';

// Kept in-memory for the current SPA session so dismissing a notice hides it
// while navigating across menus, while a full page refresh or new login shows
// any still-incomplete critical setup notice again.
const dismissedTipsInSession = new Set<string>();

export function resetDismissedSetupTipsForTest(): void {
  dismissedTipsInSession.clear();
}

interface SetupPopupItem {
  id: string;
  icon: React.ReactNode;
  accentColor: string;
  title: string;
  description: string;
  actionLabel: string;
  to: string;
}

interface OverviewSetupPopupsProps {
  status: Status;
  routerosStatus?: RouterOSAPIStatus | null;
  isMobile: boolean;
  onNavigate: (to: string) => void;
}

export default function OverviewSetupPopups({
  status,
  routerosStatus,
  isMobile,
  onNavigate,
}: OverviewSetupPopupsProps) {
  const { t } = useTranslation();
  const [dismissed, setDismissed] = useState<Set<string>>(() => new Set(dismissedTipsInSession));

  const dismissTip = (id: string) => {
    dismissedTipsInSession.add(id);
    setDismissed(new Set(dismissedTipsInSession));
  };

  const items = useMemo<SetupPopupItem[]>(() => {
    const out: SetupPopupItem[] = [];

    // 1. MikroTik RouterOS API not configured yet (required for core MikroTik features)
    if (routerosStatus?.state === 'not_configured') {
      out.push({
        id: 'routeros-api',
        icon: <ApiOutlined aria-hidden />,
        accentColor: '#1677ff',
        title: t('pages.index.setupPopupRouterosTitle', {
          defaultValue: 'Connect MikroTik RouterOS API (Required)',
        }),
        description: t('pages.index.setupPopupRouterosDesc', {
          defaultValue:
            'RouterOS API must be configured for Mikrozia to work properly with MikroTik (auto NAT rules, automatic Port 80 SSL issuance, live router CPU/RAM, and container updates).',
        }),
        actionLabel: t('pages.index.setupPopupRouterosAction', {
          defaultValue: 'Configure RouterOS',
        }),
        to: '/settings#routeros-nat',
      });
    }

    // 2. SSL / HTTPS certificate not configured yet
    if (!status.tlsCert?.configured) {
      out.push({
        id: 'ssl-cert',
        icon: <SafetyCertificateOutlined aria-hidden />,
        accentColor: '#fa8c16',
        title: t('pages.index.setupPopupSslTitle', {
          defaultValue: 'Enable HTTPS (SSL Certificate)',
        }),
        description: t('pages.index.setupPopupSslDesc', {
          defaultValue:
            'Your panel is served over plain HTTP. Issue a free Let’s Encrypt certificate (HTTP-01 or Cloudflare DNS-01) in one click.',
        }),
        actionLabel: t('pages.index.setupPopupSslAction', {
          defaultValue: 'Issue SSL Certificate',
        }),
        to: '/settings?sub=certs#general',
      });
    }

    return out.filter((item) => !dismissed.has(item.id));
  }, [dismissed, routerosStatus?.state, status.tlsCert?.configured, t]);

  if (items.length === 0) return null;

  return (
    <div
      role="region"
      aria-label={t('pages.index.setupPopupsRegion', { defaultValue: 'Setup recommendations' })}
      style={{
        display: 'grid',
        gridTemplateColumns: isMobile ? '1fr' : 'repeat(auto-fit, minmax(260px, 1fr))',
        gap: 12,
        marginTop: 12,
        marginBottom: 12,
        width: '100%',
      }}
    >
      {items.map((item) => (
        <div
          key={item.id}
          style={{
            background: 'var(--ant-color-bg-container)',
            border: '1px solid var(--ant-color-border)',
            borderInlineStart: `3px solid ${item.accentColor}`,
            borderRadius: 10,
            padding: '12px 14px',
            display: 'flex',
            flexDirection: 'column',
            justifyContent: 'space-between',
            gap: 10,
          }}
        >
          <div style={{ display: 'flex', alignItems: 'flex-start', gap: 10 }}>
            <span
              style={{
                color: item.accentColor,
                fontSize: 16,
                lineHeight: 1.4,
                flexShrink: 0,
              }}
              aria-hidden
            >
              {item.icon}
            </span>
            <div style={{ flex: 1, minWidth: 0 }}>
              <Typography.Text strong style={{ display: 'block', fontSize: 13 }}>
                {item.title}
              </Typography.Text>
              <Typography.Text
                type="secondary"
                style={{ display: 'block', fontSize: 12, marginTop: 3, lineHeight: 1.5 }}
              >
                {item.description}
              </Typography.Text>
            </div>
            <Button
              type="text"
              size="small"
              icon={<CloseOutlined aria-hidden />}
              aria-label={t('pages.index.setupPopupDismiss', {
                title: item.title,
                defaultValue: 'Dismiss {title}',
              })}
              onClick={() => dismissTip(item.id)}
              style={{ flexShrink: 0, marginTop: -2, marginInlineEnd: -4 }}
            />
          </div>
          <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
            <Button size="small" type="primary" ghost onClick={() => onNavigate(item.to)}>
              {item.actionLabel}
            </Button>
          </div>
        </div>
      ))}
    </div>
  );
}
