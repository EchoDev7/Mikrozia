import { describe, expect, it } from 'vitest';

import type { ClientRecord, InboundOption } from '@/hooks/useClients';
import {
  buildMasqueClientConfig,
  findMasqueInbounds,
  isMasqueClient,
} from '@/pages/clients/masqueConfig';

const sampleClient: ClientRecord = {
  id: 1,
  email: 'masque-user-1',
  uuid: '0a185d21-3c3f-4542-bc6b-1c0f2104cc4e',
  password: 'secret-masque-password',
  subId: 'sub123',
  enable: true,
  inboundIds: [1, 8],
};

const masqueInbound: InboundOption = {
  id: 8,
  remark: 'MASQUE-UDP-8443',
  tag: 'in-8443-udp',
  protocol: 'masque',
  port: 8443,
  masqueServer: {
    path: '/.well-known/masque/ip/*/*/',
    sni: 'app.parsiserver.com',
    alpn: ['h3'],
    fingerprint: 'chrome',
    mtu: 1280,
  },
};

describe('masqueConfig', () => {
  it('identifies MASQUE-capable clients and finds attached MASQUE inbounds', () => {
    expect(isMasqueClient(sampleClient)).toBe(true);
    expect(isMasqueClient({ ...sampleClient, password: '' })).toBe(false);

    const found = findMasqueInbounds(sampleClient, {
      1: { id: 1, protocol: 'vless', port: 443 },
      8: masqueInbound,
    });
    expect(found).toHaveLength(1);
    expect(found[0]?.id).toBe(8);
  });

  it('builds a valid Xray-core MASQUE client JSON config matching SubJsonService', () => {
    const raw = buildMasqueClientConfig(
      sampleClient,
      masqueInbound,
      'app.parsiserver.com',
      'app.parsiserver.com',
    );
    const parsed = JSON.parse(raw) as {
      remarks: string;
      outbounds: Array<{
        tag: string;
        protocol: string;
        settings?: { address?: string; port?: number };
        streamSettings?: {
          network?: string;
          security?: string;
          masqueSettings?: { user?: string; pass?: string; path?: string };
          tlsSettings?: { serverName?: string; alpn?: string[]; fingerprint?: string };
        };
      }>;
    };

    expect(parsed.remarks).toContain('MASQUE-UDP-8443');
    const proxy = parsed.outbounds[0];
    expect(proxy?.protocol).toBe('masque');
    expect(proxy?.settings).toEqual({ address: 'app.parsiserver.com', port: 8443 });
    expect(proxy?.streamSettings?.network).toBe('masque');
    expect(proxy?.streamSettings?.security).toBe('tls');
    expect(proxy?.streamSettings?.masqueSettings).toEqual({
      user: 'masque-user-1',
      pass: 'secret-masque-password',
      path: '/.well-known/masque/ip/*/*/',
    });
    expect(proxy?.streamSettings?.tlsSettings).toEqual({
      serverName: 'app.parsiserver.com',
      alpn: ['h3'],
      fingerprint: 'chrome',
    });
  });
});
