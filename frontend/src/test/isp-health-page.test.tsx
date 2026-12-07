import { cleanup, fireEvent, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import IspHealthPage, { type IspHealthMatrixResponse } from '@/pages/insight/IspHealthPage';
import { HttpUtil } from '@/utils';
import { renderWithProviders } from './test-utils';

vi.mock('@/layouts/AppSidebar', () => ({
  default: () => <nav data-testid="app-sidebar" />,
}));

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const SAMPLE_MATRIX: IspHealthMatrixResponse = {
  summary: {
    hours: 24,
    totalIsps: 1,
    totalPaths: 2,
    healthyPaths: 1,
    degradedPaths: 0,
    blockedPaths: 1,
    insufficientPaths: 0,
    xrayActive: true,
    conntrackActive: true,
    multiNodeActive: true,
    lastCollectedAt: 1796670000,
  },
  columns: [
    {
      key: '0:1:vless:443',
      nodeId: 0,
      nodeName: 'Local',
      inboundId: 1,
      tag: 'inbound-443',
      remark: 'REALITY-Vision-443',
      protocol: 'vless',
      transport: 'tcp',
      security: 'reality',
      port: 443,
      sni: 'aws.amazon.com',
      netProto: 'tcp',
    },
    {
      key: '1:7:hysteria:443',
      nodeId: 1,
      nodeName: 'se-stockholm-1',
      inboundId: 7,
      tag: 'inbound-se-hy2',
      remark: 'SE-Hysteria2-UDP-443',
      protocol: 'hysteria',
      transport: 'udp',
      security: 'tls',
      port: 443,
      sni: 'soon.parsiserver.com',
      netProto: 'udp',
    },
  ],
  rows: [
    {
      key: '197207:MCI (Hamrah-e Aval)',
      asn: 197207,
      ispName: 'MCI (Hamrah-e Aval)',
      ispLabelFa: 'همراه اول (MCI)',
      country: 'IR',
      lineType: 'mobile',
      totalSamples: 35,
      bestColumnKey: '0:1:vless:443',
      bestScore: 96,
      cells: {
        '0:1:vless:443': {
          score: 96,
          confidence: 100,
          status: 'healthy',
          passRate: 95,
          unrepliedRate: 0,
          earlyDropRate: 5,
          samples: 20,
          healthySamples: 19,
          unrepliedSamples: 0,
          earlyDropSamples: 1,
          switchAwayCount: 0,
          uniqueUsers: 4,
          bytesTotal: 1048576,
          avgRttMs: 170,
          sourceMask: 3,
        },
        '1:7:hysteria:443': {
          score: 24,
          confidence: 100,
          status: 'blocked',
          passRate: 13.3,
          unrepliedRate: 80,
          earlyDropRate: 6.7,
          samples: 15,
          healthySamples: 2,
          unrepliedSamples: 12,
          earlyDropSamples: 1,
          switchAwayCount: 5,
          uniqueUsers: 2,
          bytesTotal: 4096,
          avgRttMs: 0,
          sourceMask: 6,
        },
      },
    },
  ],
};

describe('IspHealthPage', () => {
  it('renders the ISP × Inbound heatmap matrix and opens cell detail modal with alternative suggestion', async () => {
    vi.spyOn(HttpUtil, 'get').mockResolvedValue({
      success: true,
      msg: '',
      obj: SAMPLE_MATRIX,
    });

    renderWithProviders(<IspHealthPage />);

    expect(await screen.findByText('MCI (Hamrah-e Aval)')).toBeDefined();
    expect(screen.getByTestId('app-sidebar')).toBeDefined();
    expect(screen.getByText('REALITY-Vision-443')).toBeDefined();
    expect(screen.getByText('SE-Hysteria2-UDP-443')).toBeDefined();
    expect(screen.getByText('★ 96%')).toBeDefined();
    expect(screen.getByText('24%')).toBeDefined();

    // Click the degraded/blocked UDP cell to inspect Conntrack breakdown + better alternative
    fireEvent.click(screen.getByText('24%'));
    expect(await screen.findByText(/better alternative for this isp/i)).toBeDefined();
    expect(screen.getByText(/80% \(12\)/)).toBeDefined();
  });

  it('switches to Smart Config Blueprints and Probing Radar & Alerts tabs cleanly', async () => {
    vi.spyOn(HttpUtil, 'get').mockImplementation(async (url: string) => {
      if (url.includes('/blueprints')) {
        return {
          success: true,
          msg: '',
          obj: {
            hours: 24,
            blueprints: [
              {
                id: 'global',
                scope: 'global',
                asn: 0,
                ispName: 'All Observed ISPs',
                ispLabelFa: 'همه اپراتورها',
                expectedScore: 96,
                confidence: 100,
                totalSamples: 35,
                spec: {
                  nodeId: 0,
                  nodeName: 'Local',
                  sourceInboundId: 1,
                  remark: 'Stable-VLESS-443',
                  protocol: 'vless',
                  port: 443,
                  netProto: 'tcp',
                  transport: 'tcp',
                  security: 'reality',
                  flow: 'xtls-rprx-vision',
                  sni: 'aws.amazon.com',
                  fingerprint: 'chrome',
                },
                reasonsEn: ['Highest empirical score: 96/100'],
                reasonsFa: ['بالاترین امتیاز واقعی'],
                warningsEn: ['Avoid UDP 8444'],
                warningsFa: [],
              },
            ],
            dimensions: {
              protocols: [
                { value: 'VLESS', avgScore: 96, samples: 20, passRate: 95, unrepliedRate: 0 },
              ],
              ports: [
                { value: '443/TCP', avgScore: 96, samples: 20, passRate: 95, unrepliedRate: 0 },
              ],
              transports: [
                { value: 'TCP', avgScore: 96, samples: 20, passRate: 95, unrepliedRate: 0 },
              ],
              securities: [
                {
                  value: 'REALITY (aws.amazon.com)',
                  avgScore: 96,
                  samples: 20,
                  passRate: 95,
                  unrepliedRate: 0,
                },
              ],
              nodes: [
                { value: 'Local', avgScore: 96, samples: 20, passRate: 95, unrepliedRate: 0 },
              ],
            },
          },
        };
      }
      if (url.includes('/alerts')) {
        return {
          success: true,
          msg: '',
          obj: {
            hours: 6,
            alerts: [
              {
                id: 'outage:197207',
                kind: 'isp_outage',
                severity: 'critical',
                asn: 197207,
                ispName: 'MCI (Hamrah-e Aval)',
                ispLabelFa: 'همراه اول (MCI)',
                nodeName: '',
                inboundRemark: '',
                score: 0,
                titleEn: 'ISP-wide outage detected for MCI across 2 nodes',
                titleFa: 'اختلال سراسری همراه اول',
                detailEn: 'All monitored paths degraded simultaneously.',
                detailFa: 'همه مسیرها افت کرده‌اند.',
              },
            ],
            probing: [
              {
                key: '0:hysteria:8444',
                nodeId: 0,
                nodeName: 'Local',
                inboundId: 2,
                remark: 'Hysteria2-8444',
                protocol: 'hysteria',
                port: 8444,
                netProto: 'udp',
                score: 75,
                riskLevel: 'high',
                recentSamples: 20,
                unrepliedBurst: 15,
                earlyDropBurst: 4,
                unrepliedRate: 75,
                earlyDropRate: 20,
                baselineFailRate: 5,
                affectedIsps: 2,
                actionEn: 'Rotate SNI or port.',
                actionFa: 'پورت را عوض کنید.',
              },
            ],
          },
        };
      }
      return { success: true, msg: '', obj: SAMPLE_MATRIX };
    });

    renderWithProviders(<IspHealthPage />);

    // Tab 2: Smart Config Blueprints
    fireEvent.click(await screen.findByText('Smart Config Blueprints'));
    expect(await screen.findByText('Universal Best Stable Config')).toBeDefined();
    expect(screen.getByText('Create Inbound from Blueprint')).toBeDefined();

    // Tab 3: Probing Radar & Alerts
    fireEvent.click(screen.getByText('Probing Radar & Alerts'));
    expect(await screen.findByText(/ISP-wide outage detected for MCI/i)).toBeDefined();
    expect(screen.getByText('Hysteria2-8444')).toBeDefined();
  });
});
