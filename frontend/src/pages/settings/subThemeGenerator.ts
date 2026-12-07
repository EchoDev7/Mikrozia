export type BuilderStyle = 'aurora-bento' | 'swiss-minimal' | 'cyber-obsidian' | 'compact-mobile';
export type ClientOS = 'android' | 'ios' | 'windows' | 'macos';

export interface RecommendedApp {
  id: string;
  os: ClientOS;
  name: string;
  badge?: string;
  downloadUrl: string;
  importUrlTemplate: string;
  enabled: boolean;
}

export interface BuilderConfig {
  style: BuilderStyle;
  accent: string;
  dir: 'rtl' | 'ltr';
  calendar: 'jalali' | 'gregorian';
  brandName: string;
  brandTagline: string;
  logoUrl: string;
  logoEmoji: string;
  renewalLabel: string;
  renewalUrl: string;
  telegramChannelUrl: string;
  instagramUrl: string;
  websiteUrl: string;
  customContactLabel: string;
  customContactUrl: string;
  customAnnounce: string;
  customGuideText: string;
  footerText: string;
  showAccountInfo: boolean;
  showOnlineStatus: boolean;
  showTrafficGauge: boolean;
  showExpiry: boolean;
  showFormatLinks: boolean;
  showQrCode: boolean;
  showAnnounce: boolean;
  showApps: boolean;
  showConfigList: boolean;
  showConnectionGuide: boolean;
  showSupportButton: boolean;
  apps: RecommendedApp[];
}

export const ACCENT_COLORS = [
  '#6366f1',
  '#10b981',
  '#0ea5e9',
  '#8b5cf6',
  '#f59e0b',
  '#ec4899',
] as const;

export const LOGO_EMOJIS = ['🛡️', '⚡', '🚀', '🌐', '💎', '🔥'] as const;

export const DEFAULT_RECOMMENDED_APPS: RecommendedApp[] = [
  // Android
  {
    id: 'android-happ',
    os: 'android',
    name: 'Happ',
    badge: 'Recommended',
    downloadUrl: 'https://play.google.com/store/apps/details?id=com.happproxy',
    importUrlTemplate: 'happ://add/{{SUB_URL}}',
    enabled: true,
  },
  {
    id: 'android-v2rayng',
    os: 'android',
    name: 'v2rayNG',
    downloadUrl: 'https://github.com/2dust/v2rayNG/releases/latest',
    importUrlTemplate: 'v2rayng://install-config?url={{SUB_URL}}',
    enabled: true,
  },
  {
    id: 'android-hiddify',
    os: 'android',
    name: 'Hiddify',
    downloadUrl: 'https://github.com/hiddify/hiddify-app/releases/latest',
    importUrlTemplate: 'hiddify://import/{{SUB_URL}}',
    enabled: true,
  },
  {
    id: 'android-karing',
    os: 'android',
    name: 'Karing',
    downloadUrl: 'https://github.com/KaringX/karing/releases/latest',
    importUrlTemplate: 'karing://install-config?url={{SUB_URL}}&name={{TITLE}}',
    enabled: true,
  },
  {
    id: 'android-v2box',
    os: 'android',
    name: 'V2Box',
    downloadUrl: 'https://play.google.com/store/apps/details?id=dev.hexasoftware.v2box',
    importUrlTemplate: 'v2box://install-sub?url={{SUB_URL}}&name={{TITLE}}',
    enabled: false,
  },
  {
    id: 'android-incy',
    os: 'android',
    name: 'Incy',
    downloadUrl: 'https://incy.app',
    importUrlTemplate: 'incy://add/{{SUB_URL}}',
    enabled: false,
  },
  {
    id: 'android-flclash',
    os: 'android',
    name: 'FLClash (Mihomo)',
    downloadUrl: 'https://github.com/chen08209/FlClash/releases/latest',
    importUrlTemplate: 'clash://install-config?url={{CLASH_URL}}',
    enabled: false,
  },
  // iOS
  {
    id: 'ios-happ',
    os: 'ios',
    name: 'Happ',
    badge: 'Recommended',
    downloadUrl: 'https://apps.apple.com/app/happ-proxy-utility/id6504287215',
    importUrlTemplate: 'happ://add/{{SUB_URL}}',
    enabled: true,
  },
  {
    id: 'ios-streisand',
    os: 'ios',
    name: 'Streisand',
    downloadUrl: 'https://apps.apple.com/app/streisand/id6450534064',
    importUrlTemplate: 'streisand://import/{{SUB_URL}}',
    enabled: true,
  },
  {
    id: 'ios-v2box',
    os: 'ios',
    name: 'V2Box',
    downloadUrl: 'https://apps.apple.com/app/v2box-v2ray-client/id6446814690',
    importUrlTemplate: 'v2box://install-sub?url={{SUB_URL}}&name={{TITLE}}',
    enabled: true,
  },
  {
    id: 'ios-karing',
    os: 'ios',
    name: 'Karing',
    downloadUrl: 'https://apps.apple.com/app/karing/id6472431552',
    importUrlTemplate: 'karing://install-config?url={{SUB_URL}}&name={{TITLE}}',
    enabled: true,
  },
  {
    id: 'ios-hiddify',
    os: 'ios',
    name: 'Hiddify',
    downloadUrl: 'https://apps.apple.com/app/hiddify-proxy-vpn/id6596777532',
    importUrlTemplate: 'hiddify://import/{{SUB_URL}}',
    enabled: false,
  },
  {
    id: 'ios-incy',
    os: 'ios',
    name: 'Incy',
    downloadUrl: 'https://incy.app',
    importUrlTemplate: 'incy://add/{{SUB_URL}}',
    enabled: false,
  },
  {
    id: 'ios-shadowrocket',
    os: 'ios',
    name: 'Shadowrocket',
    downloadUrl: 'https://apps.apple.com/app/shadowrocket/id932747118',
    importUrlTemplate: 'shadowrocket://add/sub://{{SUB_URL_B64}}',
    enabled: false,
  },
  {
    id: 'ios-stash',
    os: 'ios',
    name: 'Stash (Clash)',
    downloadUrl: 'https://apps.apple.com/app/stash-rule-based-proxy/id1596063349',
    importUrlTemplate: 'stash://install-config?url={{CLASH_URL}}',
    enabled: false,
  },
  // Windows
  {
    id: 'win-happ',
    os: 'windows',
    name: 'Happ Desktop',
    badge: 'Recommended',
    downloadUrl: 'https://github.com/Happ-proxy/happ-desktop/releases/latest',
    importUrlTemplate: 'happ://add/{{SUB_URL}}',
    enabled: true,
  },
  {
    id: 'win-hiddify',
    os: 'windows',
    name: 'Hiddify',
    downloadUrl: 'https://github.com/hiddify/hiddify-app/releases/latest',
    importUrlTemplate: 'hiddify://import/{{SUB_URL}}',
    enabled: true,
  },
  {
    id: 'win-v2rayn',
    os: 'windows',
    name: 'v2rayN',
    downloadUrl: 'https://github.com/2dust/v2rayN/releases/latest',
    importUrlTemplate: 'v2rayng://install-config?url={{SUB_URL}}',
    enabled: true,
  },
  {
    id: 'win-karing',
    os: 'windows',
    name: 'Karing',
    downloadUrl: 'https://github.com/KaringX/karing/releases/latest',
    importUrlTemplate: 'karing://install-config?url={{SUB_URL}}&name={{TITLE}}',
    enabled: true,
  },
  {
    id: 'win-incy',
    os: 'windows',
    name: 'Incy',
    downloadUrl: 'https://incy.app',
    importUrlTemplate: 'incy://add/{{SUB_URL}}',
    enabled: false,
  },
  {
    id: 'win-flclash',
    os: 'windows',
    name: 'FLClash (Mihomo)',
    downloadUrl: 'https://github.com/chen08209/FlClash/releases/latest',
    importUrlTemplate: 'clash://install-config?url={{CLASH_URL}}',
    enabled: false,
  },
  {
    id: 'win-clash',
    os: 'windows',
    name: 'Clash Verge Rev',
    downloadUrl: 'https://github.com/clash-verge-rev/clash-verge-rev/releases/latest',
    importUrlTemplate: 'clash://install-config?url={{CLASH_URL}}',
    enabled: false,
  },
  // macOS
  {
    id: 'mac-happ',
    os: 'macos',
    name: 'Happ',
    badge: 'Recommended',
    downloadUrl: 'https://apps.apple.com/app/happ-proxy-utility/id6504287215',
    importUrlTemplate: 'happ://add/{{SUB_URL}}',
    enabled: true,
  },
  {
    id: 'mac-hiddify',
    os: 'macos',
    name: 'Hiddify',
    downloadUrl: 'https://github.com/hiddify/hiddify-app/releases/latest',
    importUrlTemplate: 'hiddify://import/{{SUB_URL}}',
    enabled: true,
  },
  {
    id: 'mac-streisand',
    os: 'macos',
    name: 'Streisand',
    downloadUrl: 'https://apps.apple.com/app/streisand/id6450534064',
    importUrlTemplate: 'streisand://import/{{SUB_URL}}',
    enabled: true,
  },
  {
    id: 'mac-karing',
    os: 'macos',
    name: 'Karing',
    downloadUrl: 'https://github.com/KaringX/karing/releases/latest',
    importUrlTemplate: 'karing://install-config?url={{SUB_URL}}&name={{TITLE}}',
    enabled: true,
  },
  {
    id: 'mac-v2box',
    os: 'macos',
    name: 'V2Box',
    downloadUrl: 'https://apps.apple.com/app/v2box-v2ray-client/id6446814690',
    importUrlTemplate: 'v2box://install-sub?url={{SUB_URL}}&name={{TITLE}}',
    enabled: false,
  },
  {
    id: 'mac-incy',
    os: 'macos',
    name: 'Incy',
    downloadUrl: 'https://incy.app',
    importUrlTemplate: 'incy://add/{{SUB_URL}}',
    enabled: false,
  },
  {
    id: 'mac-flclash',
    os: 'macos',
    name: 'FLClash (Mihomo)',
    downloadUrl: 'https://github.com/chen08209/FlClash/releases/latest',
    importUrlTemplate: 'clash://install-config?url={{CLASH_URL}}',
    enabled: false,
  },
  {
    id: 'mac-clash',
    os: 'macos',
    name: 'Clash Verge Rev',
    downloadUrl: 'https://github.com/clash-verge-rev/clash-verge-rev/releases/latest',
    importUrlTemplate: 'clash://install-config?url={{CLASH_URL}}',
    enabled: false,
  },
];

