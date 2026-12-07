import { useRef } from 'react';
import { Button, Input, Popover, Tooltip } from 'antd';
import type { InputRef } from 'antd';
import type { TextAreaRef } from 'antd/es/input/TextArea';
import { CodeOutlined, UndoOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';

import {
  hasRemarkTokens,
  previewRemark,
  SUBSCRIPTION_METADATA_VARIABLES,
  wrapToken,
} from '@/lib/remark/remarkVariables';
import RemarkVarPicker, { type RemarkTemplateOption } from './RemarkVarPicker';

const RTL_CHAR_RE =
  /[\u0590-\u05FF\u0600-\u06FF\u0750-\u077F\u08A0-\u08FF\uFB50-\uFDFF\uFE70-\uFEFF]/;
const LTR_RUN_RE = /[A-Za-z0-9](?:[A-Za-z0-9._/:@+-]*[A-Za-z0-9%])?/g;

function isolateRtlPreview(text: string): string {
  if (!text || !RTL_CHAR_RE.test(text)) return text;
  if (text.startsWith('\u2067') && text.endsWith('\u2069')) return text;
  const isolated = text
    .replace(LTR_RUN_RE, (tok) => `\u2066${tok}\u2069`)
    .replace(/\|/g, '\u200F|')
    .replace(/\u200F\u200F\|/g, '\u200F|');
  return `\u2067${isolated}\u2069`;
}

interface RemarkTemplateFieldProps {
  // Injected by antd Form.Item:
  value?: string;
  onChange?: (value: string) => void;
  maxLength?: number;
  placeholder?: string;
  multiline?: boolean;
  rows?: number;
  metadataOnly?: boolean;
  defaultValue?: string;
  phrases?: readonly string[];
  templates?: readonly RemarkTemplateOption[];
  dir?: 'ltr' | 'rtl' | 'auto';
  id?: string;
  'aria-label'?: string;
  'aria-labelledby'?: string;
}

/**
 * RemarkTemplateField is a text input augmented with a {{VAR}} template picker
 * (insert-at-caret) and a live, sample-based preview of the expanded result.
 * Used for subscription text fields that support Remark Template variables.
 */
export default function RemarkTemplateField({
  value = '',
  onChange,
  maxLength,
  placeholder,
  multiline = false,
  rows,
  metadataOnly = false,
  defaultValue,
  phrases,
  templates,
  dir,
  id,
  'aria-label': ariaLabel,
  'aria-labelledby': ariaLabelledBy,
}: RemarkTemplateFieldProps) {
  const { t } = useTranslation();
  const inputRef = useRef<InputRef>(null);
  const textAreaRef = useRef<TextAreaRef>(null);
  const variables = metadataOnly ? SUBSCRIPTION_METADATA_VARIABLES : undefined;
  const hasRtlChars = /[\u0600-\u06FF]/.test(value);
  const effectiveDir = dir ?? (multiline ? 'auto' : hasRtlChars ? 'rtl' : 'ltr');
  const showReset = defaultValue !== undefined && value !== defaultValue;

  function getTextElement() {
    if (multiline) {
      return textAreaRef.current?.resizableTextArea?.textArea ?? null;
    }
    return inputRef.current?.input ?? null;
  }

  function insertText(text: string) {
    const el = getTextElement();
    const start = el?.selectionStart ?? value.length;
    const end = el?.selectionEnd ?? value.length;
    const next = value.slice(0, start) + text + value.slice(end);
    onChange?.(maxLength ? next.slice(0, maxLength) : next);
    const caret = start + text.length;
    // The controlled value updates next render; restore the caret after it.
    requestAnimationFrame(() => {
      el?.focus();
      el?.setSelectionRange(caret, caret);
    });
  }

  function insertToken(token: string) {
    insertText(wrapToken(token));
  }

  function applyTemplate(template: string) {
    onChange?.(maxLength ? template.slice(0, maxLength) : template);
  }

  const pickerButton = (
    <Popover
      content={
        <RemarkVarPicker
          onPick={insertToken}
          onPickText={insertText}
          onPickTemplate={applyTemplate}
          variables={variables}
          phrases={phrases}
          templates={templates}
        />
      }
      trigger="click"
      placement="bottomRight"
      title={t('pages.hosts.remarkVars.title')}
    >
      <Tooltip title={t('pages.hosts.remarkVars.title')}>
        <Button
          type="text"
          size="small"
          icon={<CodeOutlined aria-hidden />}
          aria-label={t('pages.hosts.remarkVars.title')}
          style={{ marginInlineEnd: -7 }}
        />
      </Tooltip>
    </Popover>
  );

  const rawPreviewText = hasRemarkTokens(value)
    ? previewRemark(value, variables, metadataOnly) || '—'
    : value.trim() || '';
  const previewText = isolateRtlPreview(rawPreviewText);

  return (
    <div>
      {multiline ? (
        <div style={{ display: 'flex', gap: 8, alignItems: 'flex-start' }}>
          <Input.TextArea
            ref={textAreaRef}
            id={id}
            dir={effectiveDir}
            aria-label={ariaLabel}
            aria-labelledby={ariaLabelledBy}
            value={value}
            maxLength={maxLength}
            placeholder={placeholder}
            rows={rows}
            onChange={(e) => onChange?.(e.target.value)}
          />
          {pickerButton}
        </div>
      ) : (
        <Input
          ref={inputRef}
          id={id}
          dir={effectiveDir}
          style={
            effectiveDir === 'ltr'
              ? { direction: 'ltr', textAlign: 'left' }
              : effectiveDir === 'rtl'
                ? { direction: 'rtl', textAlign: 'right' }
                : undefined
          }
          aria-label={ariaLabel}
          aria-labelledby={ariaLabelledBy}
          value={value}
          maxLength={maxLength}
          placeholder={placeholder}
          onChange={(e) => onChange?.(e.target.value)}
          suffix={pickerButton}
        />
      )}
      {(previewText !== '' || showReset) && (
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 8,
            flexWrap: 'wrap',
            fontSize: 12,
            marginTop: 6,
            padding: '5px 10px',
            borderRadius: 6,
            background: 'var(--color-bg-subtle, rgba(128, 128, 128, 0.07))',
            border: '1px solid var(--ant-color-border-secondary, rgba(128, 128, 128, 0.16))',
          }}
        >
          {previewText !== '' ? (
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: 6,
                flexWrap: 'wrap',
                minWidth: 0,
                flex: 1,
              }}
            >
              <span style={{ opacity: 0.68, whiteSpace: 'nowrap' }}>
                {t('pages.hosts.remarkVars.preview')}:
              </span>
              <span
                dir={hasRtlChars ? 'rtl' : 'ltr'}
                style={{
                  fontFamily: hasRtlChars ? 'inherit' : 'monospace',
                  unicodeBidi: 'isolate',
                  display: 'inline-block',
                  wordBreak: 'break-word',
                }}
              >
                {previewText}
              </span>
            </div>
          ) : (
            <span />
          )}
          {showReset && (
            <Button
              type="link"
              size="small"
              icon={<UndoOutlined aria-hidden />}
              style={{ paddingInline: 4, height: 'auto' }}
              onClick={() => onChange?.(defaultValue)}
            >
              {t('reset')}
            </Button>
          )}
        </div>
      )}
    </div>
  );
}
