import { fireEvent, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import { AllSetting } from '@/models/setting';
import RouterosNatTab from '@/pages/settings/RouterosNatTab';
import { HttpUtil } from '@/utils';
import { renderWithProviders } from './test-utils';

function renderRouterosTab(
  updateSetting: (patch: Partial<AllSetting>) => void,
  overrides: Partial<AllSetting> = {},
) {
  return renderWithProviders(
    <MemoryRouter initialEntries={['/settings#routeros-nat']}>
      <RouterosNatTab allSetting={new AllSetting(overrides)} updateSetting={updateSetting} />
    </MemoryRouter>,
  );
}

describe('RouterosNatTab', () => {
  it('highlights exact missing required fields when Test Connection is clicked with empty fields', async () => {
    const updateSetting = vi.fn();
    const postSpy = vi.spyOn(HttpUtil, 'post');

    try {
      renderRouterosTab(updateSetting, {
        routerosNatHost: '',
        routerosNatPort: 8728,
        routerosNatUsername: '',
        routerosNatPassword: '',
        hasRouterosNatPassword: false,
      });

      fireEvent.click(screen.getByRole('button', { name: /test connection/i }));

      expect(postSpy).not.toHaveBeenCalled();
      expect(
        await screen.findByText(
          /Please fill in the required fields first: RouterOS API Host, RouterOS API Username, RouterOS API Password/i,
        ),
      ).toBeTruthy();
      expect(screen.getByLabelText(/RouterOS API Host/i).className).toContain(
        'ant-input-status-error',
      );
      expect(screen.getByLabelText(/RouterOS API Username/i).className).toContain(
        'ant-input-status-error',
      );
    } finally {
      postSpy.mockRestore();
    }
  });

  it('shows Saved badge when password is stored and auto-fills Target IP and In-Interface on Test Connection before Save', async () => {
    const updateSetting = vi.fn();
    const postSpy = vi.spyOn(HttpUtil, 'post').mockResolvedValue({
      success: true,
      msg: '',
      obj: {
        identity: 'MikroTik-CHR',
        version: '7.25.2',
        detectedTargetIP: '172.16.10.2',
        detectedWanInterface: 'ether1',
      },
    });

    try {
      renderRouterosTab(updateSetting, {
        routerosNatHost: '172.16.10.1',
        routerosNatPort: 8728,
        routerosNatUsername: 'mikrozia-nat',
        routerosNatPassword: '',
        hasRouterosNatPassword: true,
        routerosNatTargetIP: '',
        routerosNatInInterface: '',
      });

      expect(screen.getByText(/^Saved$/)).toBeTruthy();

      fireEvent.click(screen.getByRole('button', { name: /test connection/i }));

      await waitFor(() => {
        expect(postSpy).toHaveBeenCalledWith(
          '/panel/api/setting/testRouterosNat',
          {
            host: '172.16.10.1',
            port: 8728,
            username: 'mikrozia-nat',
            password: '',
          },
          { silent: true },
        );
      });

      expect(updateSetting).toHaveBeenCalledWith({
        routerosNatTargetIP: '172.16.10.2',
      });
    } finally {
      postSpy.mockRestore();
    }
  });

  it('pre-fills standard RouterOS container defaults and enables Manage Panel & Subscription Ports by default', () => {
    const updateSetting = vi.fn();
    renderRouterosTab(updateSetting);

    expect((screen.getByLabelText(/RouterOS API Host/i) as HTMLInputElement).value).toBe(
      '172.16.10.1',
    );
    expect((screen.getByLabelText(/RouterOS API Username/i) as HTMLInputElement).value).toBe(
      'mikrozia-nat',
    );
    expect(
      (screen.getByRole('textbox', { name: /Container Target IP/i }) as HTMLInputElement).value,
    ).toBe('172.16.10.2');
    expect(screen.getByDisplayValue('[Mikrozia:container] Container')).toBeTruthy();

    const switches = screen.getAllByRole('switch');
    // Second switch is Manage Panel & Subscription Ports (NAT), enabled by default
    expect(switches[1].getAttribute('aria-checked')).toBe('true');
  });

  it('sends unsaved form credentials when Sync All Inbounds is clicked before Save', async () => {
    const updateSetting = vi.fn();
    const postSpy = vi.spyOn(HttpUtil, 'post').mockResolvedValue({
      success: true,
      msg: '',
      obj: { synced: 3, failed: 0 },
    });

    try {
      renderRouterosTab(updateSetting, {
        routerosNatEnable: true,
        routerosNatHost: '172.16.10.1',
        routerosNatPort: 8728,
        routerosNatUsername: 'mikrozia-nat',
        routerosNatPassword: 'secret-pass',
        routerosNatTargetIP: '172.16.10.2',
        routerosNatInInterface: 'ether1',
      });

      fireEvent.click(screen.getByRole('button', { name: /sync all inbounds/i }));

      await waitFor(() => {
        expect(postSpy).toHaveBeenCalledWith(
          '/panel/api/setting/syncRouterosNat',
          {
            host: '172.16.10.1',
            port: 8728,
            username: 'mikrozia-nat',
            password: 'secret-pass',
            targetIP: '172.16.10.2',
            inInterface: 'ether1',
            forceEnable: true,
          },
          { silent: true },
        );
      });
      expect(await screen.findByText(/\(3\)/)).toBeTruthy();
    } finally {
      postSpy.mockRestore();
    }
  });

  it('displays live RouterOS API status bar and formats Managed NAT Rules errors cleanly', async () => {
    const updateSetting = vi.fn();
    const getSpy = vi.spyOn(HttpUtil, 'get').mockImplementation(async (url: string) => {
      if (url === '/panel/api/server/routerosAPIStatus') {
        return {
          success: true,
          msg: '',
          obj: {
            state: 'connected',
            boardName: 'CHR',
            version: '7.25.2',
            checkedAt: 1700000000,
            stale: false,
            cpuHistory: [],
            memHistory: [],
            managedNat: {
              enabled: true,
              state: 'ok',
              ruleCount: 4,
              missingCount: 1,
              orphanCount: 0,
            },
          },
        };
      }
      if (url === '/panel/api/setting/routerosNatRules') {
        return {
          success: false,
          msg: 'failed to read RouterOS NAT rules (invalid_configuration)',
          obj: null,
        };
      }
      return { success: true, msg: '', obj: null };
    });

    try {
      renderRouterosTab(updateSetting, { routerosNatEnable: true });

      expect(await screen.findByText('Connected')).toBeTruthy();
      expect(screen.getByText('CHR · 7.25.2')).toBeTruthy();
      expect(screen.getByText('Managed: 4')).toBeTruthy();
      expect(screen.getByText('Missing: 1')).toBeTruthy();

      fireEvent.click(screen.getByRole('tab', { name: /managed nat rules/i }));

      expect(
        await screen.findByText(
          /Invalid RouterOS API configuration\. Host must be a private IP address/i,
        ),
      ).toBeTruthy();
    } finally {
      getSpy.mockRestore();
    }
  });
});
