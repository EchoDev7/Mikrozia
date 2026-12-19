import { cleanup, fireEvent, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import '@testing-library/jest-dom/vitest';

import { Status } from '@/models/status';
import SystemStrip from '@/pages/index/SystemStrip';
import { renderWithProviders } from './test-utils';

afterEach(() => {
  cleanup();
});

describe('SystemStrip', () => {
  it('renders MikroTik, Container and Network columns without Panel RAM or Threads', () => {
    const status = new Status({
      resourceScope: 'container',
      uptime: 14400,
      appStats: { mem: 125829120, threads: 32, uptime: 95 },
      publicIP: { ipv4: '203.0.113.10', ipv6: '2001:db8::10' },
      network: {
        containerIP: '172.16.10.2',
        containerGateway: '172.16.10.1',
        routerWANGateway: '203.0.113.1',
        routerWANIface: 'ether1',
      },
    });
    const onToggleIp = vi.fn();

    const { container } = renderWithProviders(
      <SystemStrip status={status} showIp={false} onToggleIp={onToggleIp} />,
    );

    const cells = container.querySelectorAll('.ov-strip-cell');
    // MikroTik, Container, Network.
    expect(cells).toHaveLength(3);

    expect(screen.getByText('MikroTik')).toBeInTheDocument();
    expect(screen.getAllByText('Container').length).toBeGreaterThanOrEqual(1);
    expect(screen.getByText('Network')).toBeInTheDocument();
    expect(screen.getByText(/Panel Uptime/i)).toBeInTheDocument();
    expect(screen.getByText(/CT:/)).toBeInTheDocument();
    expect(screen.getByText('172.16.10.2')).toBeInTheDocument();
    expect(screen.getByText('203.0.113.10')).toBeInTheDocument();
    expect(screen.getByText('2001:db8::10')).toBeInTheDocument();
    expect(screen.getByText('203.0.113.1 · ether1')).toBeInTheDocument();

    expect(screen.queryByText('Panel')).toBeNull();
    expect(screen.queryByText('Threads')).toBeNull();
    expect(screen.queryByText('32')).toBeNull();
    expect(screen.queryByText('120.00 MB')).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: 'Toggle visibility of the IP' }));
    expect(onToggleIp).toHaveBeenCalledTimes(1);
  });
});
