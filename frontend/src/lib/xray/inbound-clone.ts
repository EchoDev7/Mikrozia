import { RandomUtil, Wireguard } from '@/utils';
import { type AwgObfuscation, generateAwgObfuscation } from '@/lib/xray/amneziawg-obfuscation';
import { createDefaultProxyAccount } from '@/lib/xray/inbound-defaults';
import { coerceInboundJsonField, type DBInbound } from '@/models/dbinbound';
import { Protocols } from '@/schemas/primitives';

type JsonRecord = Record<string, unknown>;

function isRecord(value: unknown): value is JsonRecord {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

const isOn = (value: unknown) => Number(value) > 0;

function isCustomHeader(value: unknown, n: number): boolean {
  const header = String(value ?? '').replace(/\s/g, '');
  if (header === '') return false;
  const bounds = header.split('-');
  return bounds.length > 2 || !bounds.every((b) => /^\d+$/.test(b) && Number(b) === n);
}

const AWG_HEADERS = ['h1', 'h2', 'h3', 'h4'] as const;

function freshAmneziawgServer(server: JsonRecord): JsonRecord {
  const generated = generateAwgObfuscation();
  const fresh: JsonRecord = { ...server, ...Wireguard.generateKeypair() };
  const renew = (...fields: (keyof AwgObfuscation)[]) => {
    for (const field of fields) fresh[field] = generated[field];
  };
  if (isOn(server.jc)) renew('jc', 'jmin', 'jmax');
  if (isOn(server.s1)) renew('s1');
  if (isOn(server.s2)) renew('s2');
  if ((Number(fresh.s1) || 0) + 56 === Number(fresh.s2)) {
    fresh.s1 = server.s1;
    fresh.s2 = server.s2;
  }
  if (isOn(server.s3)) renew('s3');
  if (isOn(server.s4)) renew('s4');
  if (server.headerProtectionKey) renew('headerProtectionKey');
  AWG_HEADERS.forEach((h, i) => {
    if (isCustomHeader(server[h], i + 1)) renew(h);
  });
  return fresh;
}

function withFreshCredentials(protocol: string, settings: JsonRecord): JsonRecord {
  switch (protocol) {
    case Protocols.WIREGUARD: {
      const { publicKey: _publicKey, pubKey: _pubKey, ...rest } = settings;
      return { ...rest, secretKey: Wireguard.generateKeypair().privateKey };
    }
    case Protocols.AMNEZIAWG:
      if (!isRecord(settings.server)) return settings;
      return { ...settings, server: freshAmneziawgServer(settings.server) };
    case Protocols.SHADOWSOCKS: {
      const method = typeof settings.method === 'string' ? settings.method : undefined;
      return { ...settings, password: RandomUtil.randomShadowsocksPassword(method) };
    }
    case Protocols.HTTP:
    case Protocols.MIXED:
      if (!Array.isArray(settings.accounts)) return settings;
      return { ...settings, accounts: settings.accounts.map(() => createDefaultProxyAccount()) };
    default:
      return settings;
  }
}

function cloneStreamSettings(value: unknown): string {
  const stream = coerceInboundJsonField(value);
  const reality = stream.realitySettings;
  if (isRecord(reality) && Array.isArray(reality.shortIds)) {
    const freshShortIds = RandomUtil.randomShortIds()
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean);
    const realitySettings = { ...reality, shortIds: freshShortIds };
    return JSON.stringify({ ...stream, realitySettings });
  }
  return typeof value === 'string' ? value : JSON.stringify(value ?? {});
}

/*
 * Payload for POST /panel/api/inbounds/add reproducing `dbInbound` as a
 * staged copy: fresh port, empty client list (emails are unique panel-wide
 * and UUIDs must not repeat across nodes), fresh inbound-level secrets &
 * REALITY shortIds, disabled, no tag, cleared listen.
 */
export function buildClonePayload(dbInbound: DBInbound, port: number, nodeId: number | null) {
  const raw = { ...coerceInboundJsonField(dbInbound.settings), clients: [] };
  const clonedSettings = JSON.stringify(withFreshCredentials(dbInbound.protocol, raw));
  const streamSettingsString = cloneStreamSettings(dbInbound.streamSettings);
  const sniffingString =
    typeof dbInbound.sniffing === 'string'
      ? dbInbound.sniffing
      : JSON.stringify(dbInbound.sniffing ?? {});
  return {
    up: 0,
    down: 0,
    total: 0,
    remark: `${dbInbound.remark} (clone)`,
    enable: false,
    expiryTime: 0,
    listen: '',
    port,
    protocol: dbInbound.protocol,
    settings: clonedSettings,
    streamSettings: streamSettingsString,
    sniffing: sniffingString,
    shareAddrStrategy: dbInbound.shareAddrStrategy,
    shareAddr: dbInbound.shareAddr,
    ...(nodeId != null ? { nodeId } : {}),
  };
}

/*
 * Random clone port in the add-form's range, avoiding ports already bound on
 * the target node (client-side pre-check; the backend's node-scoped conflict
 * check stays the final arbiter). A few random tries cover the common sparse
 * case; a target so dense that those all miss falls back to a deterministic
 * scan so a free port is always found when one exists.
 */
export function pickClonePort(used: Set<number> | undefined): number {
  let port = RandomUtil.randomInteger(10000, 60000);
  if (!used) return port;
  for (let attempts = 0; attempts < 20 && used.has(port); attempts++) {
    port = RandomUtil.randomInteger(10000, 60000);
  }
  if (used.has(port)) {
    for (port = 10000; port <= 60000 && used.has(port); port++) {
      /* dense-range scan */
    }
    if (port > 60000) port = RandomUtil.randomInteger(10000, 60000);
  }
  return port;
}
