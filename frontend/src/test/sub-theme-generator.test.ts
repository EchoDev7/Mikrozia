import { describe, expect, it } from 'vitest';
import {
  BUILDER_PRESETS,
  DEFAULT_RECOMMENDED_APPS,
  buildSubThemeHtml,
  extractBuilderConfigFromHtml,
  safeHref,
} from '@/pages/settings/subThemeGenerator';

describe('subThemeGenerator', () => {
  it('generates Go html/template HTML with VPN user details, uploaded logo, bare-domain website, custom contact, and round-trips BuilderConfig', () => {
    const sampleLogoDataUri =
      'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=';
    const apps = BUILDER_PRESETS['aurora-bento'].config.apps.map((app) =>
      app.id === 'android-v2rayng' ? { ...app, badge: 'Recommended' } : app,
    );
    const cfg = {
      ...BUILDER_PRESETS['aurora-bento'].config,
      brandName: 'ParsVPN Pro',
      logoUrl: sampleLogoDataUri,
      renewalUrl: 'https://t.me/parsvpn_sales_bot',
      websiteUrl: 'parsiserver.com',
      customContactLabel: 'پشتیبانی بله',
      customContactUrl: 'ble.ir/pars_support',
      customAnnounce: 'سرورهای جدید اضافه شدند!',
      customGuideText: 'نکته اول تستی\nنکته دوم تستی',
      footerText: '© ParsVPN',
      apps,
    };
    const html = buildSubThemeHtml(cfg);

    expect(html).toContain('data-down="{{ .downloadByte }}"');
    expect(html).toContain('data-expire="{{ .expire }}"');
    expect(html).toContain('data-last-online="{{ .lastOnline }}"');
    expect(html).toContain('{{ .download }}');
    expect(html).toContain('{{ .upload }}');
    expect(html).toContain('btn-copy-clash');
    expect(html).toContain('btn-copy-json');
    expect(html).toContain('لینک JSON (شامل MASQUE)');
    expect(html).toContain('data-isp-best="{{ .ispBestRemark }}"');
    expect(html).toContain("scheme === 'vpn' ? 'AMNEZIAWG'");
    expect(html).toContain('decoded.match(/^#\\s*(.+)$/m)');

    const enHtml = buildSubThemeHtml({ ...cfg, dir: 'ltr' });
    expect(enHtml).toContain('Xray JSON (incl. MASQUE)');
    expect(html).toContain('guide-card');
    expect(html).toContain('سرورهای جدید اضافه شدند!');
    expect(html).toContain('<li>نکته اول تستی</li>');
    expect(html).toContain('<li>نکته دوم تستی</li>');
    expect(html).toContain('ParsVPN Pro');
    expect(html).toContain(`src="${sampleLogoDataUri}"`);
    expect(html).toContain('href="https://parsiserver.com"');
    expect(html).toContain('href="https://ble.ir/pars_support"');
    expect(html).toContain('پشتیبانی بله');
    expect(html).toContain('https://t.me/parsvpn_sales_bot');
    expect(html).toContain('© ParsVPN');
    expect(html).toContain('renderQrSvg');
    expect(html).toContain('happ://add/&#123;&#123;SUB_URL&#125;&#125;');
    expect(html).toContain('data-os="android"');
    expect(html).toContain('data-os="ios"');
    expect(html).toContain('data-os="windows"');
    expect(html).toContain('data-os="macos"');

    // Every generated preset must contain only valid Go html/template actions (never leaked {{SUB_URL}})
    for (const preset of Object.values(BUILDER_PRESETS)) {
      const presetHtml = buildSubThemeHtml(preset.config);
      const actions = presetHtml.match(/\{\{[^}]*\}\}/g) ?? [];
      expect(actions.length).toBeGreaterThan(5);
      for (const action of actions) {
        expect(action).toMatch(/^\{\{\s*(\.|if\s|else|end|range\s|index\s)/);
      }
    }

    const restored = extractBuilderConfigFromHtml(html);
    expect(restored?.brandName).toBe('ParsVPN Pro');
    expect(restored?.websiteUrl).toBe('parsiserver.com');
    expect(restored?.customContactLabel).toBe('پشتیبانی بله');
    expect(restored?.customContactUrl).toBe('ble.ir/pars_support');
    expect(restored?.customAnnounce).toBe('سرورهای جدید اضافه شدند!');
    expect(restored?.customGuideText).toBe('نکته اول تستی\nنکته دوم تستی');
    expect(restored?.logoUrl).toBe(sampleLogoDataUri);
    expect(restored?.apps.find((a) => a.id === 'android-v2rayng')?.badge).toBe('Recommended');
  });

  it('normalizes safe external URLs and blocks dangerous schemes', () => {
    expect(safeHref('parsiserver.com')).toBe('https://parsiserver.com');
    expect(safeHref('www.example.com/help')).toBe('https://www.example.com/help');
    expect(safeHref('@mikrozia_channel')).toBe('https://t.me/mikrozia_channel');
    expect(safeHref('https://ble.ir/my_id')).toBe('https://ble.ir/my_id');
    expect(safeHref('javascript:alert(1)')).toBe('');
    expect(safeHref('data:text/html,hi')).toBe('');

    const karingApps = DEFAULT_RECOMMENDED_APPS.filter((a) => a.name === 'Karing');
    expect(karingApps.map((a) => a.os).sort()).toEqual(['android', 'ios', 'macos', 'windows']);
    for (const app of karingApps) {
      expect(app.importUrlTemplate).toBe('karing://install-config?url={{SUB_URL}}&name={{TITLE}}');
    }
    const incyApps = DEFAULT_RECOMMENDED_APPS.filter((a) => a.name === 'Incy');
    expect(incyApps.map((a) => a.os).sort()).toEqual(['android', 'ios', 'macos', 'windows']);
    const v2boxApps = DEFAULT_RECOMMENDED_APPS.filter((a) => a.name === 'V2Box');
    expect(v2boxApps.map((a) => a.os).sort()).toEqual(['android', 'ios', 'macos']);
  });
});
