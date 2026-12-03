import Link from 'next/link';
import { ArrowRight, BookOpen, Cpu, HardDrive, Shield } from 'lucide-react';
import { GitHubIcon, TelegramIcon } from '@/components/icons';
import { Logo } from '@/components/logo';
import { Features } from '@/components/home/features';
import { GitHubStatsRow } from '@/components/home/github-stats';
import { getGitHubStats } from '@/lib/github-stats';
import { i18n } from '@/lib/i18n';
import { appName, basePath, productRepoUrl, deepWikiUrl, telegramChannelUrl } from '@/lib/shared';
import { getSiteMessages, type SiteMessages } from '@/lib/site-i18n';

export function generateStaticParams() {
  return i18n.languages.map((lang) => ({ lang }));
}

const PILLAR_ICONS = [HardDrive, Shield, Cpu];
const PILLAR_ACCENTS = ['border-t-brand', 'border-t-brand-crimson', 'border-t-brand-gold'];

export default async function HomePage({ params }: PageProps<'/[lang]'>) {
  const { lang } = await params;
  const prefix = lang === 'en' ? '' : `/${lang}`;
  const m = getSiteMessages(lang);
  const stats = await getGitHubStats();

  return (
    <main className="flex flex-1 flex-col">
      {/* Hero */}
      <section className="relative overflow-hidden border-b">
        {/* Subtle tri-color ambient glow matching the Mikrozia logo (Blue, Crimson, Gold) */}
        <div
          className="pointer-events-none absolute inset-x-0 -top-36 mx-auto h-96 max-w-4xl opacity-35 blur-3xl dark:opacity-25"
          style={{
            background:
              'radial-gradient(circle at 20% 40%, #3E73AD 0%, transparent 55%), radial-gradient(circle at 55% 30%, #D92B4B 0%, transparent 50%), radial-gradient(circle at 82% 50%, #E5B32E 0%, transparent 50%)',
          }}
          aria-hidden
        />
        <div className="relative mx-auto flex w-full max-w-6xl flex-col items-center px-4 pt-14 pb-16 text-center sm:pt-20 sm:pb-24">
          <Logo className="h-12 drop-shadow-sm sm:h-16" />

          <div className="mt-6 inline-flex items-center gap-2 rounded-full border border-brand/30 bg-fd-card/80 px-3.5 py-1 text-xs font-medium text-fd-muted-foreground backdrop-blur-sm">
            <span className="size-2 rounded-full bg-brand-crimson" aria-hidden />
            <span className="size-2 rounded-full bg-brand" aria-hidden />
            <span className="size-2 rounded-full bg-brand-gold" aria-hidden />
            <span>{m.heroBadge}</span>
          </div>

          <h1 className="mt-5 max-w-4xl text-3xl font-bold tracking-tight sm:text-5xl lg:text-[3.25rem] lg:leading-[1.15]">
            <span className="bg-gradient-to-r from-[#213B5E] via-[#B81D3A] to-[#B68414] bg-clip-text text-transparent dark:from-[#F5F0E6] dark:via-[#7FB2EB] dark:to-[#E5B32E]">
              {m.heroTitle}
            </span>
          </h1>

          <p className="mt-4 max-w-2xl text-base leading-relaxed text-fd-muted-foreground sm:text-lg">
            {m.tagline}
          </p>

          <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
            <Link
              href={`${prefix}/docs`}
              className="inline-flex items-center gap-2 rounded-xl bg-fd-primary px-5 py-3 font-medium text-fd-primary-foreground shadow-sm transition-all hover:opacity-90"
            >
              {m.getStarted}
              <ArrowRight className="size-4 rtl:rotate-180" aria-hidden />
            </Link>
            <Link
              href={`${prefix}/docs/guide/installation`}
              className="inline-flex items-center gap-2 rounded-xl border border-brand-crimson/40 bg-brand-crimson/10 px-5 py-3 font-medium text-brand-crimson transition-colors hover:bg-brand-crimson/15"
            >
              {m.installGuide}
            </Link>
            <a
              href={productRepoUrl}
              target="_blank"
              rel="noreferrer noopener"
              className="inline-flex items-center gap-2 rounded-xl border bg-fd-card px-5 py-3 font-medium transition-colors hover:bg-fd-accent hover:text-fd-accent-foreground"
            >
              <GitHubIcon className="size-4" />
              {m.viewOnGitHub}
            </a>
          </div>

          {/* Build-time stats as the initial render; refreshed live on the client. */}
          <GitHubStatsRow
            initial={stats}
            labels={{
              starSingular: m.starSingular,
              stars: m.stars,
              forkSingular: m.forkSingular,
              forks: m.forks,
              latest: m.latest,
            }}
          />

          {/* Product Dashboard Preview */}
          <div className="mt-12 w-full max-w-5xl overflow-hidden rounded-2xl border bg-fd-card shadow-2xl shadow-brand/10">
            <div className="flex items-center justify-between border-b bg-fd-muted/60 px-4 py-2.5 text-xs text-fd-muted-foreground">
              <div className="flex items-center gap-1.5" aria-hidden>
                <span className="size-2.5 rounded-full bg-brand-crimson/85" />
                <span className="size-2.5 rounded-full bg-brand-gold/85" />
                <span className="size-2.5 rounded-full bg-brand/85" />
              </div>
              <span className="font-medium">{m.previewLabel}</span>
              <span className="w-10" aria-hidden />
            </div>
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src={`${basePath}/images/guide/01-overview-dark.png`}
              alt={m.previewLabel}
              width={2880}
              height={1800}
              className="block h-auto w-full"
            />
          </div>
        </div>
      </section>

      {/* Architecture 3-Pillar Strip */}
      <section className="border-b bg-fd-muted/30">
        <div className="mx-auto grid w-full max-w-6xl grid-cols-1 gap-5 px-4 py-12 md:grid-cols-3">
          {m.pillars.map((pillar, idx) => {
            const Icon = PILLAR_ICONS[idx] ?? HardDrive;
            const topBorder = PILLAR_ACCENTS[idx % PILLAR_ACCENTS.length];
            return (
              <div
                key={pillar.title}
                className={`rounded-2xl border border-t-2 ${topBorder} bg-fd-card p-6`}
              >
                <div className="flex items-center gap-3">
                  <Icon className="size-5 shrink-0 text-fd-muted-foreground" aria-hidden />
                  <h2 className="font-semibold text-fd-foreground">{pillar.title}</h2>
                </div>
                <p className="mt-2.5 text-sm leading-relaxed text-fd-muted-foreground">
                  {pillar.description}
                </p>
              </div>
            );
          })}
        </div>
      </section>

      <Features heading={m.featuresHeading} subtitle={m.featuresSubtitle} items={m.features} />

      <Footer prefix={prefix} m={m} />
    </main>
  );
}

