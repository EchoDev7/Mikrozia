import { useState } from 'react';
import { fireEvent, screen } from '@testing-library/react';
import { MemoryRouter, useLocation } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import { AllSetting } from '@/models/setting';
import SubscriptionGeneralTab from '@/pages/settings/SubscriptionGeneralTab';
import { chooseSelectOption, renderWithProviders } from './test-utils';

function ProfileSettingsHarness({ initial }: { initial?: unknown }) {
  const [allSetting, setAllSetting] = useState(() => new AllSetting(initial));

  return (
    <>
      <SubscriptionGeneralTab
        allSetting={allSetting}
        updateSetting={(patch) =>
          setAllSetting((current) => new AllSetting({ ...current, ...patch }))
        }
      />
      <output data-testid="profile-settings">
        {allSetting.subProfileMode}|{allSetting.subProfileUrl}
      </output>
    </>
  );
}

function LocationProbe() {
  const location = useLocation();
  return (
    <output data-testid="location">
      {location.pathname}
      {location.search}
      {location.hash}
    </output>
  );
}

describe('SubscriptionGeneralTab', () => {
  it('selects and reloads the saved subscription node ordering mode', () => {
    const updateSetting = vi.fn();
    const { unmount } = renderWithProviders(
      <MemoryRouter>
        <SubscriptionGeneralTab allSetting={new AllSetting()} updateSetting={updateSetting} />
      </MemoryRouter>,
    );
    expect(screen.getByText('Inbound order (default)')).toBeTruthy();
    chooseSelectOption('sub-host-sort-mode', 'Hosts order');
    expect(updateSetting).toHaveBeenCalledWith({ subHostSortMode: 'hosts-first' });
    unmount();
    renderWithProviders(
      <MemoryRouter>
        <SubscriptionGeneralTab
          allSetting={new AllSetting({ subHostSortMode: 'hosts-first' })}
          updateSetting={updateSetting}
        />
      </MemoryRouter>,
    );
    expect(screen.getByText('Hosts order')).toBeTruthy();
  });
  it('switches profile modes without losing the custom URL and warns only for the built-in page', () => {
    const storedUrl = 'https://example.com/profile/{{SUB_ID}}';
    const editedUrl = 'https://example.com/account/{{SUB_ID}}';
    const warning =
      'This page exposes subscription URLs and node configurations, including for Happ encrypted subscriptions.';

    renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <ProfileSettingsHarness initial={{ subProfileMode: 'none', subProfileUrl: storedUrl }} />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole('tab', { name: /Profile/ }));
    expect(screen.getByRole('combobox', { name: 'Profile page' })).toBeTruthy();
    expect(screen.getByTestId('profile-settings').textContent).toBe(`none|${storedUrl}`);
    expect(screen.queryByDisplayValue(storedUrl)).toBeNull();
    expect(screen.queryByText(warning)).toBeNull();

    chooseSelectOption('sub-profile-mode', 'Built-in subscription page');
    expect(screen.getByTestId('profile-settings').textContent).toBe(`builtin|${storedUrl}`);
    expect(screen.getByRole('alert').textContent).toContain(warning);
    expect(screen.queryByDisplayValue(storedUrl)).toBeNull();

    chooseSelectOption('sub-profile-mode', 'Custom website');
    expect(screen.queryByText(warning)).toBeNull();
    fireEvent.change(screen.getByDisplayValue(storedUrl), { target: { value: editedUrl } });
    expect(screen.getByTestId('profile-settings').textContent).toBe(`custom|${editedUrl}`);

    chooseSelectOption('sub-profile-mode', 'No link');
    expect(screen.getByTestId('profile-settings').textContent).toBe(`none|${editedUrl}`);
    expect(screen.queryByDisplayValue(editedUrl)).toBeNull();
    expect(screen.queryByText(warning)).toBeNull();

    chooseSelectOption('sub-profile-mode', 'Custom website');
    expect(screen.getByTestId('profile-settings').textContent).toBe(`custom|${editedUrl}`);
    expect(screen.getByDisplayValue(editedUrl)).toBeTruthy();
  });

  it('opens a legacy custom profile URL with custom mode selected', () => {
    const storedUrl = 'https://example.com/profile/{{SUB_ID}}';

    renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <ProfileSettingsHarness initial={{ subProfileUrl: storedUrl }} />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole('tab', { name: /Profile/ }));
    expect(screen.getByRole('combobox', { name: 'Profile page' })).toBeTruthy();
    expect(screen.getByText('Custom website')).toBeTruthy();
    expect(screen.getByDisplayValue(storedUrl)).toBeTruthy();
    expect(screen.getByTestId('profile-settings').textContent).toBe(`custom|${storedUrl}`);
  });

  it('keeps the stored subscription port when the field is cleared', () => {
    const updateSetting = vi.fn();

    renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab
          allSetting={new AllSetting({ subPort: 2096 })}
          updateSetting={updateSetting}
        />
      </MemoryRouter>,
    );

    const portInput = screen.getByDisplayValue('2096');
    fireEvent.change(portInput, { target: { value: '' } });
    fireEvent.blur(portInput);

    expect(updateSetting).not.toHaveBeenCalled();
    expect((portInput as HTMLInputElement).value).toBe('2096');
  });

  it('forwards typed subscription ports unchanged', () => {
    const updateSetting = vi.fn();

    renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab
          allSetting={new AllSetting({ subPort: 2096 })}
          updateSetting={updateSetting}
        />
      </MemoryRouter>,
    );

    fireEvent.change(screen.getByDisplayValue('2096'), { target: { value: '8443' } });

    expect(updateSetting).toHaveBeenCalledWith({ subPort: 8443 });
  });

  it('uses router navigation to open subscription format settings', () => {
    const allSetting = new AllSetting({ subClashEnable: true });

    renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab allSetting={allSetting} updateSetting={vi.fn()} />
        <LocationProbe />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole('button', { name: 'Open Sub Formats' }));

    expect(screen.getByTestId('location').textContent).toBe('/settings#subscription-formats');
  });

  it.each([false, true])(
    'updates the Happ link gate beside auto-detection when stored as %s',
    (enabled) => {
      const updateSetting = vi.fn();

      renderWithProviders(
        <MemoryRouter initialEntries={['/settings#subscription']}>
          <SubscriptionGeneralTab
            allSetting={new AllSetting({ happLinkEnable: enabled })}
            updateSetting={updateSetting}
          />
        </MemoryRouter>,
      );

      fireEvent.click(screen.getByRole('tab', { name: /Happ/ }));
      const linkSwitch = screen.getByRole('switch', { name: 'Encrypted subscription links' });
      expect(linkSwitch.getAttribute('aria-checked')).toBe(String(enabled));
      expect(updateSetting).not.toHaveBeenCalled();
      fireEvent.click(linkSwitch);

      expect(updateSetting).toHaveBeenCalledExactlyOnceWith({ happLinkEnable: !enabled });
    },
  );

  it.each([false, true])(
    'updates the Clash remote DNS opt-in, not the routing switch, when stored as %s',
    (enabled) => {
      const updateSetting = vi.fn();

      renderWithProviders(
        <MemoryRouter initialEntries={['/settings#subscription']}>
          <SubscriptionGeneralTab
            allSetting={new AllSetting({ subClashEnableRouting: true, subClashRemoteDNS: enabled })}
            updateSetting={updateSetting}
          />
        </MemoryRouter>,
      );

      fireEvent.click(screen.getByRole('tab', { name: /Clash/ }));
      const remoteDNSSwitch = screen.getByRole('switch', { name: 'Use DNS from remote rules' });
      expect(remoteDNSSwitch.getAttribute('aria-checked')).toBe(String(enabled));
      fireEvent.click(remoteDNSSwitch);

      expect(updateSetting).toHaveBeenCalledExactlyOnceWith({ subClashRemoteDNS: !enabled });
    },
  );

  it('shows the Happ link gate from the QR settings deep link without enabling generation', () => {
    const updateSetting = vi.fn();

    renderWithProviders(
      <MemoryRouter initialEntries={['/settings?subscriptionTab=happ#subscription']}>
        <SubscriptionGeneralTab
          allSetting={new AllSetting({ happLinkEnable: false })}
          updateSetting={updateSetting}
        />
      </MemoryRouter>,
    );

    expect(screen.getByRole('tab', { name: /Happ/ }).getAttribute('aria-selected')).toBe('true');
    expect(
      screen
        .getByRole('switch', { name: 'Encrypted subscription links' })
        .getAttribute('aria-checked'),
    ).toBe('false');
    expect(updateSetting).not.toHaveBeenCalled();
  });

  it('removes Listen IP, collapses settings when disabled, and shows live URL preview + RouterOS NAT sync status', () => {
    const { unmount } = renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab
          allSetting={
            new AllSetting({
              subEnable: true,
              subDomain: 'sub.example.com',
              subPort: 2097,
              subPath: '/secret/',
              subCertFile: '/root/cert/sub.example.com/fullchain.pem',
              subKeyFile: '/root/cert/sub.example.com/privkey.pem',
              routerosNatEnable: true,
              routerosNatManageServices: true,
            })
          }
          updateSetting={vi.fn()}
        />
      </MemoryRouter>,
    );

    expect(screen.queryByText('Listen IP')).toBeNull();
    expect(screen.getByText('https://sub.example.com:2097/secret/')).toBeTruthy();
    expect(screen.getByText(/mikrozia:managed:service:sub/)).toBeTruthy();
    unmount();

    renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab
          allSetting={new AllSetting({ subEnable: false })}
          updateSetting={vi.fn()}
        />
      </MemoryRouter>,
    );

    expect(screen.getByText(/Subscription service is currently disabled/)).toBeTruthy();
    expect(screen.queryByLabelText('Listen Port')).toBeNull();
  });

  it('shows inline template preview, popover ready phrases/templates, and collapses rate limit when off in Information tab', () => {
    const updateSetting = vi.fn();
    renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab
          allSetting={new AllSetting({ subRateLimitEnable: false })}
          updateSetting={updateSetting}
        />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole('tab', { name: /Information/ }));
    expect(screen.queryByLabelText('Requests per minute')).toBeNull();
    expect(screen.getByText('Germany-john|📊41.60GB|⏳12D')).toBeTruthy();

    const pickerButtons = screen.getAllByRole('button', { name: 'Template Variables' });
    fireEvent.click(pickerButtons[0]);
    fireEvent.click(screen.getByText('فارسی — حجم و تاریخ شمسی'));
    expect(updateSetting).toHaveBeenCalledWith({
      remarkTemplate:
        '📅 {{INBOUND}} | باقیمانده: {{TRAFFIC_LEFT}} | انقضا: {{JALALI_EXPIRE_DATE}}',
    });
  });

  it('renders Subscription Page Theme dropdown, Visual Page Builder, and HTML upload in Profile tab', () => {
    renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab allSetting={new AllSetting()} updateSetting={vi.fn()} />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole('tab', { name: /Profile/ }));
    expect(screen.getByRole('combobox', { name: 'Subscription Page Theme' })).toBeTruthy();
    expect(screen.getByRole('button', { name: /Visual Page Builder/ })).toBeTruthy();
    expect(screen.getByRole('button', { name: /Upload HTML/ })).toBeTruthy();
  });

  it('shows HTTPS/HTTP status, ACME shortcut, 1-click Use Panel Certificate, and LTR paths in Certificates tab', () => {
    const updateSetting = vi.fn();
    renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab
          allSetting={
            new AllSetting({
              webCertFile: '/root/cert/panel.example.com/fullchain.pem',
              webKeyFile: '/root/cert/panel.example.com/privkey.pem',
              subCertFile: '',
              subKeyFile: '',
            })
          }
          updateSetting={updateSetting}
        />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole('tab', { name: /Certificates/ }));
    expect(screen.getByText('Subscription is currently using plain HTTP')).toBeTruthy();
    expect(screen.getByRole('button', { name: /Issue \/ Manage SSL \(ACME\)/ })).toBeTruthy();
    expect(screen.getByLabelText('Public Key Path').getAttribute('dir')).toBe('ltr');
    expect(screen.getByLabelText('Private Key Path').getAttribute('dir')).toBe('ltr');

    fireEvent.click(screen.getByRole('button', { name: /Use Panel Certificate/ }));
    expect(updateSetting).toHaveBeenCalledWith({
      subCertFile: '/root/cert/panel.example.com/fullchain.pem',
      subKeyFile: '/root/cert/panel.example.com/privkey.pem',
    });
  });

  it('collapses Happ sub-tabs when auto-detect is off and enforces LTR on technical inputs when enabled', () => {
    const { unmount } = renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab
          allSetting={new AllSetting({ subHappAutoDetect: false })}
          updateSetting={vi.fn()}
        />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole('tab', { name: /Happ/ }));
    expect(screen.getByText('Happ header auto-detection is disabled')).toBeTruthy();
    expect(screen.queryByRole('tab', { name: /Routing & Rules/ })).toBeNull();
    unmount();

    renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab
          allSetting={
            new AllSetting({
              subHappAutoDetect: true,
              subEnableRouting: true,
              subHappSubExpire: false,
            })
          }
          updateSetting={vi.fn()}
        />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole('tab', { name: /Happ/ }));
    expect(screen.getByLabelText('Routing rules').getAttribute('dir')).toBe('ltr');
    fireEvent.click(screen.getByRole('tab', { name: /Appearance & Theme/ }));
    expect(screen.getByLabelText('Banner Button Link').getAttribute('dir')).toBe('ltr');
    expect(screen.getByRole('textbox', { name: 'Client Color Theme' }).getAttribute('dir')).toBe(
      'ltr',
    );
    expect(screen.queryByLabelText('Renew / Expiry Button Link')).toBeNull();
  });

  it('shows Clash disabled banner with 1-click enable, collapses routing when off, and inserts LTR routing presets', () => {
    const updateSetting = vi.fn();
    const { unmount } = renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab
          allSetting={new AllSetting({ subClashEnable: false, subClashEnableRouting: false })}
          updateSetting={updateSetting}
        />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole('tab', { name: /Clash/ }));
    expect(screen.getByText('Clash / Mihomo subscription is currently disabled')).toBeTruthy();
    expect(screen.queryByRole('textbox', { name: 'Global routing rules' })).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Enable Clash / Mihomo Subscription' }));
    expect(updateSetting).toHaveBeenCalledWith({ subClashEnable: true });
    unmount();

    const updateRules = vi.fn();
    renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab
          allSetting={new AllSetting({ subClashEnable: true, subClashEnableRouting: true })}
          updateSetting={updateRules}
        />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole('tab', { name: /Clash/ }));
    const rulesBox = screen.getByRole('textbox', { name: 'Global routing rules' });
    expect(rulesBox.getAttribute('dir')).toBe('ltr');
    fireEvent.click(screen.getByRole('button', { name: 'AdBlock + LAN' }));
    expect(updateRules).toHaveBeenCalledWith({
      subClashRules: 'GEOSITE,category-ads-all,REJECT\nGEOIP,LAN,DIRECT\nGEOIP,private,DIRECT',
    });
  });

  it('collapses Incy sub-tabs when auto-detect is off and applies LTR + 1-click DoH preset when enabled', () => {
    const { unmount } = renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab
          allSetting={new AllSetting({ subIncyAppAutoDetect: false })}
          updateSetting={vi.fn()}
        />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole('tab', { name: /Incy/ }));
    expect(screen.getByText('Incy header auto-detection is disabled')).toBeTruthy();
    expect(screen.queryByRole('tab', { name: /Network/ })).toBeNull();
    unmount();

    const updateSetting = vi.fn();
    renderWithProviders(
      <MemoryRouter initialEntries={['/settings#subscription']}>
        <SubscriptionGeneralTab
          allSetting={
            new AllSetting({
              subIncyAppAutoDetect: true,
              subIncyFragmentationEnable: '',
              subIncyResolveEnable: '1',
            })
          }
          updateSetting={updateSetting}
        />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole('tab', { name: /Incy/ }));
    expect(screen.getByRole('textbox', { name: 'Support email' }).getAttribute('dir')).toBe('ltr');
    fireEvent.click(screen.getByRole('tab', { name: /Network/ }));
    expect(screen.queryByRole('textbox', { name: 'Fragment length' })).toBeNull();
    expect(screen.getByRole('textbox', { name: 'DoH endpoint' }).getAttribute('dir')).toBe('ltr');
    fireEvent.click(screen.getByRole('button', { name: 'Cloudflare (1.1.1.1)' }));
    expect(updateSetting).toHaveBeenCalledWith({
      subIncyResolveDnsDomain: 'https://cloudflare-dns.com/dns-query',
      subIncyResolveDnsIp: '1.1.1.1',
    });
  });
});
