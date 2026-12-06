import { Divider, Tag, Tooltip, Typography } from 'antd';
import { useTranslation } from 'react-i18next';

import { REMARK_VARIABLES, REMARK_VAR_GROUPS, wrapToken } from '@/lib/remark/remarkVariables';
import type { RemarkVar } from '@/lib/remark/remarkVariables';
import { activateOnKey } from '@/utils/a11y';

export interface RemarkTemplateOption {
  label: string;
  value: string;
}

interface RemarkVarPickerProps {
  /** Called with the bare token (e.g. "EMAIL") when a chip is clicked. */
  onPick: (token: string) => void;
  /** Called with raw text to insert at caret (e.g. Persian/English ready phrases). */
  onPickText?: (text: string) => void;
  /** Called with a full ready-made template to replace the entire field value. */
  onPickTemplate?: (template: string) => void;
  variables?: RemarkVar[];
  phrases?: readonly string[];
  templates?: readonly RemarkTemplateOption[];
}

/**
 * RemarkVarPicker is the grouped, tooltipped chip list of {{VAR}} tokens used by
 * the global remark-template field, with optional ready-to-insert phrases and
 * full template presets inside the popover.
 */
export default function RemarkVarPicker({
  onPick,
  onPickText,
  onPickTemplate,
  variables = REMARK_VARIABLES,
  phrases,
  templates,
}: RemarkVarPickerProps) {
  const { t } = useTranslation();
  return (
    <div style={{ maxWidth: 480, maxHeight: 'min(70vh, 640px)', overflowY: 'auto' }}>
      <Typography.Paragraph type="secondary" style={{ fontSize: 12, marginBottom: 8 }}>
        {t('pages.hosts.remarkVars.intro')}
      </Typography.Paragraph>
      {REMARK_VAR_GROUPS.filter((group) => variables.some((v) => v.group === group)).map(
        (group) => (
          <div key={group} style={{ marginBottom: 8 }}>
            <div
              style={{
                fontSize: 11,
                fontWeight: 600,
                textTransform: 'uppercase',
                opacity: 0.6,
                marginBottom: 4,
              }}
            >
              {t(`pages.hosts.remarkVars.groups.${group}`)}
            </div>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
              {variables
                .filter((v) => v.group === group)
                .map((v) => (
                  <Tooltip key={v.token} title={t(`pages.hosts.remarkVars.desc${v.token}`)}>
                    <Tag
                      role="button"
                      tabIndex={0}
                      onClick={() => onPick(v.token)}
                      onKeyDown={activateOnKey(() => onPick(v.token))}
                      style={{ cursor: 'pointer', margin: 0, fontFamily: 'monospace' }}
                    >
                      {wrapToken(v.token)}
                    </Tag>
                  </Tooltip>
                ))}
            </div>
          </div>
        ),
      )}

      {phrases && phrases.length > 0 && onPickText && (
        <>
          <Divider style={{ margin: '8px 0' }} />
          <div style={{ marginBottom: 8 }}>
            <div
              style={{
                fontSize: 11,
                fontWeight: 600,
                opacity: 0.68,
                marginBottom: 4,
              }}
            >
              {t('pages.hosts.remarkVars.phrasesTitle')}
            </div>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
              {phrases.map((phrase) => (
                <Tag
                  key={phrase}
                  color="blue"
                  role="button"
                  tabIndex={0}
                  onClick={() => onPickText(phrase)}
                  onKeyDown={activateOnKey(() => onPickText(phrase))}
                  style={{ cursor: 'pointer', margin: 0 }}
                >
                  {phrase}
                </Tag>
              ))}
            </div>
          </div>
        </>
      )}

      {templates && templates.length > 0 && onPickTemplate && (
        <>
          <Divider style={{ margin: '8px 0' }} />
          <div>
            <div
              style={{
                fontSize: 11,
                fontWeight: 600,
                opacity: 0.68,
                marginBottom: 6,
              }}
            >
              {t('pages.hosts.remarkVars.templatesTitle')}
            </div>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              {templates.map((item) => {
                const isRtl = /[\u0600-\u06FF]/.test(item.value);
                return (
                  <div
                    key={item.value}
                    role="button"
                    tabIndex={0}
                    onClick={() => onPickTemplate(item.value)}
                    onKeyDown={activateOnKey(() => onPickTemplate(item.value))}
                    style={{
                      cursor: 'pointer',
                      padding: '6px 8px',
                      borderRadius: 6,
                      border: '1px solid var(--ant-color-border-secondary, rgba(128,128,128,0.22))',
                      background: 'var(--color-bg-subtle, rgba(128,128,128,0.06))',
                    }}
                  >
                    <div style={{ fontSize: 11, fontWeight: 600, opacity: 0.78, marginBottom: 2 }}>
                      {item.label}
                    </div>
                    <div
                      dir={isRtl ? 'rtl' : 'ltr'}
                      style={{
                        fontSize: 12,
                        fontFamily: isRtl ? 'inherit' : 'monospace',
                        unicodeBidi: 'isolate',
                        textAlign: isRtl ? 'right' : 'left',
                        wordBreak: 'break-word',
                      }}
                    >
                      {item.value}
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        </>
      )}
    </div>
  );
}