function Footer({ prefix, m }: { prefix: string; m: SiteMessages }) {
  return (
    <footer className="border-t bg-fd-muted/20">
      <div className="mx-auto flex w-full max-w-6xl flex-col items-center justify-between gap-4 px-4 py-8 text-sm text-fd-muted-foreground sm:flex-row">
        <div className="inline-flex items-center gap-2">
          <Logo className="h-6" />
          <span>
            {appName} — {m.licenseBefore}
            <a
              href={`${productRepoUrl}/blob/main/LICENSE`}
              className="underline hover:text-fd-foreground"
            >
              GPL-3.0
            </a>
            {m.licenseAfter}
          </span>
        </div>
        <nav className="flex items-center gap-4">
          <Link href={`${prefix}/docs`} className="hover:text-fd-foreground">
            {m.docs}
          </Link>
          <a
            href={productRepoUrl}
            className="inline-flex items-center gap-1.5 hover:text-fd-foreground"
          >
            <GitHubIcon className="size-4" />
            GitHub
          </a>
          <a
            href={deepWikiUrl}
            target="_blank"
            rel="noreferrer noopener"
            className="inline-flex items-center gap-1.5 hover:text-fd-foreground"
          >
            <BookOpen className="size-4" />
            DeepWiki
          </a>
          <a
            href={telegramChannelUrl}
            target="_blank"
            rel="noreferrer noopener"
            className="inline-flex items-center gap-1.5 hover:text-fd-foreground"
          >
            <TelegramIcon className="size-4" />
            Telegram
          </a>
        </nav>
      </div>
    </footer>
  );
}
