import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('@/i18n/AntdRootConfig', () => ({ loadAntdLocale: vi.fn() }));

describe('subscription language scope', () => {
  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it('initializes lazily and changes the subscription language without changing the panel', async () => {
    vi.resetModules();
    const utils = await import('@/utils');
    const cookies = new Map<string, string>([['lang', 'en-US']]);
    vi.spyOn(utils.CookieManager, 'getCookie').mockImplementation(
      (name) => cookies.get(name) ?? '',
    );
    vi.spyOn(utils.CookieManager, 'setCookie').mockImplementation((name, value) => {
      cookies.set(name, value);
    });
    const getLanguage = vi.spyOn(utils.LanguageManager, 'getLanguage');
    const reload = vi.fn();
    vi.stubGlobal('window', { navigator: { language: 'en-US' }, location: { reload } });
    vi.stubGlobal('document', { documentElement: {} });

    const { readyI18n } = await import('@/i18n/react');
    expect(getLanguage).not.toHaveBeenCalled();

    await readyI18n('subscription');
    const { loadAntdLocale } = await import('@/i18n/AntdRootConfig');
    expect(loadAntdLocale).toHaveBeenCalledWith('en-US');
    expect(cookies.get('subLang')).toBe('en-US');

    utils.LanguageManager.setLanguage('fa-IR', 'subscription');
    expect(cookies.get('lang')).toBe('en-US');
    expect(cookies.get('subLang')).toBe('fa-IR');
    expect(reload).toHaveBeenCalledOnce();

    const dateTimeFormat = vi.spyOn(Intl, 'DateTimeFormat').mockImplementation(function (
      locale?: Intl.LocalesArgument,
    ) {
      return { format: () => String(locale) } as Intl.DateTimeFormat;
    } as typeof Intl.DateTimeFormat);
    expect(utils.IntlUtil.formatDate(0, 'gregorian', 'fa-IR')).toBe('fa-IR');
    expect(dateTimeFormat).toHaveBeenLastCalledWith('fa-IR', expect.any(Object));
  });

  it('maps a Persian browser to fa-IR and falls back legacy removed locale cookies to en-US', async () => {
    vi.resetModules();
    const utils = await import('@/utils');
    const cookies = new Map<string, string>();
    vi.spyOn(utils.CookieManager, 'getCookie').mockImplementation(
      (name) => cookies.get(name) ?? '',
    );
    vi.spyOn(utils.CookieManager, 'setCookie').mockImplementation((name, value) => {
      cookies.set(name, value);
    });
    const reload = vi.fn();
    vi.stubGlobal('window', { navigator: { language: 'fa' }, location: { reload } });

    expect(utils.LanguageManager.getLanguage()).toBe('fa-IR');
    expect(cookies.get('lang')).toBe('fa-IR');
    expect(reload).not.toHaveBeenCalled();

    // Legacy removed locale cookie falls back safely to en-US without a reload loop
    cookies.set('lang', 'ru-RU');
    expect(utils.LanguageManager.getLanguage()).toBe('en-US');
    expect(cookies.get('lang')).toBe('en-US');
    expect(reload).not.toHaveBeenCalled();
  });

  it('does not resolve the language for empty or invalid dates', async () => {
    const utils = await import('@/utils');
    const getLanguage = vi.spyOn(utils.LanguageManager, 'getLanguage').mockReturnValue('en-US');

    expect(utils.IntlUtil.formatDate(null)).toBe('');
    expect(utils.IntlUtil.formatDate(undefined)).toBe('');
    expect(utils.IntlUtil.formatDate('not-a-date')).toBe('');
    expect(getLanguage).not.toHaveBeenCalled();
  });
});
