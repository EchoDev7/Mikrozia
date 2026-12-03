import {
  Boxes,
  Network,
  Send,
  ShieldCheck,
  TerminalSquare,
  Users,
  type LucideIcon,
} from 'lucide-react';

// Icons and logo-derived accents cycle across Steel Blue, Crimson, and Amber Gold.
const ICONS: LucideIcon[] = [Boxes, ShieldCheck, Users, Network, Send, TerminalSquare];
const ICON_STYLES = [
  'bg-brand/12 text-brand border-brand/25',
  'bg-brand-crimson/12 text-brand-crimson border-brand-crimson/25',
  'bg-brand-gold/12 text-brand-gold border-brand-gold/25',
];

export function Features({
  heading,
  subtitle,
  items,
}: {
  heading: string;
  subtitle: string;
  items: { title: string; description: string }[];
}) {
  return (
    <section className="mx-auto w-full max-w-6xl px-4 py-16 sm:py-24">
      <div className="mx-auto max-w-2xl text-center">
        <h2 className="text-2xl font-bold tracking-tight sm:text-3xl">{heading}</h2>
        <p className="mt-3 text-fd-muted-foreground">{subtitle}</p>
      </div>
      <div className="mt-12 grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3">
        {items.map(({ title, description }, i) => {
          const Icon = ICONS[i] ?? Boxes;
          const badgeStyle = ICON_STYLES[i % ICON_STYLES.length];
          return (
            <div
              key={title}
              className="group rounded-2xl border bg-fd-card p-6 transition-all hover:-translate-y-0.5 hover:border-brand/40 hover:shadow-lg hover:shadow-brand/5"
            >
              <div
                className={`inline-flex size-11 items-center justify-center rounded-xl border ${badgeStyle}`}
              >
                <Icon className="size-6" aria-hidden />
              </div>
              <h3 className="mt-4 font-semibold text-fd-foreground">{title}</h3>
              <p className="mt-2 text-sm leading-relaxed text-fd-muted-foreground">{description}</p>
            </div>
          );
        })}
      </div>
    </section>
  );
}
