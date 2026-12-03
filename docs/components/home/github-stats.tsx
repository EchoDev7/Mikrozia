'use client';

import { useEffect, useState } from 'react';
import { GitFork, Star, Tag } from 'lucide-react';
import { fetchGitHubStats, formatCount, type GitHubStats } from '@/lib/github-stats';

/**
 * Stars / forks / latest-release row. Renders the build-time numbers
 * immediately (no layout shift, works without JS), then swaps in live ones
 * from the GitHub API after hydration.
 */
export function GitHubStatsRow({
  initial,
  labels,
}: {
  initial: GitHubStats;
  labels: {
    starSingular: string;
    stars: string;
    forkSingular: string;
    forks: string;
    latest: string;
  };
}) {
  const [stats, setStats] = useState(initial);

  useEffect(() => {
    let cancelled = false;
    // Plain fetch, no custom headers — keeps the request preflight-free.
    void fetchGitHubStats().then((live) => {
      if (cancelled || !live) return;
      setStats((prev) => ({ ...live, latestVersion: live.latestVersion || prev.latestVersion }));
    });
    return () => {
      cancelled = true;
    };
  }, []);

  const starLabel = stats.stars === 1 ? labels.starSingular : labels.stars;
  const forkLabel = stats.forks === 1 ? labels.forkSingular : labels.forks;

  return (
    <dl className="mt-8 flex flex-wrap items-center justify-center gap-3 text-sm">
      <Stat icon={<Star className="size-4 text-brand-gold" aria-hidden />} label={starLabel}>
        {formatCount(stats.stars)}
      </Stat>
      <Stat icon={<GitFork className="size-4 text-brand" aria-hidden />} label={forkLabel}>
        {formatCount(stats.forks)}
      </Stat>
      <Stat icon={<Tag className="size-4 text-brand-crimson" aria-hidden />} label={labels.latest}>
        {stats.latestVersion}
      </Stat>
    </dl>
  );
}

function Stat({
  icon,
  label,
  children,
}: {
  icon: React.ReactNode;
  label: string;
  children: React.ReactNode;
}) {
  return (
    <div className="inline-flex items-center gap-2 rounded-full border bg-fd-card/80 px-3.5 py-1.5 backdrop-blur-sm">
      {icon}
      <dt className="sr-only">{label}</dt>
      <dd>
        <span className="font-semibold text-fd-foreground">{children}</span>{' '}
        <span aria-hidden className="text-fd-muted-foreground">
          {label}
        </span>
      </dd>
    </div>
  );
}
