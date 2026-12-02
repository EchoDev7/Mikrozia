import { Inter, Vazirmatn } from 'next/font/google';
import { RootProvider } from 'fumadocs-ui/provider/next';
import { i18n, localeDirection } from '@/lib/i18n';
import { provider } from '@/lib/i18n-ui';
import SearchDialog from '@/components/search-dialog';
import { LocaleDocumentSync } from '@/components/locale-document-sync';

const inter = Inter({ subsets: ['latin'], display: 'swap' });
const vazirmatn = Vazirmatn({ subsets: ['arabic'], display: 'swap' });

export function generateStaticParams() {
  return i18n.languages.map((lang) => ({ lang }));
}

export default async function LangLayout({ params, children }: LayoutProps<'/[lang]'>) {
  const { lang } = await params;
  const dir = localeDirection(lang);
  const fontClassName = lang === 'fa' ? vazirmatn.className : inter.className;

  return (
    <div dir={dir} lang={lang} className={`${fontClassName} flex min-h-screen flex-col`}>
      <LocaleDocumentSync lang={lang} dir={dir} fontClassName={fontClassName} />
      <RootProvider i18n={provider(lang)} search={{ SearchDialog }} theme={{ enabled: false }}>
        {children}
      </RootProvider>
    </div>
  );
}
