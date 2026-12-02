import defaultMdxComponents from 'fumadocs-ui/mdx';
import { Tab, Tabs } from 'fumadocs-ui/components/tabs';
import { Step, Steps } from 'fumadocs-ui/components/steps';
import { createElement, type ComponentProps } from 'react';
import { basePath } from '@/lib/shared';
import { Mermaid } from '@/components/mdx/mermaid';
import { RealityConfigGenerator } from '@/components/tools/reality-config-generator';
import { ShareLinkInspector } from '@/components/tools/share-link-inspector';
import { ReverseProxyGenerator } from '@/components/tools/reverse-proxy-generator';
import { ProtocolWizard } from '@/components/tools/protocol-wizard';
import { OutboundGenerator } from '@/components/tools/outbound-generator';
import { RoutingBuilder } from '@/components/tools/routing-builder';
import { SubscriptionBuilder } from '@/components/tools/subscription-builder';
import { TelegramSetupHelper } from '@/components/tools/telegram-setup-helper';
import { ApiRequestBuilder } from '@/components/tools/api-request-builder';
import { OpenAPIPage } from '@/components/openapi-page';
import type { MDXComponents } from 'mdx/types';

export function getMDXComponents(components?: MDXComponents) {
  const DefaultImg = defaultMdxComponents.img;
  return {
    ...defaultMdxComponents,
    img: ({ src, alt, className, ...props }: ComponentProps<'img'>) => {
      const resolvedSrc =
        typeof src === 'string' &&
        src.startsWith('/') &&
        basePath &&
        !src.startsWith(`${basePath}/`)
          ? `${basePath}${src}`
          : src;
      if (DefaultImg) {
        return (
          <DefaultImg
            src={resolvedSrc}
            alt={alt ?? ''}
            className={className ?? 'my-4 rounded-xl border border-fd-border shadow-sm'}
            {...props}
          />
        );
      }
      return createElement('img', {
        src: resolvedSrc,
        alt: alt ?? '',
        className: className ?? 'my-4 rounded-xl border border-fd-border shadow-sm',
        ...props,
      });
    },
    Tab,
    Tabs,
    Step,
    Steps,
    Mermaid,
    RealityConfigGenerator,
    ShareLinkInspector,
    ReverseProxyGenerator,
    ProtocolWizard,
    OutboundGenerator,
    RoutingBuilder,
    SubscriptionBuilder,
    TelegramSetupHelper,
    ApiRequestBuilder,
    OpenAPIPage,
    ...components,
  } satisfies MDXComponents;
}

export const useMDXComponents = getMDXComponents;

declare global {
  type MDXProvidedComponents = ReturnType<typeof getMDXComponents>;
}
