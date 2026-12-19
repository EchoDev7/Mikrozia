import { z } from 'zod';
import { ContainerMemorySchema } from '@/generated/zod';

export const CurTotalInputSchema = z.object({
  current: z.number().optional(),
  total: z.number().optional(),
  peak24h: z.number().optional(),
});

export const NetIOSchema = z.object({
  up: z.number(),
  down: z.number(),
  peakUp: z.number().optional(),
  peakDown: z.number().optional(),
});

export const NetTrafficSchema = z.object({
  sent: z.number(),
  recv: z.number(),
});

export const AllTimeTrafficSchema = z.object({
  up: z.number(),
  down: z.number(),
});

export const PublicIPSchema = z.object({
  ipv4: z.union([z.string(), z.number()]),
  ipv6: z.union([z.string(), z.number()]),
});

export const AppStatsSchema = z.object({
  threads: z.number(),
  mem: z.number(),
  uptime: z.number(),
});

export const XrayInfoSchema = z
  .object({
    state: z.string(),
    errorMsg: z.string(),
    version: z.string(),
    color: z.string(),
  })
  .partial();

export const AmneziaWGInfoSchema = z
  .object({
    configured: z.boolean(),
    running: z.boolean(),
  })
  .partial();

export const TlsCertInfoSchema = z.object({
  configured: z.boolean(),
  subject: z.string().optional(),
  notAfter: z.number().optional(),
  daysLeft: z.number().optional(),
  expired: z.boolean().optional(),
  port80Status: z.enum(['open', 'closed', 'unknown']).optional(),
  routerServiceConflict: z.string().optional(),
});

export const NetworkInfoSchema = z.object({
  containerIP: z.string().optional(),
  containerGateway: z.string().optional(),
  routerWANGateway: z.string().optional(),
  routerWANIface: z.string().optional(),
});

export const StatusSchema = z.object({
  resourceScope: z.string().optional(),
  unavailableMetrics: z.array(z.string()).optional(),
  cpu: z.number().optional(),
  cpuCores: z.number().optional(),
  logicalPro: z.number().optional(),
  cpuSpeedMhz: z.number().optional(),
  disk: CurTotalInputSchema.optional(),
  loads: z.array(z.number()).optional(),
  mem: CurTotalInputSchema.optional(),
  containerMem: ContainerMemorySchema.nullable().optional(),
  netIO: NetIOSchema.optional(),
  netTraffic: NetTrafficSchema.optional(),
  allTimeTraffic: AllTimeTrafficSchema.optional(),
  publicIP: PublicIPSchema.optional(),
  swap: CurTotalInputSchema.optional(),
  tcpCount: z.number().optional(),
  udpCount: z.number().optional(),
  uptime: z.number().optional(),
  appUptime: z.number().optional(),
  appStats: AppStatsSchema.optional(),
  xray: XrayInfoSchema.optional(),
  amneziawg: AmneziaWGInfoSchema.optional(),
  tlsCert: TlsCertInfoSchema.nullable().optional(),
  network: NetworkInfoSchema.nullable().optional(),
  serverTime: z.number().optional(),
});

export type StatusInput = z.infer<typeof StatusSchema>;