function cloneDefaultApps(): RecommendedApp[] {
  return DEFAULT_RECOMMENDED_APPS.map((a) => ({ ...a }));
}

export const BUILDER_PRESETS: Record<string, { name: string; config: BuilderConfig }> = {
  'aurora-bento': {
    name: 'aurora-bento',
    config: {
      style: 'aurora-bento',
      accent: '#6366f1',
      dir: 'rtl',
      calendar: 'jalali',
      brandName: 'سرویس اختصاصی شما',
      brandTagline: 'اتصال پایدار، پرسرعت و امن روی میکروتیک',
      logoUrl: '',
      logoEmoji: '🛡️',
      renewalLabel: 'تمدید یا خرید اشتراک جدید',
      renewalUrl: 'https://t.me/your_sales_bot',
      telegramChannelUrl: 'https://t.me/your_channel',
      instagramUrl: '',
      websiteUrl: '',
      customContactLabel: '',
      customContactUrl: '',
      customAnnounce: '',
      customGuideText: '',
      footerText: '© برند شما — تمامی حقوق محفوظ است',
      showAccountInfo: true,
      showOnlineStatus: true,
      showTrafficGauge: true,
      showExpiry: true,
      showFormatLinks: true,
      showQrCode: true,
      showAnnounce: true,
      showApps: true,
      showConfigList: true,
      showConnectionGuide: true,
      showSupportButton: true,
      apps: cloneDefaultApps(),
    },
  },
  'swiss-minimal': {
    name: 'swiss-minimal',
    config: {
      style: 'swiss-minimal',
      accent: '#10b981',
      dir: 'ltr',
      calendar: 'gregorian',
      brandName: 'Your VPN Brand',
      brandTagline: 'Fast, Private & Reliable Global Access',
      logoUrl: '',
      logoEmoji: '🌐',
      renewalLabel: 'Renew or Upgrade Plan',
      renewalUrl: 'https://t.me/your_sales_bot',
      telegramChannelUrl: 'https://t.me/your_channel',
      instagramUrl: '',
      websiteUrl: 'https://example.com',
      customContactLabel: '',
      customContactUrl: '',
      customAnnounce: '',
      customGuideText: '',
      footerText: '© Your Brand. All rights reserved.',
      showAccountInfo: true,
      showOnlineStatus: true,
      showTrafficGauge: true,
      showExpiry: true,
      showFormatLinks: true,
      showQrCode: true,
      showAnnounce: true,
      showApps: true,
      showConfigList: true,
      showConnectionGuide: true,
      showSupportButton: true,
      apps: cloneDefaultApps(),
    },
  },
  'cyber-obsidian': {
    name: 'cyber-obsidian',
    config: {
      style: 'cyber-obsidian',
      accent: '#0ea5e9',
      dir: 'rtl',
      calendar: 'jalali',
      brandName: 'سرویس گیمینگ و پرسرعت',
      brandTagline: 'پینگ پایین · تانل هوشمند · پشتیبانی ۲۴ ساعته',
      logoUrl: '',
      logoEmoji: '⚡',
      renewalLabel: 'خرید و تمدید آنی از ربات',
      renewalUrl: 'https://t.me/your_sales_bot',
      telegramChannelUrl: 'https://t.me/your_channel',
      instagramUrl: '',
      websiteUrl: '',
      customContactLabel: '',
      customContactUrl: '',
      customAnnounce: '',
      customGuideText: '',
      footerText: 'قدرت‌گرفته از زیرساخت اختصاصی برند شما',
      showAccountInfo: true,
      showOnlineStatus: true,
      showTrafficGauge: true,
      showExpiry: true,
      showFormatLinks: true,
      showQrCode: true,
      showAnnounce: true,
      showApps: true,
      showConfigList: true,
      showConnectionGuide: true,
      showSupportButton: true,
      apps: cloneDefaultApps(),
    },
  },
  'compact-mobile': {
    name: 'compact-mobile',
    config: {
      style: 'compact-mobile',
      accent: '#8b5cf6',
      dir: 'rtl',
      calendar: 'jalali',
      brandName: 'پنل کاربری سریع',
      brandTagline: 'بهینه برای موبایل و مینی‌اپ تلگرام',
      logoUrl: '',
      logoEmoji: '🚀',
      renewalLabel: 'تمدید سریع اشتراک',
      renewalUrl: 'https://t.me/your_sales_bot',
      telegramChannelUrl: 'https://t.me/your_channel',
      instagramUrl: '',
      websiteUrl: '',
      customContactLabel: '',
      customContactUrl: '',
      customAnnounce: '',
      customGuideText: '',
      footerText: '© برند شما',
      showAccountInfo: true,
      showOnlineStatus: true,
      showTrafficGauge: true,
      showExpiry: true,
      showFormatLinks: false,
      showQrCode: true,
      showAnnounce: true,
      showApps: true,
      showConfigList: false,
      showConnectionGuide: true,
      showSupportButton: true,
      apps: cloneDefaultApps(),
    },
  },
};

const CONFIG_MARKER_RE = /<!--\s*MIKROZIA_THEME_CONFIG:([A-Za-z0-9+/=]+)\s*-->/;

function encodeConfigComment(cfg: BuilderConfig): string {
  const json = JSON.stringify(cfg);
  const bytes = new TextEncoder().encode(json);
  let binary = '';
  for (const b of bytes) binary += String.fromCharCode(b);
  return `<!-- MIKROZIA_THEME_CONFIG:${btoa(binary)} -->`;
}

export function extractBuilderConfigFromHtml(html: string): BuilderConfig | null {
  const m = CONFIG_MARKER_RE.exec(html);
  if (!m?.[1]) return null;
  try {
    const binary = atob(m[1]);
    const bytes = Uint8Array.from(binary, (c) => c.charCodeAt(0));
    const parsed = JSON.parse(new TextDecoder().decode(bytes)) as Partial<BuilderConfig>;
    if (!parsed || typeof parsed !== 'object') return null;
    const base = BUILDER_PRESETS['aurora-bento'].config;
    return {
      ...base,
      ...parsed,
      apps: Array.isArray(parsed.apps) && parsed.apps.length > 0 ? parsed.apps : cloneDefaultApps(),
    };
  } catch {
    return null;
  }
}

