import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import RouterosUpdatePane from '@/pages/settings/RouterosUpdatePane';
import { HttpUtil } from '@/utils';
import { renderWithProviders } from './test-utils';

const baseContainer = {
  id: '*1',
  name: 'mikrozia',
  tag: 'echodev7/mikrozia:v2.5.0-mikrozia',
  remoteImage: 'echodev7/mikrozia:v2.5.0-mikrozia',
  interface: 'veth-mikrozia',
  rootDir: 'containers/mikrozia/root',
  mountlists: 'MIKROZIA_DATA,MIKROZIA_CERT',
  envlist: 'MIKROZIA_ENV',
  dns: '1.1.1.1',
  memoryHigh: '512M',
  memoryMax: '1024M',
  status: 'running',
  comment: '[Mikrozia:container] Container',
};

describe('RouterosUpdatePane', () => {
  it('shows extracting banner and locks Cutover + Cleanup Previous while Step 1 is extracting', async () => {
    const getSpy = vi.spyOn(HttpUtil, 'get').mockResolvedValue({
      success: true,
      msg: '',
      obj: {
        currentVersion: 'v2.5.0-mikrozia',
        latestVersion: 'v2.6.0-mikrozia',
        updateAvailable: true,
        routerosState: 'ok',
        freeHddSpace: 1024 * 1024 * 1024,
        totalHddSpace: 2 * 1024 * 1024 * 1024,
        currentContainer: baseContainer,
        stagedContainer: { ...baseContainer, id: '*2', status: 'extracting' },
        previous: [{ ...baseContainer, id: '*0', status: 'stopped' }],
      },
    });

    try {
      renderWithProviders(<RouterosUpdatePane />);

      expect(
        await screen.findByText(/Step 1 in progress: Downloading & extracting on RouterOS/i),
      ).toBeTruthy();
      expect(
        (screen.getByRole('button', { name: /Activate New Version/i }) as HTMLButtonElement)
          .disabled,
      ).toBe(true);
      expect(
        (screen.getByRole('button', { name: /Remove Previous Container/i }) as HTMLButtonElement)
          .disabled,
      ).toBe(true);
    } finally {
      getSpy.mockRestore();
    }
  });

  it('unlocks Cutover when staged container is ready while keeping Cleanup Previous locked', async () => {
    const getSpy = vi.spyOn(HttpUtil, 'get').mockResolvedValue({
      success: true,
      msg: '',
      obj: {
        currentVersion: 'v2.5.0-mikrozia',
        latestVersion: 'v2.6.0-mikrozia',
        updateAvailable: true,
        routerosState: 'ok',
        freeHddSpace: 1024 * 1024 * 1024,
        totalHddSpace: 2 * 1024 * 1024 * 1024,
        currentContainer: baseContainer,
        stagedContainer: { ...baseContainer, id: '*2', status: 'stopped' },
        previous: [{ ...baseContainer, id: '*0', status: 'stopped' }],
      },
    });

    try {
      renderWithProviders(<RouterosUpdatePane />);

      expect(
        await screen.findByText(/Step 1 complete — Ready to activate the new version/i),
      ).toBeTruthy();
      expect(
        (screen.getByRole('button', { name: /Activate New Version/i }) as HTMLButtonElement)
          .disabled,
      ).toBe(false);
      expect(
        (screen.getByRole('button', { name: /Remove Previous Container/i }) as HTMLButtonElement)
          .disabled,
      ).toBe(true);
    } finally {
      getSpy.mockRestore();
    }
  });
});
