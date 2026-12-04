import { fireEvent, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { Status } from '@/models/status';
import OverviewSetupPopups, {
  resetDismissedSetupTipsForTest,
} from '@/pages/index/OverviewSetupPopups';
import { renderWithProviders } from './test-utils';

describe('OverviewSetupPopups', () => {
  beforeEach(() => {
    resetDismissedSetupTipsForTest();
  });

  it('shows only required RouterOS API and SSL setup boxes with direct navigation buttons', () => {
    const onNavigate = vi.fn();

    renderWithProviders(
      <OverviewSetupPopups
        status={new Status()}
        routerosStatus={{
          state: 'not_configured',
          checkedAt: 0,
          stale: false,
          cpuHistory: [],
          memHistory: [],
        }}
        isMobile={false}
        onNavigate={onNavigate}
      />,
    );

    expect(screen.getByText(/Connect MikroTik RouterOS API \(Required\)/i)).toBeTruthy();
    expect(screen.getByText(/Enable HTTPS \(SSL Certificate\)/i)).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /Configure RouterOS/i }));
    expect(onNavigate).toHaveBeenCalledWith('/settings#routeros-nat');

    fireEvent.click(screen.getByRole('button', { name: /Issue SSL Certificate/i }));
    expect(onNavigate).toHaveBeenCalledWith('/settings?sub=certs#general');
  });

  it('persists per-box dismissal in localStorage so dismissed notices stay hidden', () => {
    const onNavigate = vi.fn();
    const { unmount } = renderWithProviders(
      <OverviewSetupPopups
        status={new Status()}
        routerosStatus={{
          state: 'not_configured',
          checkedAt: 0,
          stale: false,
          cpuHistory: [],
          memHistory: [],
        }}
        isMobile={false}
        onNavigate={onNavigate}
      />,
    );

    fireEvent.click(
      screen.getByRole('button', { name: /Dismiss Connect MikroTik RouterOS API \(Required\)/i }),
    );
    expect(screen.queryByText(/Connect MikroTik RouterOS API \(Required\)/i)).toBeNull();
    expect(screen.getByText(/Enable HTTPS \(SSL Certificate\)/i)).toBeTruthy();

    unmount();

    renderWithProviders(
      <OverviewSetupPopups
        status={new Status()}
        routerosStatus={{
          state: 'not_configured',
          checkedAt: 0,
          stale: false,
          cpuHistory: [],
          memHistory: [],
        }}
        isMobile={false}
        onNavigate={onNavigate}
      />,
    );
    expect(screen.queryByText(/Connect MikroTik RouterOS API \(Required\)/i)).toBeNull();
    expect(screen.getByText(/Enable HTTPS \(SSL Certificate\)/i)).toBeTruthy();
  });
});
