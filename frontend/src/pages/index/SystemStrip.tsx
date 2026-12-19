import { useTranslation } from 'react-i18next';
import { Card, Tag, Tooltip } from 'antd';
import {
  CloudServerOutlined,
  ContainerOutlined,
  EyeInvisibleOutlined,
  EyeOutlined,
  GlobalOutlined,
} from '@ant-design/icons';

import { TimeFormatter } from '@/utils';
import { activateOnKey } from '@/utils/a11y';
import type { Status } from '@/models/status';
import type { RouterOSAPIStatus } from '@/api/queries/useRouterOSAPIStatus';

interface SystemStripProps {
  status: Status;
  routerosStatus?: RouterOSAPIStatus | null;
  showIp: boolean;
  onToggleIp: () => void;
  onOpenRouterOS?: () => void;
}

export default function SystemStrip({
  status,
  routerosStatus,
  showIp,
  onToggleIp,
  onOpenRouterOS,
}: SystemStripProps) {
  const { t } = useTranslation();
  const routerosConnected = routerosStatus?.state === 'connected';
  const routerosUptime = routerosConnected ? routerosStatus?.uptimeSeconds : null;
  const hasRouterosUptime = routerosUptime != null && routerosUptime >= 0;

  const board = routerosConnected ? routerosStatus?.boardName?.trim() : '';
  const arch = routerosConnected ? routerosStatus?.architectureName?.trim() : '';
  const routerModel =
    board && arch && board.toLowerCase() !== arch.toLowerCase()
      ? `${board} · ${arch}`
      : board || arch || '—';
  const routerVersion = routerosConnected ? routerosStatus?.version?.trim() : '';

  const nat = routerosConnected ? routerosStatus?.managedNat : undefined;
  const natDriftParts: string[] = [];
  if (nat?.missingCount) {
    natDriftParts.push(t('pages.index.natMissingCount', { count: nat.missingCount }));
  }
  if (nat?.orphanCount) {
    natDriftParts.push(t('pages.index.natOrphanCount', { count: nat.orphanCount }));
  }

  return (
    <Card hoverable styles={{ body: { padding: 0 } }}>
      <div className="ov-strip-grid">
        {/* Column 1: MikroTik / RouterOS */}
        <div className="ov-strip-cell">
          {onOpenRouterOS ? (
            <div
              className="ov-kicker ov-kicker-icon ov-strip-link"
              role="button"
              tabIndex={0}
              onClick={onOpenRouterOS}
              onKeyDown={activateOnKey(onOpenRouterOS)}
            >
              <CloudServerOutlined aria-hidden />
              {t('pages.index.stripMikrotik')}
            </div>
          ) : (
            <div className="ov-kicker ov-kicker-icon">
              <CloudServerOutlined aria-hidden />
              {t('pages.index.stripMikrotik')}
            </div>
          )}
          <div className="ov-strip-split" style={{ flexWrap: 'wrap' }}>
            <div>
              <div className="ov-strip-sub">RouterOS</div>
              <div className="ov-strip-value ov-strip-value--compact">{routerModel}</div>
              <div className="ov-mono ov-ip-v6">
                {routerVersion
                  ? `v${routerVersion}`
                  : routerosStatus?.state === 'not_configured'
                    ? t('pages.index.routerosApiNotConfigured')
                    : '—'}
                {hasRouterosUptime ? ` · ${TimeFormatter.formatSecond(routerosUptime)}` : ''}
              </div>
            </div>
            <span className="ov-strip-split-sep" />
            <div>
              <div className="ov-strip-sub">{t('pages.index.managedNat')}</div>
              <div className="ov-nat-status-row">
                {!routerosConnected || !nat ? (
                  <span className="ov-strip-value ov-strip-value--compact">—</span>
                ) : nat.state === 'in_sync' ? (
                  <Tag color="success" style={{ marginInlineEnd: 0 }}>
                    {t('pages.index.natInSync')}
                  </Tag>
                ) : nat.state === 'drift' ? (
                  <Tooltip title={natDriftParts.join(' · ') || t('pages.index.natDrift')}>
                    <Tag color="warning" style={{ marginInlineEnd: 0 }}>
                      {t('pages.index.natDrift')}
                    </Tag>
                  </Tooltip>
                ) : nat.state === 'disabled' ? (
                  <Tag color="default" style={{ marginInlineEnd: 0 }}>
                    {t('pages.index.natDisabled')}
                  </Tag>
                ) : (
                  <Tag color="error" style={{ marginInlineEnd: 0 }}>
                    {t('pages.index.unavailable')}
                  </Tag>
                )}
              </div>
              {routerosConnected && nat && nat.enabled && (
                <div className="ov-mono ov-ip-v6">
                  {t('pages.index.natRulesCount', { count: nat.ruleCount })}
                  {natDriftParts.length > 0 ? ` · ${natDriftParts.join(' · ')}` : ''}
                </div>
              )}
            </div>
          </div>
        </div>

        {/* Column 2: Container */}
        <div className="ov-strip-cell">
          <div className="ov-kicker ov-kicker-icon">
            <ContainerOutlined aria-hidden />
            {t('pages.index.stripContainer')}
          </div>
          <div className="ov-strip-split" style={{ flexWrap: 'wrap' }}>
            <div>
              <div className="ov-strip-sub">{t('pages.index.panelUptime')}</div>
              <div className="ov-strip-value" dir="ltr" style={{ unicodeBidi: 'isolate' }}>
                {TimeFormatter.formatSecond(status.appStats.uptime)}
              </div>
              {!hasRouterosUptime && status.metricAvailable('uptime') && (
                <div className="ov-mono ov-ip-v6">
                  {status.resourceScope === 'container' ? 'CT' : 'OS'}:{' '}
                  {TimeFormatter.formatSecond(status.uptime)}
                </div>
              )}
            </div>
            {(status.network?.containerIP || status.network?.containerGateway) && (
              <>
                <span className="ov-strip-split-sep" />
                <div className={showIp ? '' : 'ip-hidden'}>
                  <div className="ov-strip-sub">{t('pages.index.containerNetwork')}</div>
                  <div className="ov-mono">{status.network.containerIP || '—'}</div>
                  {status.network.containerGateway && (
                    <div className="ov-mono ov-ip-v6">
                      {t('pages.index.gateway')}: {status.network.containerGateway}
                    </div>
                  )}
                </div>
              </>
            )}
          </div>
        </div>

        {/* Column 3: Network (Public IP + RouterOS WAN directly underneath) */}
        <div className="ov-strip-cell">
          <div className="ov-kicker ov-kicker-icon">
            <GlobalOutlined aria-hidden />
            {t('pages.index.stripNetwork')}
            <Tooltip title={t('pages.index.toggleIpVisibility')}>
              {showIp ? (
                <EyeOutlined
                  className="ip-toggle-icon"
                  role="button"
                  tabIndex={0}
                  aria-label={t('pages.index.toggleIpVisibility')}
                  onClick={onToggleIp}
                  onKeyDown={activateOnKey(onToggleIp)}
                />
              ) : (
                <EyeInvisibleOutlined
                  className="ip-toggle-icon"
                  role="button"
                  tabIndex={0}
                  aria-label={t('pages.index.toggleIpVisibility')}
                  onClick={onToggleIp}
                  onKeyDown={activateOnKey(onToggleIp)}
                />
              )}
            </Tooltip>
          </div>
          <div
            className={`ov-strip-split${showIp ? '' : ' ip-hidden'}`}
            style={{ flexDirection: 'column', alignItems: 'flex-start', gap: 10 }}
          >
            <div>
              <div className="ov-strip-sub">{t('pages.index.publicIp')}</div>
              <div className="ov-mono">{status.publicIP.ipv4}</div>
              {status.publicIP.ipv6 && status.publicIP.ipv6 !== 'N/A' && (
                <div className="ov-mono ov-ip-v6">{status.publicIP.ipv6}</div>
              )}
            </div>
            {(status.network?.routerWANGateway || status.network?.routerWANIface) && (
              <div>
                <div className="ov-strip-sub">{t('pages.index.routerosWan')}</div>
                <div className="ov-mono">
                  {status.network.routerWANGateway || status.network.routerWANIface}
                  {status.network.routerWANIface && status.network.routerWANGateway
                    ? ` · ${status.network.routerWANIface}`
                    : ''}
                </div>
              </div>
            )}
          </div>
        </div>
      </div>
    </Card>
  );
}
