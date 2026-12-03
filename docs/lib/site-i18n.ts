import type { Locale } from './i18n';

// UI strings for the marketing chrome (landing page hero/features/footer + the
// shared navbar labels). The docs *pages* are translated as MDX under
// content/docs/{locale}; this covers the React-rendered home page and nav that
// can't live in MDX. English is the source; fa falls back to en.
export interface SiteMessages {
  heroBadge: string;
  heroTitle: string;
  tagline: string;
  getStarted: string;
  installGuide: string;
  viewOnGitHub: string;
  previewLabel: string;
  documentation: string;
  donate: string;
  docs: string;
  starSingular: string;
  stars: string;
  forkSingular: string;
  forks: string;
  latest: string;
  pillars: { title: string; description: string }[];
  featuresHeading: string;
  featuresSubtitle: string;
  // Order matches the icon list in components/home/features.tsx.
  features: { title: string; description: string }[];
  // Footer license line: `{app} — {before}<a>GPL-3.0</a>{after}` (spacing baked in).
  licenseBefore: string;
  licenseAfter: string;
}

const en: SiteMessages = {
  heroBadge: 'MikroTik RouterOS 7.25+ Container • Immutable OCI',
  heroTitle: 'Control Panel for Xray-core & AmneziaWG on RouterOS',
  tagline:
    'Native dashboard metrics, Managed RouterOS NAT, pre-flight diagnostics, built-in ACME, HWID limits, and MCP automation — engineered exclusively for MikroTik RouterOS Container.',
  getStarted: 'Open Documentation',
  installGuide: 'Install on RouterOS',
  viewOnGitHub: 'View on GitHub',
  previewLabel: 'Mikrozia Dashboard — Native RouterOS Container Telemetry',
  documentation: 'Documentation',
  donate: 'Donate',
  docs: 'Docs',
  starSingular: 'star',
  stars: 'stars',
  forkSingular: 'fork',
  forks: 'forks',
  latest: 'latest',
  pillars: [
    {
      title: 'Immutable OCI Image',
      description:
        'Panel, Xray-core, and sidecars live inside a signed container image. Update cleanly while /etc/x-ui and /root/cert stay untouched.',
    },
    {
      title: 'Managed RouterOS NAT & Diagnostics',
      description:
        'Optional API sync manages only mikrozia:managed: dst-nat rules, backed by pre-flight checks for disk, Conntrack, VETH, and port conflicts.',
    },
    {
      title: 'Built-in ACME, MCP & Multi-Node',
      description:
        'Issue Cloudflare DNS-01 or HTTP-01 TLS certificates inside the panel, manage nodes over mTLS, and automate operations via MCP or REST API.',
    },
  ],
  featuresHeading: 'Everything you need on MikroTik RouterOS',
  featuresSubtitle:
    'A modern, purpose-built control panel for Xray-core, AmneziaWG, and MTProto — designed for reliability on CHR and RouterBOARD hardware.',
  features: [
    {
      title: 'Every modern protocol',
      description:
        'VLESS (with post-quantum ML-KEM-768), XHTTP, REALITY, Trojan, VMess, Shadowsocks 2022, Hysteria2, TUIC v5, userspace AmneziaWG, and MTProto.',
    },
    {
      title: 'REALITY & Anti-DPI transports',
      description:
        'First-class VLESS + REALITY with x25519 keys, Auto-Failover, target scanner, XHTTP XMUX, and XTLS-Vision.',
    },
    {
      title: 'Clients, Groups & HWID limits',
      description:
        'Traffic quotas, expiry timers, lifetime usage history, client groups, and hardware device (HWID) limits with Happ & Incy.',
    },
    {
      title: 'Multi-node, mTLS & CDN Hosts',
      description:
        'Coordinate multiple Mikrozia nodes over mTLS or API tokens, bridge traffic via Outbound tags, and publish Cloudflare CDN endpoints.',
    },
    {
      title: 'Telegram, Discord & MCP AI',
      description:
        'Real-time EventBus alerts, scheduled DB backups, client self-service in Telegram, Discord gateway commands, and built-in MCP server.',
    },
    {
      title: 'SQLite / PostgreSQL & REST API',
      description:
        'Zero-config SQLite with WAL-safe dumps or external PostgreSQL 15–18, one-click image updates, and scoped Bearer API tokens.',
    },
  ],
  licenseBefore: 'released under the ',
  licenseAfter: ' license.',
};

