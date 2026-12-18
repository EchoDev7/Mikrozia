import { RandomUtil, Wireguard } from '@/utils';
import { createDefaultInboundSettings } from '@/lib/xray/inbound-defaults';
import { generateAwgObfuscation } from '@/lib/xray/amneziawg-obfuscation';
import { createHysteriaTlsSettingsWithDefaultCert } from '@/lib/xray/inbound-tls-defaults';
import { Protocols } from '@/schemas/primitives';
import { HysteriaStreamSettingsSchema } from '@/schemas/protocols/stream/hysteria';
import { RealityStreamSettingsSchema } from '@/schemas/protocols/security/reality';
import { SniffingSchema } from '@/schemas/primitives/sniffing';
import { XHttpStreamSettingsSchema } from '@/schemas/protocols/stream/xhttp';
import type { InboundFormValues } from '@/schemas/forms/inbound-form';

export type SpeedPresetId =
  | 'reality-vision'
  | 'xhttp-xmux-reality'
  | 'xhttp-split-reality'
  | 'hysteria2-salamander'
  | 'amneziawg-mtu1280';

export interface SpeedPresetMeta {
  id: SpeedPresetId;
  badge: string;
  transportBadge: 'TCP' | 'UDP';
  needsRealityKeys: boolean;
  preferredPort: number;
}

export const SPEED_PRESETS: SpeedPresetMeta[] = [
  {
    id: 'reality-vision',
    badge: 'REALITY + Vision',
    transportBadge: 'TCP',
    needsRealityKeys: true,
    preferredPort: 443,
  },
  {
    id: 'xhttp-xmux-reality',
    badge: 'XHTTP + XMUX',
    transportBadge: 'TCP',
    needsRealityKeys: true,
    preferredPort: 8443,
  },
  {
    id: 'xhttp-split-reality',
    badge: 'XHTTP Split',
    transportBadge: 'TCP',
    needsRealityKeys: true,
    preferredPort: 2096,
  },
  {
    id: 'hysteria2-salamander',
    badge: 'Hysteria2 + Salamander',
    transportBadge: 'UDP',
    needsRealityKeys: false,
    preferredPort: 443,
  },
  {
    id: 'amneziawg-mtu1280',
    badge: 'AmneziaWG MTU 1280',
    transportBadge: 'UDP',
    needsRealityKeys: false,
    preferredPort: 2408,
  },
];

export interface BuildPresetOptions {
  presetId: SpeedPresetId;
  usedPorts: Set<number>;
  realityKeys?: { privateKey: string; publicKey: string } | null;
}

function pickAvailablePort(preferred: number, usedPorts: Set<number>): number {
  if (!usedPorts.has(preferred)) return preferred;
  for (let i = 0; i < 20; i++) {
    const candidate = RandomUtil.randomInteger(10000, 60000);
    if (!usedPorts.has(candidate)) return candidate;
  }
  return RandomUtil.randomInteger(10000, 60000);
}

/**
 * Builds a complete, Zod-valid partial InboundFormValues patch for one of the
 * 4 battle-tested Speed & Anti-DPI presets. Never auto-saves or mutates
 * RouterOS firewall/NAT rules — the admin always reviews before clicking Create.
 */
