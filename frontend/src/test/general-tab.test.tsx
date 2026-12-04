import { act, fireEvent, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import { AllSetting } from '@/models/setting';
import GeneralTab from '@/pages/settings/GeneralTab';
import { HttpUtil } from '@/utils';
import { renderWithProviders } from './test-utils';

// Mounting fetches inbound options with no visible change; settle it inside act().
async function renderGeneralTab(
  updateSetting: (patch: Partial<AllSetting>) => void,
  overrides: Partial<AllSetting> = {},
) {
  renderWithProviders(
    <MemoryRouter initialEntries={['/settings']}>
      <GeneralTab
        allSetting={new AllSetting({ pageSize: 25, ...overrides })}
        updateSetting={updateSetting}
      />
    </MemoryRouter>,
  );
  await act(async () => {});
}

describe('GeneralTab', () => {
  it('keeps the stored page size when the field is cleared', async () => {
    const updateSetting = vi.fn();

    await renderGeneralTab(updateSetting);

    const pageSizeInput = screen.getByDisplayValue('25');
    fireEvent.change(pageSizeInput, { target: { value: '' } });
    fireEvent.blur(pageSizeInput);

    expect(updateSetting).not.toHaveBeenCalled();
    expect((pageSizeInput as HTMLInputElement).value).toBe('25');
  });

  it('forwards typed page sizes unchanged, zero included', async () => {
    const updateSetting = vi.fn();

    await renderGeneralTab(updateSetting);

    fireEvent.change(screen.getByDisplayValue('25'), { target: { value: '0' } });

    expect(updateSetting).toHaveBeenCalledWith({ pageSize: 0 });
  });

  it('shows anti-lockout warning when Panel Domain differs from current host', async () => {
    const updateSetting = vi.fn();

    await renderGeneralTab(updateSetting, { webDomain: 'panel.example.com' });

    expect(screen.getByText(/direct IP access will be blocked/i)).toBeTruthy();
    expect(screen.getByText(/^http:\/\/panel\.example\.com(:\d+)?\/$/)).toBeTruthy();
  });

  it('does not render Listen IP input after vertical-slice removal', async () => {
    const updateSetting = vi.fn();

    await renderGeneralTab(updateSetting);

    expect(screen.queryByText('Listen IP')).toBeNull();
  });

  it('generates a random URI path and shows live Panel URL preview', async () => {
    const updateSetting = vi.fn();

    await renderGeneralTab(updateSetting, { webPort: 2053, webBasePath: '/' });

    expect(screen.getByText(/well-known to scanners/i)).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /generate random path/i }));

    expect(updateSetting).toHaveBeenCalledTimes(1);
    const patch = updateSetting.mock.calls[0]?.[0] as Partial<AllSetting>;
    expect(patch.webBasePath).toMatch(/^\/[a-z0-9]{12}\/$/);
  });

  it('hides weak URI path warning when a custom random path is set', async () => {
    const updateSetting = vi.fn();

    await renderGeneralTab(updateSetting, { webPort: 2053, webBasePath: '/k7m2x9p4q1w8/' });

    expect(screen.queryByText(/well-known to scanners/i)).toBeNull();
    expect(screen.getByText(/\/k7m2x9p4q1w8\//)).toBeTruthy();
  });

  it('generates a random high port and displays RouterOS sync info when Managed Service NAT is enabled', async () => {
    const updateSetting = vi.fn();

    await renderGeneralTab(updateSetting, {
      webPort: 2053,
      subPort: 2096,
      routerosNatEnable: true,
      routerosNatManageServices: true,
    });

    expect(screen.getByText(/RouterOS sync active/i)).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /generate random port/i }));

    expect(updateSetting).toHaveBeenCalledTimes(1);
    const patch = updateSetting.mock.calls[0]?.[0] as Partial<AllSetting>;
    expect(patch.webPort).toBeGreaterThanOrEqual(10000);
    expect(patch.webPort).toBeLessThan(60000);
    expect(patch.webPort).not.toBe(2053);
  });

  it('merges trusted proxy CIDR presets without duplicates and resets to default', async () => {
    const updateSetting = vi.fn();

    await renderGeneralTab(updateSetting, {
      trustedProxyCIDRs: '127.0.0.1/32,::1/128,172.17.0.0/16',
    });

    fireEvent.click(screen.getByRole('button', { name: /container bridge/i }));
    expect(updateSetting).toHaveBeenCalledWith({
      trustedProxyCIDRs: '127.0.0.1/32,::1/128,172.17.0.0/16',
    });

    fireEvent.click(screen.getByRole('button', { name: /cloudflare/i }));
    const cfPatch = updateSetting.mock.calls[1]?.[0] as Partial<AllSetting>;
    expect(cfPatch.trustedProxyCIDRs).toContain('173.245.48.0/20');
    expect(cfPatch.trustedProxyCIDRs).toContain('172.17.0.0/16');

    fireEvent.click(screen.getAllByRole('button', { name: /reset default/i })[0]);
    expect(updateSetting).toHaveBeenLastCalledWith({
      trustedProxyCIDRs: '127.0.0.1/32,::1/128',
    });
  });

  it('warns when trustedProxyCIDRs includes wildcard 0.0.0.0/0 or ::/0', async () => {
    const updateSetting = vi.fn();

    await renderGeneralTab(updateSetting, {
      trustedProxyCIDRs: '127.0.0.1/32,0.0.0.0/0',
    });

    expect(screen.getByText(/spoof X-Forwarded-For headers/i)).toBeTruthy();
  });

  it('auto-discovers same-subnet REALITY targets and applies them to realityScanCandidates', async () => {
    const updateSetting = vi.fn();
    const postSpy = vi
      .spyOn(HttpUtil, 'post')
      .mockImplementation(async (url: string, data?: unknown) => {
        if (url === '/panel/api/server/discoverBestRealityTargets') {
          expect(data).toEqual({ mode: 'strict', includeFamous: 'true' });
          return {
            success: true,
            msg: '',
            obj: {
              publicIP: '185.10.20.30',
              subnetCIDR: '185.10.20.0/24',
              source: 'subnet',
              mode: 'strict',
              candidates: ['neighbor1.de:443', 'images.apple.com:443'],
              results: [
                {
                  target: 'neighbor1.de:443',
                  ip: '185.10.20.1',
                  feasible: true,
                  latencyMs: 2,
                  sameSubnet: true,
                },
                {
                  target: 'images.apple.com:443',
                  ip: '185.10.20.2',
                  feasible: true,
                  latencyMs: 4,
                  famous: true,
                },
              ],
            },
          };
        }
        return { success: true, msg: '', obj: { outbounds: [], routing: { balancers: [] } } };
      });

    try {
      await renderGeneralTab(updateSetting, {
        realityScanCandidates: 'www.cloudflare.com:443',
      });

      // Default Verified mode renders a short label plus clear inline explanation.
      expect(screen.getByText(/Verified \(Recommended\)/i)).toBeTruthy();
      expect(screen.getByText(/Best for REALITY stealth/i)).toBeTruthy();

      fireEvent.click(screen.getByRole('button', { name: /auto-discover best/i }));

      expect(await screen.findByText(/185\.10\.20\.0\/24/)).toBeTruthy();
      expect(screen.getByText(/neighbor1\.de:443 · 2ms · \/24/)).toBeTruthy();
      expect(screen.getByText(/images\.apple\.com:443 · 4ms · ★/)).toBeTruthy();

      // Single-target click adds just that target to the existing list.
      fireEvent.click(screen.getByRole('button', { name: /neighbor1\.de:443 · 2ms/i }));
      expect(updateSetting).toHaveBeenCalledWith({
        realityScanCandidates: 'www.cloudflare.com:443,neighbor1.de:443',
      });

      fireEvent.click(screen.getByRole('button', { name: /replace list/i }));
      expect(updateSetting).toHaveBeenLastCalledWith({
        realityScanCandidates: 'neighbor1.de:443,images.apple.com:443',
      });
    } finally {
      postSpy.mockRestore();
    }
  });

  it('benchmarks current REALITY candidates and keeps healthy sorted fastest', async () => {
    const updateSetting = vi.fn();
    const postSpy = vi.spyOn(HttpUtil, 'post').mockImplementation(async (url: string) => {
      if (url === '/panel/api/server/scanRealityTargets') {
        return {
          success: true,
          msg: '',
          obj: [
            { target: 'dl.google.com:443', ip: '142.250.1.1', feasible: true, latencyMs: 8 },
            { target: 'dead.example.com:443', ip: '', feasible: false, latencyMs: 0 },
          ],
        };
      }
      return { success: true, msg: '', obj: { outbounds: [], routing: { balancers: [] } } };
    });

    try {
      await renderGeneralTab(updateSetting, {
        realityScanCandidates: 'dead.example.com:443,dl.google.com:443',
      });

      fireEvent.click(screen.getByRole('button', { name: /test & sort by speed/i }));

      expect(await screen.findByText(/1 of 2 targets are REALITY-feasible/i)).toBeTruthy();
      fireEvent.click(screen.getByRole('button', { name: /keep healthy & sort fastest/i }));
      expect(updateSetting).toHaveBeenCalledWith({
        realityScanCandidates: 'dl.google.com:443',
      });
    } finally {
      postSpy.mockRestore();
    }
  });
});