const fa: SiteMessages = {
  heroBadge: 'کانتینر MikroTik RouterOS 7.25+ • ایمیج تغییرناپذیر OCI',
  heroTitle: 'پنل مدیریت Xray-core و AmneziaWG روی MikroTik RouterOS',
  tagline:
    'پایش بومی منابع روتر، NAT خودکار میکروتیک، عیب‌یابی پیش از پرواز، گواهی‌ساز داخلی ACME، محدودیت HWID و سرور هوش مصنوعی MCP — مهندسی‌شده اختصاصی برای RouterOS Container.',
  getStarted: 'ورود به مستندات',
  installGuide: 'نصب از صفر روی میکروتیک',
  viewOnGitHub: 'مشاهده در GitHub',
  previewLabel: 'داشبورد Mikrozia — پایش بومی کانتینر در RouterOS',
  documentation: 'مستندات',
  donate: 'حمایت مالی',
  docs: 'مستندات',
  starSingular: 'ستاره',
  stars: 'ستاره',
  forkSingular: 'فورک',
  forks: 'فورک',
  latest: 'آخرین نسخه',
  pillars: [
    {
      title: 'ایمیج تغییرناپذیر OCI',
      description:
        'پنل، هسته Xray و سرویس‌های جانبی در ایمیج ثابت قرار دارند؛ با تعویض نسخه، مانت‌های /etc/x-ui و /root/cert کاملاً دست‌نخورده می‌مانند.',
    },
    {
      title: 'NAT خودکار و عیب‌یابی میکروتیک',
      description:
        'همگام‌سازی اختیاری فقط برای رول‌های mikrozia:managed: به‌همراه بررسی خودکار دیسک، Conntrack، اینترفیس VETH و تداخل پورت‌ها.',
    },
    {
      title: 'ACME داخلی، MCP و چندنودی',
      description:
        'صدور و تمدید گواهی Cloudflare DNS-01 داخل پنل، اتصال امن چند سرور با mTLS و اتوماسیون هوشمند با MCP و REST API.',
    },
  ],
  featuresHeading: 'هر آنچه برای مدیریت پروکسی روی میکروتیک لازم دارید',
  featuresSubtitle:
    'پنل کنترل سریع و دقیق برای Xray-core، AmneziaWG و MTProto — بهینه‌شده برای پایداری روی CHR و روتربوردهای ARM.',
  features: [
    {
      title: 'پشتیبانی کامل از پروتکل‌ها',
      description:
        'VLESS (با رمزنگاری پسا-کوانتومی ML-KEM-768)، XHTTP، REALITY، Trojan، VMess، Shadowsocks 2022، Hysteria2، TUIC v5، AmneziaWG و MTProto.',
    },
    {
      title: 'REALITY و ترنسپورت‌های ضد فیلترینگ',
      description:
        'پشتیبانی کامل از VLESS + REALITY با کلید x25519، Auto-Failover، اسکنر تارگت، XHTTP XMUX و XTLS-Vision.',
    },
    {
      title: 'کلاینت‌ها، گروه‌ها و محدودیت HWID',
      description:
        'سهمیه حجم و زمان، تاریخچه مصرف، گروه‌بندی، و کنترل تعداد دستگاه (HWID) همراه با اپلیکیشن‌های Happ و Incy.',
    },
    {
      title: 'چندنودی، mTLS و هاست‌های CDN',
      description:
        'مدیریت متمرکز چند سرور با mTLS یا توکن API، پل زدن با Outbound Tag و ارائه لینک‌های پشت Cloudflare CDN.',
    },
    {
      title: 'ربات تلگرام، دیسکورد و هوش مصنوعی MCP',
      description:
        'هشدارهای لحظه‌ای EventBus، بکاپ خودکار دیتابیس، پنل سلف‌سرویس مشتری در تلگرام، دستورات دیسکورد و سرور داخلی MCP.',
    },
    {
      title: 'SQLite / PostgreSQL و REST API',
      description:
        'دیتابیس پیش‌فرض SQLite یا PostgreSQL خارجی ۱۵ تا ۱۸، آپدیت یک‌کلیکه بدون SSH و توکن‌های امن Bearer API.',
    },
  ],
  licenseBefore: 'تحت مجوز ',
  licenseAfter: ' منتشر شده است.',
};

const messages: Record<Locale, SiteMessages> = { en, fa };

export function getSiteMessages(lang: string): SiteMessages {
  return messages[lang as Locale] ?? en;
}
