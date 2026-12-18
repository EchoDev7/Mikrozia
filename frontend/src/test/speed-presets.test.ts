import { describe, expect, it } from 'vitest';

import { buildSpeedPresetPatch, SPEED_PRESETS } from '@/pages/inbounds/form/speedPresets';
import { Protocols } from '@/schemas/primitives';

describe('buildSpeedPresetPatch', () => {
  it('builds REALITY + Vision + Chrome uTLS preset and avoids port collision', () => {
    const patch = buildSpeedPresetPatch({
      presetId: 'reality-vision',
      usedPorts: new Set([443]),
      realityKeys: { privateKey: 'priv-key', publicKey: 'pub-key' },
    });

    expect(patch.protocol).toBe(Protocols.VLESS);
    expect(patch.port).not.toBe(443);
    expect(patch.disableFlow).toBe(false);
    const stream = patch.streamSettings as {
      network?: string;
      security?: string;
      realitySettings?: {
        privateKey?: string;
        shortIds?: string[];
        settings?: { publicKey?: string; fingerprint?: string };
      };
    };
    expect(stream.network).toBe('tcp');
    expect(stream.security).toBe('reality');
    expect(stream.realitySettings?.privateKey).toBe('priv-key');
    expect(stream.realitySettings?.shortIds?.length).toBe(2);
    expect(stream.realitySettings?.settings?.publicKey).toBe('pub-key');
    expect(stream.realitySettings?.settings?.fingerprint).toBe('chrome');
  });

  it('builds XHTTP + XMUX + REALITY preset with xmux tuning', () => {
    const patch = buildSpeedPresetPatch({
      presetId: 'xhttp-xmux-reality',
      usedPorts: new Set(),
      realityKeys: { privateKey: 'p1', publicKey: 'p2' },
    });

    expect(patch.protocol).toBe(Protocols.VLESS);
    expect(patch.port).toBe(8443);
    expect(patch.disableFlow).toBe(true);
    const stream = patch.streamSettings as {
      network?: string;
      security?: string;
      xhttpSettings?: { mode?: string; xmux?: { maxConcurrency?: string } };
    };
    expect(stream.network).toBe('xhttp');
    expect(stream.security).toBe('reality');
    expect(stream.xhttpSettings?.mode).toBe('auto');
    expect(stream.xhttpSettings?.xmux?.maxConcurrency).toBe('16-32');
  });

  it('builds Hysteria2 + Salamander preset with UDP finalmask', () => {
    const patch = buildSpeedPresetPatch({
      presetId: 'hysteria2-salamander',
      usedPorts: new Set(),
    });

    expect(patch.protocol).toBe(Protocols.HYSTERIA);
    expect(patch.port).toBe(443);
    const stream = patch.streamSettings as {
      network?: string;
      security?: string;
      finalmask?: { udp?: { type?: string; settings?: { password?: string } }[] };
    };
    expect(stream.network).toBe('hysteria');
    expect(stream.security).toBe('tls');
    expect(stream.finalmask?.udp?.[0]?.type).toBe('salamander');
    expect((stream.finalmask?.udp?.[0]?.settings?.password ?? '').length).toBeGreaterThanOrEqual(8);
  });

  it('builds AmneziaWG MTU 1280 preset with Curve25519 keys and obfuscation', () => {
    const patch = buildSpeedPresetPatch({
      presetId: 'amneziawg-mtu1280',
      usedPorts: new Set(),
    });

    expect(patch.protocol).toBe(Protocols.AMNEZIAWG);
    expect(patch.port).toBe(2408);
    const settings = patch.settings as {
      server?: { mtu?: number; privateKey?: string; publicKey?: string; jc?: number };
    };
    expect(settings.server?.mtu).toBe(1280);
    expect((settings.server?.privateKey ?? '').length).toBeGreaterThan(10);
    expect((settings.server?.publicKey ?? '').length).toBeGreaterThan(10);
    expect(typeof settings.server?.jc).toBe('number');
  });

  it('builds XHTTP Asymmetric Split (packet-up) + REALITY preset', () => {
    const patch = buildSpeedPresetPatch({
      presetId: 'xhttp-split-reality',
      usedPorts: new Set(),
      realityKeys: { privateKey: 'p1', publicKey: 'p2' },
    });
    expect(patch.protocol).toBe(Protocols.VLESS);
    expect(patch.port).toBe(2096);
    const stream = patch.streamSettings as {
      network?: string;
      xhttpSettings?: { mode?: string; xmux?: { maxConcurrency?: string } };
    };
    expect(stream.network).toBe('xhttp');
    expect(stream.xhttpSettings?.mode).toBe('packet-up');
    expect(stream.xhttpSettings?.xmux?.maxConcurrency).toBe('8-16');
  });

  it('exposes all 5 expected presets', () => {
    expect(SPEED_PRESETS.map((p) => p.id)).toEqual([
      'reality-vision',
      'xhttp-xmux-reality',
      'xhttp-split-reality',
      'hysteria2-salamander',
      'amneziawg-mtu1280',
    ]);
  });
});