export function buildSpeedPresetPatch({
  presetId,
  usedPorts,
  realityKeys,
}: BuildPresetOptions): Partial<InboundFormValues> {
  const shortIds = RandomUtil.randomShortIds()
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean);
  const sniffingOn = SniffingSchema.parse({
    enabled: true,
    destOverride: ['http', 'tls', 'quic'],
    metadataOnly: false,
    routeOnly: false,
  });

  switch (presetId) {
    case 'reality-vision': {
      const settings = (createDefaultInboundSettings(Protocols.VLESS) ?? {}) as Record<
        string,
        unknown
      >;
      if (Array.isArray(settings.clients) && settings.clients.length > 0) {
        const first = settings.clients[0] as Record<string, unknown>;
        settings.clients = [{ ...first, flow: 'xtls-rprx-vision' }, ...settings.clients.slice(1)];
      }
      const reality = RealityStreamSettingsSchema.parse({
        target: 'www.microsoft.com:443',
        serverNames: ['www.microsoft.com'],
        privateKey: realityKeys?.privateKey ?? '',
        shortIds: shortIds.slice(0, 2),
        settings: {
          publicKey: realityKeys?.publicKey ?? '',
          fingerprint: 'chrome',
          spiderX: '/',
        },
      });
      return {
        remark: 'REALITY-Vision',
        protocol: Protocols.VLESS,
        port: pickAvailablePort(443, usedPorts),
        disableFlow: false,
        settings,
        streamSettings: {
          network: 'tcp',
          security: 'reality',
          realitySettings: reality,
          tcpSettings: { acceptProxyProtocol: false, header: { type: 'none' } },
        },
        sniffing: sniffingOn,
      } as Partial<InboundFormValues>;
    }

    case 'xhttp-xmux-reality': {
      const settings = (createDefaultInboundSettings(Protocols.VLESS) ?? {}) as Record<
        string,
        unknown
      >;
      const reality = RealityStreamSettingsSchema.parse({
        target: 'www.microsoft.com:443',
        serverNames: ['www.microsoft.com'],
        privateKey: realityKeys?.privateKey ?? '',
        shortIds: shortIds.slice(0, 2),
        settings: {
          publicKey: realityKeys?.publicKey ?? '',
          fingerprint: 'chrome',
          spiderX: '/',
        },
      });
      const xhttp = XHttpStreamSettingsSchema.parse({
        path: `/${RandomUtil.randomLowerAndNum(10)}`,
        mode: 'auto',
        xmux: {
          maxConcurrency: '16-32',
          cMaxReuseTimes: '64-128',
          hMaxRequestTimes: '600-900',
          hMaxReusableSecs: '1800-3000',
        },
      });
      return {
        remark: 'XHTTP-XMUX-REALITY',
        protocol: Protocols.VLESS,
        port: pickAvailablePort(8443, usedPorts),
        disableFlow: true,
        settings,
        streamSettings: {
          network: 'xhttp',
          security: 'reality',
          realitySettings: reality,
          xhttpSettings: xhttp,
        },
        sniffing: sniffingOn,
      } as Partial<InboundFormValues>;
    }

    case 'xhttp-split-reality': {
      const settings = (createDefaultInboundSettings(Protocols.VLESS) ?? {}) as Record<
        string,
        unknown
      >;
      const reality = RealityStreamSettingsSchema.parse({
        target: 'www.microsoft.com:443',
        serverNames: ['www.microsoft.com'],
        privateKey: realityKeys?.privateKey ?? '',
        shortIds: shortIds.slice(0, 2),
        settings: {
          publicKey: realityKeys?.publicKey ?? '',
          fingerprint: 'chrome',
          spiderX: '/',
        },
      });
      const xhttp = XHttpStreamSettingsSchema.parse({
        path: `/${RandomUtil.randomLowerAndNum(10)}`,
        mode: 'packet-up',
        xmux: {
          maxConcurrency: '8-16',
          cMaxReuseTimes: '32-64',
          hMaxRequestTimes: '600-900',
          hMaxReusableSecs: '1800-3000',
        },
      });
      return {
        remark: 'XHTTP-Split-REALITY',
        protocol: Protocols.VLESS,
        port: pickAvailablePort(2096, usedPorts),
        disableFlow: true,
        settings,
        streamSettings: {
          network: 'xhttp',
          security: 'reality',
          realitySettings: reality,
          xhttpSettings: xhttp,
        },
        sniffing: sniffingOn,
      } as Partial<InboundFormValues>;
    }

    case 'hysteria2-salamander': {
      const settings = (createDefaultInboundSettings(Protocols.HYSTERIA) ?? {}) as Record<
        string,
        unknown
      >;
      const tls = createHysteriaTlsSettingsWithDefaultCert();
      const salamanderPassword = RandomUtil.randomSeq(16);
      return {
        remark: 'Hysteria2-Salamander',
        protocol: Protocols.HYSTERIA,
        port: pickAvailablePort(443, usedPorts),
        disableFlow: false,
        settings,
        streamSettings: {
          network: 'hysteria',
          security: 'tls',
          tlsSettings: {
            ...tls,
            settings: {
              ...(tls.settings ?? {}),
              fingerprint: 'chrome',
            },
          },
          hysteriaSettings: HysteriaStreamSettingsSchema.parse({
            version: 2,
            udpIdleTimeout: 60,
          }),
          finalmask: {
            udp: [
              {
                type: 'salamander',
                settings: { password: salamanderPassword },
              },
            ],
          },
        },
        sniffing: sniffingOn,
      } as unknown as Partial<InboundFormValues>;
    }

    case 'amneziawg-mtu1280': {
      const settings = (createDefaultInboundSettings(Protocols.AMNEZIAWG) ?? {}) as Record<
        string,
        unknown
      >;
      const kp = Wireguard.generateKeypair();
      const obf = generateAwgObfuscation();
      const prevServer = (settings.server ?? {}) as Record<string, unknown>;
      settings.server = {
        ...prevServer,
        ...obf,
        privateKey: kp.privateKey,
        publicKey: kp.publicKey,
        mtu: 1280,
      };
      return {
        remark: 'AmneziaWG-MTU1280',
        protocol: Protocols.AMNEZIAWG,
        port: pickAvailablePort(2408, usedPorts),
        disableFlow: false,
        settings,
      } as Partial<InboundFormValues>;
    }
  }
}
