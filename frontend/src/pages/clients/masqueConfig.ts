import type { HostEndpoint } from '@/lib/hosts/host-link';
import { formatInboundLabel } from '@/lib/inbounds/label';
import { preferPublicHost, resolveShareHost } from '@/lib/xray/inbound-link';
import type { ClientRecord, InboundOption } from '@/hooks/useClients';

export function isMasqueClient(client: ClientRecord | null | undefined): boolean {
  if (!client) return false;
  return !!(client.email && client.password);
}

export function findMasqueInbounds(
  client: ClientRecord | null | undefined,
  inboundsById: Record<number, InboundOption>,
): InboundOption[] {
  return (client?.inboundIds || [])
    .map((id) => inboundsById[id])
    .filter((ib): ib is InboundOption => ib?.protocol === 'masque');
}

export function buildMasqueClientConfig(
  client: ClientRecord,
  inbound: InboundOption | undefined,
  host = window.location.hostname,
  publicHost = '',
  hostEndpoint?: HostEndpoint,
): string {
  if (!isMasqueClient(client)) return '';

  const endpointHost =
    hostEndpoint?.dest ||
    resolveShareHost(inbound ?? {}, inbound?.nodeAddress ?? '', preferPublicHost(host, publicHost));
  const port = hostEndpoint?.port || inbound?.port || 8443;
  const inboundName = inbound ? formatInboundLabel(inbound.tag, inbound.remark) : '';
  const remark =
    [inboundName, hostEndpoint?.remark, client.email].filter(Boolean).join(' - ') ||
    'masque-client';

  const masqueServer = inbound?.masqueServer;
  const sni = hostEndpoint?.sni || masqueServer?.sni || endpointHost;
  const alpn = hostEndpoint?.alpn?.length
    ? hostEndpoint.alpn
    : Array.isArray(masqueServer?.alpn) && masqueServer.alpn.length > 0
      ? masqueServer.alpn
      : ['h3'];

  const masqueSettings: Record<string, unknown> = {
    user: client.email,
    pass: client.password,
  };
  if (masqueServer?.path) {
    masqueSettings.path = masqueServer.path;
  }

  const tlsSettings: Record<string, unknown> = {
    serverName: sni,
    alpn,
  };
  if (masqueServer?.fingerprint) {
    tlsSettings.fingerprint = masqueServer.fingerprint;
  }
  if (hostEndpoint?.allowInsecure) {
    tlsSettings.allowInsecure = true;
  }

  const config = {
    remarks: remark,
    log: { loglevel: 'warning' },
    inbounds: [
      {
        tag: 'socks',
        port: 10808,
        listen: '127.0.0.1',
        protocol: 'socks',
        sniffing: { enabled: true, destOverride: ['http', 'tls', 'quic'] },
        settings: { auth: 'noauth', udp: true },
      },
      {
        tag: 'http',
        port: 10809,
        listen: '127.0.0.1',
        protocol: 'http',
        sniffing: { enabled: true, destOverride: ['http', 'tls', 'quic'] },
      },
    ],
    outbounds: [
      {
        tag: 'proxy',
        protocol: 'masque',
        settings: {
          address: endpointHost,
          port,
        },
        streamSettings: {
          network: 'masque',
          security: 'tls',
          masqueSettings,
          tlsSettings,
        },
      },
      {
        tag: 'direct',
        protocol: 'freedom',
      },
      {
        tag: 'block',
        protocol: 'blackhole',
      },
    ],
  };

  return JSON.stringify(config, null, 2);
}
