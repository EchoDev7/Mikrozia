'use client';

import { useEffect } from 'react';

export function LocaleDocumentSync({
  lang,
  dir,
  fontClassName,
}: {
  lang: string;
  dir: 'ltr' | 'rtl';
  fontClassName: string;
}) {
  useEffect(() => {
    document.documentElement.lang = lang;
    document.documentElement.dir = dir;
    if (fontClassName) {
      document.documentElement.classList.add(fontClassName);
    }
    return () => {
      if (fontClassName) {
        document.documentElement.classList.remove(fontClassName);
      }
    };
  }, [lang, dir, fontClassName]);

  return null;
}