function escapeHtml(str: string): string {
  return str
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;')
    .replaceAll('{{', '&#123;&#123;')
    .replaceAll('}}', '&#125;&#125;');
}

/**
 * Normalizes and validates user-entered external URLs:
 * - Accepts https://, http://, tg://, mailto:
 * - Converts @handle to https://t.me/handle
 * - Auto-prepends https:// for bare domains/paths (e.g. example.com, ble.ir/id)
 * - Strictly blocks javascript:, data:, vbscript:, file:
 */
export function safeHref(url: string): string {
  const trimmed = url.trim();
  if (!trimmed) return '';
  if (/^(javascript|data|vbscript|file):/i.test(trimmed)) return '';
  if (/^(https?:\/\/|tg:\/\/|mailto:)/i.test(trimmed)) return escapeHtml(trimmed);
  if (/^@[A-Za-z0-9_]{3,}$/.test(trimmed)) {
    return escapeHtml(`https://t.me/${trimmed.slice(1)}`);
  }
  // Bare domain or domain/path (e.g. parsiserver.com, www.site.ir/panel, ble.ir/support)
  if (/^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+([:/?#].*)?$/.test(trimmed)) {
    return escapeHtml(`https://${trimmed}`);
  }
  return '';
}

/**
 * Validates logo image sources: allows https/http URLs and self-contained base64 image data URIs.
 */
function safeImgSrc(url: string): string {
  const trimmed = url.trim();
  if (!trimmed) return '';
  if (/^data:image\/(png|jpeg|jpg|webp|gif|svg\+xml);base64,[A-Za-z0-9+/=]+$/i.test(trimmed)) {
    return escapeHtml(trimmed);
  }
  return safeHref(trimmed);
}

/**
 * Compact, self-contained ISO/IEC 18004 QR Code (EC Level L, Byte mode, Versions 1..6)
 * rendered as inline SVG — zero external CDN dependency.
 */
const QR_ENCODER_JS = `
function renderQrSvg(text, px){
  var bytes=[];
  for(var i=0;i<text.length;i++){
    var c=text.charCodeAt(i);
    if(c<128)bytes.push(c);
    else if(c<2048){bytes.push(192|(c>>6),128|(c&63));}
    else{bytes.push(224|(c>>12),128|((c>>6)&63),128|(c&63));}
  }
  var caps=[0,17,32,53,78,106,134];
  var dc=[0,19,34,55,80,108,136];
  var ec=[0,7,10,15,20,26,36];
  var blocks=[0,1,1,1,1,1,2];
  var ver=1;
  while(ver<=6&&bytes.length>caps[ver])ver++;
  if(ver>6)return '';
  var size=ver*4+17;
  var bits=[];
  function pushBits(val,len){for(var b=len-1;b>=0;b--)bits.push((val>>b)&1);}
  pushBits(4,4);pushBits(bytes.length,8);
  for(var i=0;i<bytes.length;i++)pushBits(bytes[i],8);
  var totalDataBits=dc[ver]*8;
  for(var i=0;i<4&&bits.length<totalDataBits;i++)bits.push(0);
  while(bits.length%8!==0)bits.push(0);
  var pads=[236,17],pi=0;
  while(bits.length<totalDataBits){pushBits(pads[pi%2],8);pi++;}
  var data=[];
  for(var i=0;i<bits.length;i+=8){
    var v=0;for(var b=0;b<8;b++)v=(v<<1)|bits[i+b];data.push(v);
  }
  var exp=new Array(512),log=new Array(256),x=1;
  for(var i=0;i<255;i++){exp[i]=x;log[x]=i;x<<=1;if(x&256)x^=285;}
  for(var i=255;i<512;i++)exp[i]=exp[i-255];
  function gfMul(a,b){return a&&b?exp[log[a]+log[b]]:0;}
  function rsGen(deg){
    var p=[1];
    for(var i=0;i<deg;i++){
      var np=new Array(p.length+1).fill(0);
      for(var j=0;j<p.length;j++){np[j]^=p[j];np[j+1]^=gfMul(p[j],exp[i]);}
      p=np;
    }
    return p;
  }
  function rsRem(msg,deg){
    var gen=rsGen(deg),res=msg.concat(new Array(deg).fill(0));
    for(var i=0;i<msg.length;i++){
      var f=res[i];if(!f)continue;
      for(var j=0;j<gen.length;j++)res[i+j]^=gfMul(gen[j],f);
    }
    return res.slice(msg.length);
  }
  var nb=blocks[ver],ecPer=ec[ver]/nb,dcPer=dc[ver]/nb;
  var dBlocks=[],eBlocks=[];
  for(var b=0;b<nb;b++){
    var slice=data.slice(b*dcPer,(b+1)*dcPer);
    dBlocks.push(slice);eBlocks.push(rsRem(slice,ecPer));
  }
  var code=[];
  for(var i=0;i<dcPer;i++)for(var b=0;b<nb;b++)code.push(dBlocks[b][i]);
  for(var i=0;i<ecPer;i++)for(var b=0;b<nb;b++)code.push(eBlocks[b][i]);
  var m=[],fn=[];
  for(var r=0;r<size;r++){m.push(new Array(size).fill(0));fn.push(new Array(size).fill(false));}
  function setFn(r,c,v){if(r>=0&&r<size&&c>=0&&c<size){m[r][c]=v?1:0;fn[r][c]=true;}}
  function finder(r0,c0){
    for(var r=-1;r<=7;r++)for(var c=-1;c<=7;c++){
      var d=Math.max(Math.abs(r-3),Math.abs(c-3));
      setFn(r0+r,c0+c,r>=0&&r<=6&&c>=0&&c<=6&&(d!==2));
    }
  }
  finder(0,0);finder(0,size-7);finder(size-7,0);
  for(var i=8;i<size-8;i++){setFn(6,i,i%2===0);setFn(i,6,i%2===0);}
  var alignPos=[[],[],[6,18],[6,22],[6,26],[6,30],[6,34]][ver];
  if(alignPos.length){
    var ar=alignPos[1],ac=alignPos[1];
    for(var r=-2;r<=2;r++)for(var c=-2;c<=2;c++)setFn(ar+r,ac+c,Math.max(Math.abs(r),Math.abs(c))!==1);
  }
  setFn(size-8,8,true);
  for(var i=0;i<9;i++){if(i!==6){fn[8][i]=true;fn[i][8]=true;}}
  for(var i=0;i<8;i++){fn[8][size-1-i]=true;fn[size-1-i][8]=true;}
  var bitIdx=0,up=true;
  for(var col=size-1;col>0;col-=2){
    if(col===6)col--;
    for(var step=0;step<size;step++){
      var row=up?size-1-step:step;
      for(var k=0;k<2;k++){
        var cc=col-k;
        if(!fn[row][cc]){
          var byteIdx=bitIdx>>3,bitOff=7-(bitIdx&7);
          var bit=byteIdx<code.length?((code[byteIdx]>>bitOff)&1):0;
          if(((row+cc)%2)===0)bit^=1;
          m[row][cc]=bit;bitIdx++;
        }
      }
    }
    up=!up;
  }
  var fmt=0x77c4;
  for(var i=0;i<=5;i++)m[8][i]=(fmt>>(14-i))&1;
  m[8][7]=(fmt>>8)&1;m[8][8]=(fmt>>7)&1;m[7][8]=(fmt>>6)&1;
  for(var i=9;i<15;i++)m[14-i][8]=(fmt>>(14-i))&1;
  for(var i=0;i<8;i++)m[8][size-1-i]=(fmt>>i)&1;
  for(var i=0;i<7;i++)m[size-7+i][8]=(fmt>>(14-i))&1;
  var d='';
  for(var r=0;r<size;r++)for(var c=0;c<size;c++)if(m[r][c])d+='M'+(c+2)+','+(r+2)+'h1v1h-1z';
  var vb=size+4,sz=px||180;
  return '<svg viewBox="0 0 '+vb+' '+vb+'" width="'+sz+'" height="'+sz+'" style="background:#fff;border-radius:12px;display:block;margin:0 auto;"><path fill="#0f172a" d="'+d+'"/></svg>';
}
`;

export function getDefaultGuideTips(isFa: boolean): string[] {
  return isFa
    ? [
        'تنظیم ساعت گوشی یا سیستم روی حالت خودکار (Automatic Date & Time) برای اتصال پایدار الزامی است.',
        'پس از هر بار تغییر یا اضافه شدن سرور جدید، داخل برنامه VPN دکمه «به‌روزرسانی اشتراک» (Update Subscription) را بزنید.',
        'اگر روی اینترنت همراه متصل نشدید، یک‌بار حالت پرواز (Airplane Mode) را روشن و خاموش کنید یا سرور دیگری انتخاب نمایید.',
      ]
    : [
        'Keep your device clock set to Automatic Date & Time (required for VLESS / VMess handshakes).',
        'Tap "Update Subscription" inside your VPN app periodically to receive the latest nodes.',
        'If a node feels slow, switch to another server in your app or toggle Airplane Mode once.',
      ];
}

export function buildSubThemeHtml(cfg: BuilderConfig): string {
  const isFa = cfg.dir === 'rtl';
  const accent = /^#[0-9a-fA-F]{6}$/.test(cfg.accent) ? cfg.accent : '#6366f1';
  const isLight = cfg.style === 'swiss-minimal';
  const isCyber = cfg.style === 'cyber-obsidian';
  const isCompact = cfg.style === 'compact-mobile';

  const palette = isLight
    ? {
        bodyBg: '#f8fafc',
        cardBg: '#ffffff',
        cardBorder: '#e2e8f0',
        cardHighlight: 'inset 0 1px 0 rgba(255,255,255,0.9)',
        cardShadow: '0 8px 28px -12px rgba(15, 23, 42, 0.10)',
        text: '#0f172a',
        muted: '#475569',
        subtle: '#f1f5f9',
        ringTrack: '#e2e8f0',
      }
    : isCyber
      ? {
          bodyBg:
            `radial-gradient(circle at 20% 0%, ${accent}33 0%, transparent 45%), ` +
            `radial-gradient(circle at 80% 100%, #ec489922 0%, transparent 45%), #050816`,
          cardBg: 'rgba(10, 15, 34, 0.86)',
          cardBorder: `${accent}55`,
          cardHighlight: `inset 0 1px 0 ${accent}66`,
          cardShadow: `0 12px 36px -14px ${accent}44`,
          text: '#f8fafc',
          muted: '#94a3b8',
          subtle: 'rgba(255, 255, 255, 0.05)',
          ringTrack: 'rgba(255, 255, 255, 0.10)',
        }
      : isCompact
        ? {
            bodyBg: `linear-gradient(180deg, ${accent}26 0%, #0b1120 38%, #090d16 100%)`,
            cardBg: 'rgba(17, 24, 39, 0.82)',
            cardBorder: 'rgba(255, 255, 255, 0.11)',
            cardHighlight: 'inset 0 1px 0 rgba(255, 255, 255, 0.12)',
            cardShadow: '0 10px 30px -12px rgba(0, 0, 0, 0.5)',
            text: '#f8fafc',
            muted: '#94a3b8',
            subtle: 'rgba(255, 255, 255, 0.06)',
            ringTrack: 'rgba(255, 255, 255, 0.11)',
          }
        : {
            bodyBg:
              `radial-gradient(ellipse 80% 50% at 50% -10%, ${accent}44 0%, transparent 60%), ` +
              `radial-gradient(ellipse 60% 40% at 90% 90%, #10b98126 0%, transparent 55%), #0b1020`,
            cardBg: 'rgba(255, 255, 255, 0.055)',
            cardBorder: 'rgba(255, 255, 255, 0.12)',
            cardHighlight: 'inset 0 1px 0 rgba(255, 255, 255, 0.14)',
            cardShadow: '0 14px 38px -16px rgba(0, 0, 0, 0.55)',
            text: '#f8fafc',
            muted: '#94a3b8',
            subtle: 'rgba(255, 255, 255, 0.06)',
            ringTrack: 'rgba(255, 255, 255, 0.10)',
          };

  const labels = isFa
    ? {
        active: 'اشتراک فعال',
        disabled: 'غیرفعال',
        online: 'آنلاین',
        offline: 'آفلاین',
        account: 'شناسه حساب',
        lastSeen: 'آخرین اتصال',
        justNow: 'هم‌اکنون',
        minAgo: 'دقیقه پیش',
        hrAgo: 'ساعت پیش',
        dayAgo: 'روز پیش',
        neverConnected: 'هنوز متصل نشده',
        autoUpdate: 'به‌روزرسانی خودکار',
        everyHours: 'ساعت',
        used: 'مصرف‌شده',
        remained: 'باقیمانده',
        total: 'حجم کل',
        download: 'دانلود',
        upload: 'آپلود',
        expiry: 'تاریخ انقضا',
        unlimited: 'نامحدود',
        daysLeft: 'روز باقی‌مانده',
        expired: 'منقضی شده',
        copySub: 'کپی لینک اشتراک',
        copyClash: 'لینک Clash',
        copyJson: 'لینک JSON (شامل MASQUE)',
        copied: 'کپی شد ✓',
        qrBtn: 'نمایش QR Code',
        qrHint: 'با دوربین گوشی یا داخل اپ VPN اسکن کنید',
        appsTitle: '۱. نصب برنامه و ۲. بارگذاری خودکار کانفیگ',
        appsSub:
          'ابتدا سیستم‌عامل خود را انتخاب کنید، برنامه پیشنهادی را نصب کرده و روی «بارگذاری کانفیگ» بزنید.',
        installApp: 'نصب برنامه',
        importConfig: 'بارگذاری کانفیگ',
        recommended: 'پیشنهادی',
        configsTitle: 'لیست سرورها و کانفیگ‌های تکی',
        configsSub: 'در صورت نیاز می‌توانید هر سرور را جداگانه کپی کنید.',
        copy: 'کپی',
        guideTitle: 'راهنمای اتصال سریع و رفع مشکل',
        guideTips: getDefaultGuideTips(true),
        contactTitle: 'پشتیبانی و راه‌های ارتباطی',
        support: 'پشتیبانی',
        channel: 'کانال تلگرام',
        instagram: 'اینستاگرام',
        website: 'وب‌سایت',
        customContactFallback: 'ارتباط با ما',
        osAndroid: 'اندروید',
        osIos: 'آیفون (iOS)',
        osWindows: 'ویندوز',
        osMacos: 'مک (macOS)',
      }
    : {
        active: 'Active',
        disabled: 'Disabled',
        online: 'Online',
        offline: 'Offline',
        account: 'Account ID',
        lastSeen: 'Last seen',
        justNow: 'Just now',
        minAgo: 'm ago',
        hrAgo: 'h ago',
        dayAgo: 'd ago',
        neverConnected: 'Not connected yet',
        autoUpdate: 'Auto-refresh',
        everyHours: 'h',
        used: 'Used',
        remained: 'Remaining',
        total: 'Total',
        download: 'Download',
        upload: 'Upload',
        expiry: 'Expires',
        unlimited: 'Unlimited',
        daysLeft: 'days left',
        expired: 'Expired',
        copySub: 'Copy Subscription Link',
        copyClash: 'Clash Link',
        copyJson: 'Xray JSON (incl. MASQUE)',
        copied: 'Copied ✓',
        qrBtn: 'Show QR Code',
        qrHint: 'Scan inside your VPN app to import automatically',
        appsTitle: '1. Install App & 2. Import Configs',
        appsSub: 'Pick your operating system, install an app below, then tap "Import Configs".',
        installApp: 'Download App',
        importConfig: 'Import Configs',
        recommended: 'Recommended',
        configsTitle: 'Individual Server Configs',
        configsSub: 'Copy any individual node link below if needed.',
        copy: 'Copy',
        guideTitle: 'Quick Connection & Troubleshooting Tips',
        guideTips: getDefaultGuideTips(false),
        contactTitle: 'Support & Contact',
        support: 'Contact Support',
        channel: 'Telegram Channel',
        instagram: 'Instagram',
        website: 'Website',
        customContactFallback: 'Contact Us',
        osAndroid: 'Android',
        osIos: 'iOS',
        osWindows: 'Windows',
        osMacos: 'macOS',
      };

  const brandName = escapeHtml(
    cfg.brandName.trim() || (isFa ? 'اشتراک اختصاصی' : 'VPN Subscription'),
  );
  const brandTagline = escapeHtml(cfg.brandTagline.trim());
  const logoSrc = safeImgSrc(cfg.logoUrl);
  const logoEmoji = escapeHtml(cfg.logoEmoji || '🛡️');
  const renewalUrl = safeHref(cfg.renewalUrl);
  const renewalLabel = escapeHtml(
    cfg.renewalLabel.trim() || (isFa ? 'تمدید اشتراک' : 'Renew Plan'),
  );
  const channelUrl = safeHref(cfg.telegramChannelUrl);
  const instagramUrl = safeHref(cfg.instagramUrl);
  const websiteUrl = safeHref(cfg.websiteUrl);
  const customContactUrl = safeHref(cfg.customContactUrl);
  const customContactLabel = escapeHtml(
    cfg.customContactLabel.trim() || labels.customContactFallback,
  );
  const customAnnounceHtml = cfg.customAnnounce.trim()
    ? escapeHtml(cfg.customAnnounce.trim()).replaceAll('\n', '<br />')
    : '';
  const customGuideLines = cfg.customGuideText
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter(Boolean);
  const resolvedGuideTips =
    customGuideLines.length > 0
      ? customGuideLines.map((line) => escapeHtml(line))
      : labels.guideTips;
  const footerText = escapeHtml(cfg.footerText.trim());

  const enabledApps = cfg.apps.filter((a) => a.enabled);
  const osOrder: ClientOS[] = ['android', 'ios', 'windows', 'macos'];
  const osLabels: Record<ClientOS, string> = {
    android: labels.osAndroid,
    ios: labels.osIos,
    windows: labels.osWindows,
    macos: labels.osMacos,
  };
  const activeOsTabs = osOrder.filter((os) => enabledApps.some((a) => a.os === os));

  const appsTabsHtml = activeOsTabs
    .map(
      (os, idx) =>
        `<button type="button" class="os-tab${idx === 0 ? ' active' : ''}" data-os="${os}">${osLabels[os]}</button>`,
    )
    .join('');

  const appsPanelsHtml = activeOsTabs
    .map((os, idx) => {
      const list = enabledApps.filter((a) => a.os === os);
      const cards = list
        .map((app) => {
          const dl = safeHref(app.downloadUrl);
          const impAttr = escapeHtml(app.importUrlTemplate.trim());
          const badgeHtml = app.badge
            ? `<span class="rec-pill">${escapeHtml(isFa && app.badge === 'Recommended' ? labels.recommended : app.badge)}</span>`
            : '';
          return `
        <div class="app-card">
          <div class="app-head">
            <span class="app-name">${escapeHtml(app.name)}</span>
            ${badgeHtml}
          </div>
          <div class="app-actions">
            ${dl ? `<a class="btn ghost sm" href="${dl}" target="_blank" rel="noopener noreferrer">${labels.installApp}</a>` : ''}
            ${impAttr ? `<a class="btn accent sm import-link" href="#" data-import="${impAttr}">${labels.importConfig}</a>` : ''}
          </div>
        </div>`;
        })
        .join('');
      return `<div class="os-panel${idx === 0 ? ' active' : ''}" data-os-panel="${os}">${cards}</div>`;
    })
    .join('');

  const hasStaticContact = Boolean(channelUrl || instagramUrl || websiteUrl || customContactUrl);
  const contactButtonsHtml = [
    cfg.showSupportButton
      ? `{{ if .subSupportUrl }}<a class="btn sm" href="{{ .subSupportUrl }}" target="_blank" rel="noopener noreferrer">${labels.support}</a>{{ end }}`
      : '',
    customContactUrl
      ? `<a class="btn accent sm" href="${customContactUrl}" target="_blank" rel="noopener noreferrer">${customContactLabel}</a>`
      : '',
    websiteUrl
      ? `<a class="btn sm" href="${websiteUrl}" target="_blank" rel="noopener noreferrer">${labels.website}</a>`
      : '',
    channelUrl
      ? `<a class="btn sm" href="${channelUrl}" target="_blank" rel="noopener noreferrer">${labels.channel}</a>`
      : '',
    instagramUrl
      ? `<a class="btn sm" href="${instagramUrl}" target="_blank" rel="noopener noreferrer">${labels.instagram}</a>`
      : '',
  ]
    .filter(Boolean)
    .join('\n      ');

  const contactCardHtml = hasStaticContact
    ? `<section class="card contact-card">
      <div class="sec-head"><div class="sec-title">${labels.contactTitle}</div></div>
      <div class="social-row">
      ${contactButtonsHtml}
      </div>
    </section>`
    : cfg.showSupportButton
      ? `{{ if .subSupportUrl }}<section class="card contact-card">
      <div class="sec-head"><div class="sec-title">${labels.contactTitle}</div></div>
      <div class="social-row">
        <a class="btn sm" href="{{ .subSupportUrl }}" target="_blank" rel="noopener noreferrer">${labels.support}</a>
      </div>
    </section>{{ end }}`
      : '';

  const maxWrap = isCompact ? '440px' : '680px';
  const heroGridCols = isCompact ? '1fr' : '1.15fr 0.85fr';

  return `${encodeConfigComment(cfg)}
<!DOCTYPE html>
<html lang="${isFa ? 'fa' : 'en'}" dir="${cfg.dir}">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>${cfg.brandName.trim() ? brandName : `{{ if .subTitle }}{{ .subTitle }}{{ else }}${brandName}{{ end }}`}</title>
  <style>
    :root { color-scheme: ${isLight ? 'light' : 'dark'}; }
    *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      font-family: "Vazirmatn", "IRANSansX", ui-sans-serif, system-ui, -apple-system, "Segoe UI", Tahoma, sans-serif;
      min-height: 100vh;
      background: ${palette.bodyBg};
      color: ${palette.text};
      padding: 20px 14px 44px;
      line-height: 1.6;
      -webkit-font-smoothing: antialiased;
    }
    .wrap { max-width: ${maxWrap}; margin: 0 auto; display: flex; flex-direction: column; gap: 14px; }
    .card {
      background: ${palette.cardBg};
      border: 1px solid ${palette.cardBorder};
      border-radius: 20px;
      padding: 18px;
      box-shadow: ${palette.cardHighlight}, ${palette.cardShadow};
      backdrop-filter: blur(18px);
    }
    .brand-bar { display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
    .brand-id { display: flex; align-items: center; gap: 12px; min-width: 0; }
    .logo-box {
      width: 48px; height: 48px; border-radius: 14px; flex-shrink: 0;
      display: flex; align-items: center; justify-content: center;
      font-size: 22px; overflow: hidden;
      background: linear-gradient(135deg, ${accent}, ${accent}99);
      box-shadow: 0 8px 20px -6px ${accent}88;
    }
    .logo-box img { width: 100%; height: 100%; object-fit: cover; display: block; }
    .brand-title { font-size: 18px; font-weight: 800; letter-spacing: -0.01em; }
    .brand-sub { font-size: 12px; color: ${palette.muted}; margin-top: 2px; }
    .badges { display: flex; gap: 6px; flex-wrap: wrap; }
    .pill {
      display: inline-flex; align-items: center; gap: 6px;
      font-size: 12px; font-weight: 600; padding: 4px 11px; border-radius: 999px;
      background: ${palette.subtle}; border: 1px solid ${palette.cardBorder};
    }
    .pill .dot { width: 7px; height: 7px; border-radius: 50%; background: currentColor; }
    .pill.ok { color: #10b981; border-color: rgba(16,185,129,.35); background: rgba(16,185,129,.10); }
    .pill.off { color: #f59e0b; border-color: rgba(245,158,11,.35); background: rgba(245,158,11,.10); }

    .acct-strip {
      margin-top: 12px; padding-top: 12px; border-top: 1px solid ${palette.cardBorder};
      display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px;
      font-size: 12px; color: ${palette.muted};
    }
    .acct-chip {
      display: inline-flex; align-items: center; gap: 6px; padding: 4px 10px; border-radius: 10px;
      background: ${palette.subtle}; border: 1px solid ${palette.cardBorder}; color: ${palette.text};
    }
    .acct-id { font-family: ui-monospace, SFMono-Regular, monospace; direction: ltr; font-weight: 600; }
    .acct-copy {
      background: transparent; border: none; color: ${accent}; font-weight: 700;
      cursor: pointer; font-size: 11px; font-family: inherit;
    }

    .bento-hero { display: grid; grid-template-columns: ${heroGridCols}; gap: 14px; align-items: stretch; }
    .gauge-box { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 10px; }
    .ring-wrap { position: relative; width: 138px; height: 138px; }
    .ring-wrap svg { transform: rotate(-90deg); width: 138px; height: 138px; }
    .ring-center {
      position: absolute; inset: 0; display: flex; flex-direction: column;
      align-items: center; justify-content: center; text-align: center;
    }
    .ring-pct { font-size: 24px; font-weight: 800; font-variant-numeric: tabular-nums; direction: ltr; }
    .ring-lbl { font-size: 11px; color: ${palette.muted}; }
    .dl-ul-row { display: flex; gap: 8px; flex-wrap: wrap; justify-content: center; }
    .dl-pill {
      font-size: 11px; font-weight: 600; padding: 3px 9px; border-radius: 999px;
      background: ${palette.subtle}; border: 1px solid ${palette.cardBorder};
      color: ${palette.muted}; direction: ltr; font-variant-numeric: tabular-nums;
    }
    .stats-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; width: 100%; }
    .stat-tile { background: ${palette.subtle}; border: 1px solid ${palette.cardBorder}; border-radius: 12px; padding: 9px 6px; text-align: center; }
    .stat-k { font-size: 11px; color: ${palette.muted}; }
    .stat-v { font-size: 13px; font-weight: 700; margin-top: 2px; direction: ltr; font-variant-numeric: tabular-nums; }

    .meta-stack { display: flex; flex-direction: column; justify-content: space-between; gap: 10px; }
    .exp-box {
      background: ${palette.subtle}; border: 1px solid ${palette.cardBorder};
      border-radius: 14px; padding: 12px 14px; display: flex; flex-direction: column; gap: 4px;
    }
    .exp-row { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
    .exp-val { font-size: 15px; font-weight: 800; direction: ltr; font-variant-numeric: tabular-nums; }
    .exp-days { font-size: 12px; color: ${accent}; font-weight: 700; }

    .btn {
      display: inline-flex; align-items: center; justify-content: center; gap: 7px;
      padding: 10px 14px; border-radius: 12px; font-size: 13px; font-weight: 700;
      border: 1px solid ${palette.cardBorder}; background: ${palette.subtle}; color: ${palette.text};
      text-decoration: none; cursor: pointer; transition: transform .12s ease, opacity .15s ease;
      font-family: inherit;
    }
    .btn:hover { opacity: .9; transform: translateY(-1px); }
    .btn.accent { background: linear-gradient(135deg, ${accent}, ${accent}dd); border-color: transparent; color: #fff; box-shadow: 0 8px 20px -8px ${accent}aa; }
    .btn.renew { background: linear-gradient(135deg, #10b981, ${accent}); border-color: transparent; color: #fff; width: 100%; box-shadow: 0 10px 24px -8px ${accent}99; }
    .btn.ghost { background: transparent; }
    .btn.sm { padding: 7px 11px; font-size: 12px; border-radius: 10px; }
    .btn-row { display: flex; flex-wrap: wrap; gap: 8px; }
    .btn-row .btn { flex: 1 1 130px; white-space: nowrap; }
    .fmt-row { display: flex; flex-wrap: wrap; gap: 6px; }
    .fmt-row .btn { flex: 1 1 100px; font-size: 11px; padding: 6px 10px; }

    .announce {
      font-size: 13px; color: ${palette.text};
      background: ${accent}18; border: 1px solid ${accent}44;
      border-radius: 16px; padding: 13px 16px;
    }
    .qr-drawer { display: none; text-align: center; padding-top: 12px; border-top: 1px solid ${palette.cardBorder}; margin-top: 12px; }
    .qr-drawer.open { display: block; }
    .qr-hint { font-size: 12px; color: ${palette.muted}; margin-top: 8px; }

    .sec-head { margin-bottom: 10px; }
    .sec-title { font-size: 14px; font-weight: 800; }
    .sec-sub { font-size: 12px; color: ${palette.muted}; margin-top: 2px; }

    .os-tabs { display: flex; gap: 6px; flex-wrap: wrap; margin-bottom: 12px; }
    .os-tab {
      padding: 6px 12px; border-radius: 10px; font-size: 12px; font-weight: 700;
      border: 1px solid ${palette.cardBorder}; background: ${palette.subtle}; color: ${palette.muted};
      cursor: pointer; font-family: inherit;
    }
    .os-tab.active { background: ${accent}; color: #fff; border-color: ${accent}; }
    .os-panel { display: none; flex-direction: column; gap: 8px; }
    .os-panel.active { display: flex; }
    .app-card {
      display: flex; align-items: center; justify-content: space-between; gap: 10px; flex-wrap: wrap;
      padding: 11px 13px; border-radius: 14px;
      background: ${palette.subtle}; border: 1px solid ${palette.cardBorder};
    }
    .app-head { display: flex; align-items: center; gap: 8px; }
    .app-name { font-size: 14px; font-weight: 700; }
    .rec-pill { font-size: 11px; font-weight: 700; padding: 2px 8px; border-radius: 999px; background: ${accent}22; color: ${accent}; border: 1px solid ${accent}44; }
    .app-actions { display: flex; gap: 6px; flex-wrap: wrap; }

    .cfg-row {
      display: flex; align-items: center; justify-content: space-between; gap: 8px;
      padding: 10px 12px; border-radius: 12px; background: ${palette.subtle};
      border: 1px solid ${palette.cardBorder}; margin-top: 8px;
    }
    .cfg-meta { display: flex; align-items: center; gap: 8px; min-width: 0; flex: 1; }
    .cfg-proto {
      font-size: 10px; font-weight: 800; padding: 2px 7px; border-radius: 6px; flex-shrink: 0;
      background: ${accent}24; color: ${accent}; text-transform: uppercase; letter-spacing: .04em;
    }
    .cfg-name { font-size: 13px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

    details.guide-card summary {
      cursor: pointer; font-size: 14px; font-weight: 800; list-style: none;
      display: flex; align-items: center; justify-content: space-between;
    }
    details.guide-card summary::-webkit-details-marker { display: none; }
    details.guide-card summary::after { content: "▾"; color: ${palette.muted}; transition: transform .15s; }
    details.guide-card[open] summary::after { transform: rotate(180deg); }
    .guide-list { margin-top: 10px; padding-inline-start: 18px; display: flex; flex-direction: column; gap: 6px; font-size: 12.5px; color: ${palette.muted}; }

    .social-row { display: flex; gap: 8px; flex-wrap: wrap; }
    .footer { text-align: center; font-size: 12px; color: ${palette.muted}; padding-top: 4px; }

    @media (max-width: 560px) {
      .bento-hero { grid-template-columns: 1fr; }
    }
  </style>
</head>
<body>
  <main
    id="app"
    class="wrap"
    data-down="{{ .downloadByte }}"
    data-up="{{ .uploadByte }}"
    data-total="{{ .totalByte }}"
    data-expire="{{ .expire }}"
    data-last-online="{{ .lastOnline }}"
    data-is-online="{{ .isOnline }}"
    data-sub-url="{{ .subUrl }}"
    data-clash-url="{{ .subClashUrl }}"
    data-json-url="{{ .subJsonUrl }}"
    data-title="{{ if .subTitle }}{{ .subTitle }}{{ else }}${brandName}{{ end }}"
  >
    <!-- Brand Hero -->
    <section class="card">
      <div class="brand-bar">
        <div class="brand-id">
          <div class="logo-box">${logoSrc ? `<img src="${logoSrc}" alt="${brandName}" />` : logoEmoji}</div>
          <div>
            <div class="brand-title">${cfg.brandName.trim() ? brandName : `{{ if .subTitle }}{{ .subTitle }}{{ else }}${brandName}{{ end }}`}</div>
            ${brandTagline ? `<div class="brand-sub">${brandTagline}</div>` : ''}
          </div>
        </div>
        <div class="badges">
          <span class="pill {{ if .enabled }}ok{{ else }}off{{ end }}"><span class="dot"></span>{{ if .enabled }}${labels.active}{{ else }}${labels.disabled}{{ end }}</span>
          ${
            cfg.showOnlineStatus
              ? `<span id="live-status" class="pill {{ if .isOnline }}ok{{ else }}off{{ end }}"><span class="dot"></span>{{ if .isOnline }}${labels.online}{{ else }}${labels.offline}{{ end }}</span>`
              : ''
          }
        </div>
      </div>
      ${
        cfg.showAccountInfo
          ? `<div class="acct-strip">
        <span class="acct-chip">
          <span>${labels.account}:</span>
          <span id="acct-val" class="acct-id">{{ if .emails }}{{ index .emails 0 }}{{ else }}{{ .sId }}{{ end }}</span>
          <button type="button" class="acct-copy" id="btn-copy-acct">${labels.copy}</button>
        </span>
        <span id="last-seen-label">${labels.lastSeen}: —</span>
        {{ if .subUpdates }}<span>${labels.autoUpdate}: <strong dir="ltr">{{ .subUpdates }} ${labels.everyHours}</strong></span>{{ end }}
      </div>`
          : ''
      }
    </section>

    ${
      cfg.showAnnounce
        ? customAnnounceHtml
          ? `<section class="announce">${customAnnounceHtml}</section>`
          : `{{ if .announce }}<section class="announce">{{ .announce }}</section>{{ end }}`
        : ''
    }

    <!-- Bento Traffic + Expiry + Actions -->
    <section class="bento-hero">
      ${
        cfg.showTrafficGauge
          ? `<div class="card gauge-box">
        <div class="ring-wrap">
          <svg viewBox="0 0 120 120">
            <circle cx="60" cy="60" r="50" fill="none" stroke="${palette.ringTrack}" stroke-width="10" />
            <circle id="ring-progress" cx="60" cy="60" r="50" fill="none" stroke="${accent}" stroke-width="10" stroke-linecap="round" stroke-dasharray="314.16" stroke-dashoffset="314.16" />
          </svg>
          <div class="ring-center">
            <div id="ring-pct" class="ring-pct">—</div>
            <div class="ring-lbl">${labels.remained}</div>
          </div>
        </div>
        <div class="dl-ul-row">
          <span class="dl-pill">↓ {{ .download }}</span>
          <span class="dl-pill">↑ {{ .upload }}</span>
        </div>
        <div class="stats-grid">
          <div class="stat-tile"><div class="stat-k">${labels.used}</div><div id="st-used" class="stat-v">{{ .used }}</div></div>
          <div class="stat-tile"><div class="stat-k">${labels.remained}</div><div id="st-rem" class="stat-v">{{ .remained }}</div></div>
          <div class="stat-tile"><div class="stat-k">${labels.total}</div><div class="stat-v">{{ .total }}</div></div>
        </div>
      </div>`
          : ''
      }

      <div class="card meta-stack">
        ${
          cfg.showExpiry
            ? `<div class="exp-box">
          <div class="exp-row">
            <span class="stat-k">${labels.expiry}</span>
            <span id="exp-days" class="exp-days"></span>
          </div>
          <div id="exp-date" class="exp-val">—</div>
        </div>`
            : ''
        }

        <div style="display:flex;flex-direction:column;gap:8px;">
          <div class="btn-row">
            <button type="button" id="btn-copy-sub" class="btn accent">${labels.copySub}</button>
            ${cfg.showQrCode ? `<button type="button" id="btn-toggle-qr" class="btn">${labels.qrBtn}</button>` : ''}
          </div>
          ${
            cfg.showFormatLinks
              ? `<div class="fmt-row">
            {{ if .subClashUrl }}<button type="button" class="btn ghost sm" id="btn-copy-clash">${labels.copyClash}</button>{{ end }}
            {{ if .subJsonUrl }}<button type="button" class="btn ghost sm" id="btn-copy-json">${labels.copyJson}</button>{{ end }}
          </div>`
              : ''
          }
          ${
            renewalUrl
              ? `<a class="btn renew" href="${renewalUrl}" target="_blank" rel="noopener noreferrer">${renewalLabel}</a>`
              : ''
          }
        </div>

        ${
          cfg.showQrCode
            ? `<div id="qr-drawer" class="qr-drawer"><div id="qr-slot"></div><div class="qr-hint">${labels.qrHint}</div></div>`
            : ''
        }
      </div>
    </section>

    ${
      cfg.showApps && activeOsTabs.length > 0
        ? `<section class="card">
      <div class="sec-head">
        <div class="sec-title">${labels.appsTitle}</div>
        <div class="sec-sub">${labels.appsSub}</div>
      </div>
      <div class="os-tabs">${appsTabsHtml}</div>
      ${appsPanelsHtml}
    </section>`
        : ''
    }

    ${
      cfg.showConfigList
        ? `{{ if .links }}<section class="card" id="cfg-section" data-isp-en="{{ .detectedIsp }}" data-isp-fa="{{ .detectedIspFa }}" data-isp-best="{{ .ispBestRemark }}">
      <div class="sec-head">
        <div class="sec-title">${labels.configsTitle}</div>
        <div class="sec-sub">${labels.configsSub}</div>
      </div>
      {{ range .links }}
      <div class="cfg-row" data-raw-link="{{ . }}">
        <div class="cfg-meta">
          <span class="cfg-proto">VPN</span>
          <span class="cfg-name">{{ . }}</span>
        </div>
        <button type="button" class="btn sm cfg-copy-btn" data-copy="{{ . }}">${labels.copy}</button>
      </div>
      {{ end }}
    </section>{{ end }}`
        : ''
    }

    ${
      cfg.showConnectionGuide
        ? `<details class="card guide-card">
      <summary>${labels.guideTitle}</summary>
      <ul class="guide-list">
        ${resolvedGuideTips.map((tip) => `<li>${tip}</li>`).join('\n        ')}
      </ul>
    </details>`
        : ''
    }

    ${contactCardHtml}

    ${footerText ? `<footer class="footer">${footerText}</footer>` : ''}
  </main>

  <script>
    ${cfg.showQrCode ? QR_ENCODER_JS : ''}
    var appEl = document.getElementById('app');
    var subUrl = (appEl && appEl.dataset.subUrl) || window.location.href;
    var clashUrl = (appEl && appEl.dataset.clashUrl) || subUrl;
    var jsonUrl = (appEl && appEl.dataset.jsonUrl) || '';
    var subTitle = (appEl && appEl.dataset.title) || '';

    function flashBtn(btn) {
      var prev = btn.textContent;
      btn.textContent = '${labels.copied}';
      setTimeout(function () { btn.textContent = prev; }, 1400);
    }
    function copyText(text, btn) {
      if (!text) return;
      if (navigator.clipboard && navigator.clipboard.writeText) {
        navigator.clipboard.writeText(text).then(function () { flashBtn(btn); });
      }
    }

    function selectOs(os) {
      document.querySelectorAll('.os-tab').forEach(function (el) {
        el.classList.toggle('active', el.getAttribute('data-os') === os);
      });
      document.querySelectorAll('.os-panel').forEach(function (el) {
        el.classList.toggle('active', el.getAttribute('data-os-panel') === os);
      });
    }

    function toggleQr() {
      var drawer = document.getElementById('qr-drawer');
      var slot = document.getElementById('qr-slot');
      if (!drawer || !slot) return;
      drawer.classList.toggle('open');
      if (drawer.classList.contains('open') && !slot.innerHTML && typeof renderQrSvg === 'function') {
        slot.innerHTML = renderQrSvg(subUrl, 180);
      }
    }

    var copySubBtn = document.getElementById('btn-copy-sub');
    if (copySubBtn) copySubBtn.addEventListener('click', function () { copyText(subUrl, copySubBtn); });
    var copyClashBtn = document.getElementById('btn-copy-clash');
    if (copyClashBtn) copyClashBtn.addEventListener('click', function () { copyText(clashUrl, copyClashBtn); });
    var copyJsonBtn = document.getElementById('btn-copy-json');
    if (copyJsonBtn) copyJsonBtn.addEventListener('click', function () { copyText(jsonUrl, copyJsonBtn); });
    var copyAcctBtn = document.getElementById('btn-copy-acct');
    var acctValEl = document.getElementById('acct-val');
    if (copyAcctBtn && acctValEl) {
      copyAcctBtn.addEventListener('click', function () { copyText((acctValEl.textContent || '').trim(), copyAcctBtn); });
    }
    var qrBtn = document.getElementById('btn-toggle-qr');
    if (qrBtn) qrBtn.addEventListener('click', function () { toggleQr(); });
    document.querySelectorAll('.os-tab').forEach(function (tab) {
      tab.addEventListener('click', function () {
        var os = tab.getAttribute('data-os');
        if (os) selectOs(os);
      });
    });
    document.querySelectorAll('.cfg-copy-btn').forEach(function (btn) {
      btn.addEventListener('click', function () { copyText(btn.getAttribute('data-copy') || '', btn); });
    });

    (function hydrate() {
      if (!appEl) return;

      // 1. Traffic Ring Gauge
      var usedBytes = (Number(appEl.dataset.down) || 0) + (Number(appEl.dataset.up) || 0);
      var totalBytes = Number(appEl.dataset.total) || 0;
      var ring = document.getElementById('ring-progress');
      var pctEl = document.getElementById('ring-pct');
      if (ring && pctEl) {
        if (totalBytes <= 0) {
          ring.style.strokeDashoffset = '0';
          pctEl.textContent = '∞';
        } else {
          var remPct = Math.max(0, Math.min(100, Math.round(((totalBytes - usedBytes) / totalBytes) * 100)));
          ring.style.strokeDashoffset = String(314.16 * (1 - remPct / 100));
          pctEl.textContent = remPct + '%';
        }
      }

      // 2. Expiry Date & Days Left
      var expEl = document.getElementById('exp-date');
      var daysEl = document.getElementById('exp-days');
      var expSec = Number(appEl.dataset.expire) || 0;
      if (expEl) {
        if (!expSec) {
          expEl.textContent = '${labels.unlimited}';
        } else {
          var d = new Date(expSec * 1000);
          expEl.textContent = ${
            cfg.calendar === 'jalali'
              ? "new Intl.DateTimeFormat('fa-IR-u-ca-persian', { year: 'numeric', month: '2-digit', day: '2-digit' }).format(d)"
              : 'd.toISOString().slice(0, 10)'
          };
          if (daysEl) {
            var diffDays = Math.ceil((expSec * 1000 - Date.now()) / 86400000);
            daysEl.textContent = diffDays <= 0 ? '${labels.expired}' : diffDays + ' ${labels.daysLeft}';
          }
        }
      }

      // 3. Last Online Relative Time
      var lastSeenEl = document.getElementById('last-seen-label');
      if (lastSeenEl) {
        var lastMs = Number(appEl.dataset.lastOnline) || 0;
        var isOn = appEl.dataset.isOnline === 'true';
        if (isOn) {
          lastSeenEl.textContent = '${labels.lastSeen}: ${labels.justNow}';
        } else if (!lastMs) {
          lastSeenEl.textContent = '${labels.lastSeen}: ${labels.neverConnected}';
        } else {
          var diffMin = Math.max(1, Math.floor((Date.now() - lastMs) / 60000));
          if (diffMin < 60) {
            lastSeenEl.textContent = '${labels.lastSeen}: ' + diffMin + ' ${labels.minAgo}';
          } else if (diffMin < 1440) {
            lastSeenEl.textContent = '${labels.lastSeen}: ' + Math.floor(diffMin / 60) + ' ${labels.hrAgo}';
          } else {
            lastSeenEl.textContent = '${labels.lastSeen}: ' + Math.floor(diffMin / 1440) + ' ${labels.dayAgo}';
          }
        }
      }

      // 4. Readable Protocol, Remark Labels & ISP Recommended Badge on Individual Config Rows
      var isFaPage = ${isFa ? 'true' : 'false'};
      var cfgSec = document.getElementById('cfg-section');
      var ispBest = (cfgSec && cfgSec.getAttribute('data-isp-best')) || '';
      var ispLabel = (cfgSec && (isFaPage ? cfgSec.getAttribute('data-isp-fa') : cfgSec.getAttribute('data-isp-en'))) || '';
      document.querySelectorAll('.cfg-row').forEach(function (row) {
        var raw = row.getAttribute('data-raw-link') || '';
        var protoEl = row.querySelector('.cfg-proto');
        var nameEl = row.querySelector('.cfg-name');
        var metaEl = row.querySelector('.cfg-meta');
        var protoIdx = raw.indexOf('://');
        var scheme = protoIdx > 0 && protoIdx < 16 ? raw.slice(0, protoIdx).toLowerCase() : '';
        if (protoEl && scheme) {
          protoEl.textContent = scheme === 'vpn' ? 'AMNEZIAWG' : scheme.toUpperCase();
        }
        if (nameEl) {
          if (scheme === 'vpn') {
            var awgLabel = 'AmneziaWG';
            try {
              var b64 = raw.slice(6).replace(/-/g, '+').replace(/_/g, '/');
              while (b64.length % 4) b64 += '=';
              var bin = atob(b64);
              var decoded = bin;
              if (typeof TextDecoder === 'function') {
                var bytes = new Uint8Array(bin.length);
                for (var bi = 0; bi < bin.length; bi++) bytes[bi] = bin.charCodeAt(bi);
                decoded = new TextDecoder('utf-8').decode(bytes);
              }
              var m = decoded.match(/^#\\s*(.+)$/m);
              if (m && m[1] && m[1].trim()) awgLabel = m[1].trim();
            } catch (_) {}
            nameEl.textContent = awgLabel;
          } else {
            var hashIdx = raw.indexOf('#');
            if (hashIdx > -1 && hashIdx < raw.length - 1) {
              try {
                nameEl.textContent = decodeURIComponent(raw.slice(hashIdx + 1));
              } catch (_) {
                nameEl.textContent = raw.slice(hashIdx + 1);
              }
            }
          }
          if (metaEl && ispBest && nameEl.textContent && nameEl.textContent.indexOf(ispBest) !== -1) {
            var badge = document.createElement('span');
            badge.className = 'cfg-proto';
            badge.style.background = 'rgba(16,185,129,.18)';
            badge.style.color = '#10b981';
            badge.textContent = isFaPage
              ? ('★ پیشنهادی' + (ispLabel ? ' برای ' + ispLabel : ''))
              : ('★ Best' + (ispLabel ? ' for ' + ispLabel : ''));
            metaEl.appendChild(badge);
          }
        }
      });

      // 5. Hydrate Recommended App Import Links (avoid literal Go template delimiters in script)
      var subUrlB64 = '';
      try { subUrlB64 = btoa(unescape(encodeURIComponent(subUrl))); } catch (_) { subUrlB64 = subUrl; }
      var LB = String.fromCharCode(123, 123);
      var RB = String.fromCharCode(125, 125);
      function applyTokens(tpl, rawUrl) {
        var subVal = rawUrl ? subUrl : encodeURIComponent(subUrl);
        var clashVal = rawUrl ? clashUrl : encodeURIComponent(clashUrl);
        var titleVal = encodeURIComponent(subTitle);
        return tpl
          .replaceAll(LB + 'SUB_URL' + RB, subVal)
          .replaceAll(LB + 'CLASH_URL' + RB, clashVal)
          .replaceAll(LB + 'SUB_URL_B64' + RB, subUrlB64)
          .replaceAll(LB + 'TITLE' + RB, titleVal)
          .replaceAll('{SUB_URL}', subVal)
          .replaceAll('{CLASH_URL}', clashVal)
          .replaceAll('{SUB_URL_B64}', subUrlB64)
          .replaceAll('{TITLE}', titleVal);
      }
      document.querySelectorAll('.import-link').forEach(function (a) {
        var tpl = a.getAttribute('data-import') || '';
        var useRaw =
          tpl.indexOf('happ://') === 0 ||
          tpl.indexOf('hiddify://') === 0 ||
          tpl.indexOf('streisand://') === 0 ||
          tpl.indexOf('incy://') === 0;
        a.setAttribute('href', applyTokens(tpl, useRaw));
      });

      // 6. Auto-detect visitor OS tab
      var ua = navigator.userAgent || '';
      var detected = /Android/i.test(ua) ? 'android'
        : /iPhone|iPad|iPod/i.test(ua) ? 'ios'
        : /Mac OS X|Macintosh/i.test(ua) ? 'macos'
        : /Windows/i.test(ua) ? 'windows' : '';
      if (detected && document.querySelector('.os-tab[data-os="' + detected + '"]')) {
        selectOs(detected);
      }
    })();

    ${
      cfg.showOnlineStatus
        ? `async function pollStatus() {
      if (window.location.protocol !== 'http:' && window.location.protocol !== 'https:') return;
      try {
        var r = await fetch(window.location.pathname + '?format=info');
        if (!r.ok) return;
        var info = await r.json();
        var el = document.getElementById('live-status');
        if (el) {
          el.innerHTML = '<span class="dot"></span>' + (info.isOnline ? '${labels.online}' : '${labels.offline}');
          el.className = 'pill ' + (info.isOnline ? 'ok' : 'off');
        }
        var u = document.getElementById('st-used');
        if (u && info.used) u.textContent = info.used;
        var rem = document.getElementById('st-rem');
        if (rem && info.remained) rem.textContent = info.remained;
      } catch (_) {}
    }
    setInterval(pollStatus, 10000);`
        : ''
    }
  </script>
</body>
</html>`;
}
