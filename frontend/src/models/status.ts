import { NumberFormatter } from '@/utils';
import type { StatusInput as ParsedStatusInput } from '@/schemas/status';
import type { ContainerMemory } from '@/generated/types';

export const USAGE_WARN_PERCENT = 80;
export const USAGE_CRIT_PERCENT = 90;
export const USAGE_WARN_COLOR = '#faad14';
export const USAGE_CRIT_COLOR = '#ff4d4f';

export class CurTotal {
  current: number;
  total: number;

  constructor(current: number, total: number) {
    this.current = current;
    this.total = total;
  }

  get percent(): number {
    if (this.total === 0) return 0;
    return NumberFormatter.toFixed((this.current / this.total) * 100, 2);
  }

  get color(): string {
    const p = this.percent;
    if (p < USAGE_WARN_PERCENT) return '#1677ff';
    if (p < USAGE_CRIT_PERCENT) return USAGE_WARN_COLOR;
    return USAGE_CRIT_COLOR;
  }
}

const XRAY_STATE_COLORS: Record<string, string> = {
  running: 'green',
  stop: 'orange',
  error: 'red',
};

export interface NetIO {
  up: number;
  down: number;
  peakUp?: number;
  peakDown?: number;
}

export interface NetTraffic {
  sent: number;
  recv: number;
}

export interface AllTimeTraffic {
  up: number;
  down: number;
}

export interface PublicIP {
  ipv4: string | number;
  ipv6: string | number;
}

export interface AppStats {
  threads: number;
  mem: number;
  uptime: number;
}

export interface XrayInfo {
  state: 'running' | 'stop' | 'error' | string;
  errorMsg: string;
  version: string;
  color: string;
}

export interface AmneziaWGInfo {
  configured: boolean;
  running: boolean;
}

export interface TlsCertInfo {
  configured: boolean;
  subject?: string;
  notAfter?: number;
  daysLeft?: number;
  expired?: boolean;
  port80Status?: 'open' | 'closed' | 'unknown';
  routerServiceConflict?: string;
}

export interface NetworkInfo {
  containerIP?: string;
  containerGateway?: string;
  routerWANGateway?: string;
  routerWANIface?: string;
}

interface StatusInput extends Pick<ParsedStatusInput, 'resourceScope' | 'unavailableMetrics'> {
  cpu?: number;
  cpuCores?: number;
  logicalPro?: number;
  cpuSpeedMhz?: number;
  disk?: { current?: number; total?: number; peak24h?: number };
  loads?: number[];
  mem?: { current?: number; total?: number };
  containerMem?: ContainerMemory | null;
  netIO?: NetIO;
  netTraffic?: NetTraffic;
  allTimeTraffic?: AllTimeTraffic;
  publicIP?: PublicIP;
  swap?: { current?: number; total?: number };
  tcpCount?: number;
  udpCount?: number;
  uptime?: number;
  appUptime?: number;
  appStats?: AppStats;
  xray?: Partial<XrayInfo>;
  amneziawg?: Partial<AmneziaWGInfo>;
  tlsCert?: TlsCertInfo | null;
  network?: NetworkInfo | null;
  serverTime?: number;
}

export class Status {
  resourceScope = '';
  unavailableMetrics: string[] = [];

  metricAvailable(metric: string): boolean {
    return !this.unavailableMetrics.includes(metric);
  }

  cpu: CurTotal = new CurTotal(0, 0);
  cpuCores = 0;
  logicalPro = 0;
  cpuSpeedMhz = 0;
  disk: CurTotal = new CurTotal(0, 0);
  diskPeak24h = 0;
  loads: number[] = [0, 0, 0];
  mem: CurTotal = new CurTotal(0, 0);
  containerMem: ContainerMemory | null = null;
  netIO: NetIO = { up: 0, down: 0, peakUp: 0, peakDown: 0 };
  netTraffic: NetTraffic = { sent: 0, recv: 0 };
  allTimeTraffic: AllTimeTraffic = { up: 0, down: 0 };
  publicIP: PublicIP = { ipv4: 0, ipv6: 0 };
  swap: CurTotal = new CurTotal(0, 0);
  tcpCount = 0;
  udpCount = 0;
  uptime = 0;
  appUptime = 0;
  appStats: AppStats = { threads: 0, mem: 0, uptime: 0 };
  xray: XrayInfo = { state: 'stop', errorMsg: '', version: '', color: '' };
  amneziawg: AmneziaWGInfo = { configured: false, running: false };
  tlsCert: TlsCertInfo | null = null;
  network: NetworkInfo | null = null;
  serverTime = 0;
  clockSkewSeconds = 0;

  constructor(data?: StatusInput | null) {
    if (data == null) return;

    this.resourceScope = data.resourceScope ?? '';
    this.unavailableMetrics = data.unavailableMetrics ?? [];
    this.cpu = new CurTotal(data.cpu ?? 0, 100);
    this.cpuCores = data.cpuCores ?? 0;
    this.logicalPro = data.logicalPro ?? 0;
    this.cpuSpeedMhz = data.cpuSpeedMhz ?? 0;
    this.disk = new CurTotal(data.disk?.current ?? 0, data.disk?.total ?? 0);
    this.diskPeak24h = data.disk?.peak24h ?? 0;
    this.loads = (data.loads || [0, 0, 0]).map((v) => NumberFormatter.toFixed(v, 2));
    this.mem = new CurTotal(data.mem?.current ?? 0, data.mem?.total ?? 0);
    this.containerMem = data.containerMem ?? null;
    this.netIO = data.netIO ?? this.netIO;
    this.netTraffic = data.netTraffic ?? this.netTraffic;
    this.allTimeTraffic = data.allTimeTraffic ?? this.allTimeTraffic;
    this.publicIP = data.publicIP ?? this.publicIP;
    this.swap = new CurTotal(data.swap?.current ?? 0, data.swap?.total ?? 0);
    this.tcpCount = data.tcpCount ?? 0;
    this.udpCount = data.udpCount ?? 0;
    this.uptime = data.uptime ?? 0;
    this.appUptime = data.appUptime ?? 0;
    this.appStats = data.appStats ?? this.appStats;
    this.xray = { ...this.xray, ...(data.xray || {}) };
    this.xray.color = XRAY_STATE_COLORS[this.xray.state] ?? 'gray';
    this.amneziawg = { ...this.amneziawg, ...(data.amneziawg || {}) };
    this.tlsCert = data.tlsCert ?? null;
    this.network = data.network ?? null;
    if (typeof data.serverTime === 'number' && data.serverTime > 0) {
      this.serverTime = data.serverTime;
      this.clockSkewSeconds = Math.abs(Math.floor(Date.now() / 1000) - data.serverTime);
    }
  }
}
