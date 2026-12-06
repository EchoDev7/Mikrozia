import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  Alert,
  Button,
  Input,
  Modal,
  Segmented,
  Select,
  Space,
  Switch,
  Tabs,
  Tag,
  Typography,
  message,
} from 'antd';
import {
  AppstoreOutlined,
  BgColorsOutlined,
  CodeOutlined,
  CrownOutlined,
  DeleteOutlined,
  DesktopOutlined,
  DownloadOutlined,
  EditOutlined,
  EyeOutlined,
  MobileOutlined,
  PictureOutlined,
  PlusOutlined,
  ReloadOutlined,
  SlidersOutlined,
  StarFilled,
  StarOutlined,
  UndoOutlined,
  UploadOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { HttpUtil } from '@/utils';
import {
  ACCENT_COLORS,
  BUILDER_PRESETS,
  DEFAULT_RECOMMENDED_APPS,
  LOGO_EMOJIS,
  buildSubThemeHtml,
  extractBuilderConfigFromHtml,
  getDefaultGuideTips,
  type BuilderConfig,
  type BuilderStyle,
  type ClientOS,
  type RecommendedApp,
} from './subThemeGenerator';

export interface SubThemeInfo {
  name: string;
  path: string;
  fileName: string;
  sizeBytes: number;
  updatedAt: number;
}

interface SubThemeListResponse {
  rootDir: string;
  themes: SubThemeInfo[];
}

interface SubThemeManagerProps {
  value: string;
  onChange: (nextDir: string) => void;
}

function sanitizeThemeName(raw: string): string {
  const cleaned = raw
    .toLowerCase()
    .replace(/\.html?$/i, '')
    .replace(/[^a-z0-9_-]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 48);
  return /^[a-z0-9]/.test(cleaned) ? cleaned : `theme-${cleaned || 'custom'}`;
}

const CUSTOM_PATH_OPTION = '__custom__';

export default function SubThemeManager({ value, onChange }: SubThemeManagerProps) {
  const { t, i18n } = useTranslation();
  const [messageApi, messageContextHolder] = message.useMessage();
  const [modal, modalContextHolder] = Modal.useModal();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const logoFileInputRef = useRef<HTMLInputElement>(null);

  const [themes, setThemes] = useState<SubThemeInfo[]>([]);
  const [loadingList, setLoadingList] = useState(false);
  const [customPathMode, setCustomPathMode] = useState(false);

  const defaultPreset = i18n.language?.startsWith('fa')
    ? BUILDER_PRESETS['aurora-bento']
    : BUILDER_PRESETS['swiss-minimal'];

  const [builderOpen, setBuilderOpen] = useState(false);
  const [controlTab, setControlTab] = useState<'design' | 'branding' | 'apps' | 'sections'>(
    'design',
  );
  const [previewPaneMode, setPreviewPaneMode] = useState<'preview' | 'code'>('preview');
  const [viewportMode, setViewportMode] = useState<'mobile' | 'desktop'>('mobile');
  const [selectedAppOs, setSelectedAppOs] = useState<ClientOS>('android');
  const [themeName, setThemeName] = useState(defaultPreset.name);
  const [builderConfig, setBuilderConfig] = useState<BuilderConfig>(() => defaultPreset.config);
  const [htmlCode, setHtmlCode] = useState(() => buildSubThemeHtml(defaultPreset.config));
  const [previewHtml, setPreviewHtml] = useState('');
  const [previewError, setPreviewError] = useState('');
  const [previewLoading, setPreviewLoading] = useState(false);
  const [savingTheme, setSavingTheme] = useState(false);

  const fetchThemes = useCallback(async () => {
    setLoadingList(true);
    try {
      const res = await HttpUtil.get<SubThemeListResponse>('/panel/api/setting/subThemes');
      if (res.success && res.obj?.themes) {
        setThemes(res.obj.themes);
      }
    } finally {
      setLoadingList(false);
    }
  }, []);

  useEffect(() => {
    let active = true;
    void HttpUtil.get<SubThemeListResponse>('/panel/api/setting/subThemes').then((res) => {
      if (active && res.success && res.obj?.themes) {
        setThemes(res.obj.themes);
      }
    });
    return () => {
      active = false;
    };
  }, []);

  const normalizedValue = (value || '').trim();
  const matchedTheme = useMemo(
    () =>
      themes.find(
        (th) =>
          th.path === normalizedValue ||
          th.path.replace(/\/+$/, '') === normalizedValue.replace(/\/+$/, ''),
      ),
    [themes, normalizedValue],
  );

  const selectValue = useMemo(() => {
    if (customPathMode) return CUSTOM_PATH_OPTION;
    if (!normalizedValue) return '';
    if (matchedTheme) return matchedTheme.path;
    return CUSTOM_PATH_OPTION;
  }, [customPathMode, normalizedValue, matchedTheme]);

  const runPreview = useCallback(async (html: string, lang: 'fa' | 'en') => {
    setPreviewLoading(true);
    setPreviewError('');
    try {
      const res = await HttpUtil.post<{ renderedHtml: string }>(
        '/panel/api/setting/subThemes/preview',
        { html, lang },
        { silent: true },
      );
      if (res.success && res.obj?.renderedHtml) {
        setPreviewHtml(res.obj.renderedHtml);
      } else {
        setPreviewError(res.msg || 'Preview failed');
      }
    } finally {
      setPreviewLoading(false);
    }
  }, []);

  // Auto-refresh live preview with a short debounce whenever builder modal is open and HTML changes.
  useEffect(() => {
    if (!builderOpen) return;
    const lang: 'fa' | 'en' = builderConfig.dir === 'rtl' ? 'fa' : 'en';
    const timer = window.setTimeout(() => {
      void runPreview(htmlCode, lang);
    }, 280);
    return () => window.clearTimeout(timer);
  }, [builderOpen, htmlCode, builderConfig.dir, runPreview]);

  const openVisualBuilder = () => {
    const preset = i18n.language?.startsWith('fa')
      ? BUILDER_PRESETS['aurora-bento']
      : BUILDER_PRESETS['swiss-minimal'];
    setThemeName(preset.name);
    setBuilderConfig(preset.config);
    const generated = buildSubThemeHtml(preset.config);
    setHtmlCode(generated);
    setControlTab('design');
    setPreviewPaneMode('preview');
    setBuilderOpen(true);
  };

  const openExistingTheme = async (targetPane: 'preview' | 'code') => {
    if (!matchedTheme) return;
    const res = await HttpUtil.get<{ name: string; path: string; html: string }>(
      `/panel/api/setting/subThemes/content?name=${encodeURIComponent(matchedTheme.name)}`,
    );
    if (res.success && res.obj) {
      setThemeName(res.obj.name);
      setHtmlCode(res.obj.html);
      const parsed = extractBuilderConfigFromHtml(res.obj.html);
      if (parsed) {
        setBuilderConfig(parsed);
      }
      setControlTab('design');
      setPreviewPaneMode(targetPane);
      setBuilderOpen(true);
    }
  };

  const updateBuilderConfig = (patch: Partial<BuilderConfig>) => {
    setBuilderConfig((prev) => {
      const next = { ...prev, ...patch };
      setHtmlCode(buildSubThemeHtml(next));
      return next;
    });
  };

  const handleApplyPreset = (presetKey: keyof typeof BUILDER_PRESETS) => {
    const preset = BUILDER_PRESETS[presetKey];
    setThemeName(preset.name);
    setBuilderConfig(preset.config);
    setHtmlCode(buildSubThemeHtml(preset.config));
  };

  const updateApp = (id: string, patch: Partial<RecommendedApp>) => {
    const nextApps = builderConfig.apps.map((app) => (app.id === id ? { ...app, ...patch } : app));
    updateBuilderConfig({ apps: nextApps });
  };

  const addCustomApp = () => {
    const newApp: RecommendedApp = {
      id: `${selectedAppOs}-custom-${Date.now()}`,
      os: selectedAppOs,
      name: 'Custom App',
      downloadUrl: 'https://',
      importUrlTemplate: 'happ://add/{{SUB_URL}}',
      enabled: true,
    };
    updateBuilderConfig({ apps: [...builderConfig.apps, newApp] });
  };

  const removeApp = (id: string) => {
    updateBuilderConfig({ apps: builderConfig.apps.filter((app) => app.id !== id) });
  };

  const resetDefaultApps = () => {
    updateBuilderConfig({ apps: DEFAULT_RECOMMENDED_APPS.map((a) => ({ ...a })) });
  };

  const handleUploadFile = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file) return;
    if (file.size > 512 * 1024) {
      messageApi.error(t('pages.settings.subThemeFileTooLarge'));
      return;
    }
    const reader = new FileReader();
    reader.onload = () => {
      const content = typeof reader.result === 'string' ? reader.result : '';
      setThemeName(sanitizeThemeName(file.name));
      setHtmlCode(content);
      const parsed = extractBuilderConfigFromHtml(content);
      if (parsed) setBuilderConfig(parsed);
      setPreviewPaneMode('code');
      setBuilderOpen(true);
    };
    reader.readAsText(file);
  };

  const handleUploadLogo = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file) return;
    if (file.size > 2 * 1024 * 1024) {
      messageApi.error(t('pages.settings.subThemeLogoTooLarge'));
      return;
    }
    const reader = new FileReader();
    reader.onload = () => {
      const dataUrl = typeof reader.result === 'string' ? reader.result : '';
      if (!dataUrl) return;
      // SVG can be stored directly if compact; raster images get resized cleanly to max 128x128
      if (file.type === 'image/svg+xml') {
        if (dataUrl.length > 64 * 1024) {
          messageApi.error(t('pages.settings.subThemeLogoTooLarge'));
          return;
        }
        updateBuilderConfig({ logoUrl: dataUrl });
        return;
      }
      const img = new Image();
      img.onload = () => {
        const maxSide = 128;
        const scale = Math.min(1, maxSide / Math.max(img.width || 1, img.height || 1));
        const w = Math.max(1, Math.round((img.width || maxSide) * scale));
        const h = Math.max(1, Math.round((img.height || maxSide) * scale));
        const canvas = document.createElement('canvas');
        canvas.width = w;
        canvas.height = h;
        const ctx = canvas.getContext('2d');
        if (!ctx) {
          updateBuilderConfig({ logoUrl: dataUrl });
          return;
        }
        ctx.drawImage(img, 0, 0, w, h);
        const compressed = canvas.toDataURL('image/png');
        updateBuilderConfig({ logoUrl: compressed });
      };
      img.onerror = () => {
        messageApi.error(t('somethingWentWrong'));
      };
      img.src = dataUrl;
    };
    reader.readAsDataURL(file);
  };

  const handleSaveAndActivate = async () => {
    const cleanName = sanitizeThemeName(themeName);
    setSavingTheme(true);
    try {
      const res = await HttpUtil.post<SubThemeInfo>(
        '/panel/api/setting/subThemes/save',
        { name: cleanName, html: htmlCode },
        { silent: true },
      );
      if (!res.success || !res.obj) {
        setPreviewError(res.msg || t('somethingWentWrong'));
        messageApi.error(res.msg || t('somethingWentWrong'));
        return;
      }
      await fetchThemes();
      setCustomPathMode(false);
      onChange(res.obj.path);
      setBuilderOpen(false);
      messageApi.success(t('pages.settings.subThemeSaved', { name: res.obj.name }));
    } finally {
      setSavingTheme(false);
    }
  };

  const handleDeleteTheme = () => {
    if (!matchedTheme) return;
    modal.confirm({
      title: t('pages.settings.subThemeDeleteConfirmTitle', { name: matchedTheme.name }),
      content: t('pages.settings.subThemeDeleteConfirmDesc'),
      okType: 'danger',
      onOk: async () => {
        const res = await HttpUtil.post<{ deletedPath: string }>(
          '/panel/api/setting/subThemes/delete',
          { name: matchedTheme.name },
        );
        if (res.success) {
          onChange('');
          setCustomPathMode(false);
          await fetchThemes();
          messageApi.success(t('pages.settings.subThemeDeleted', { name: matchedTheme.name }));
        }
      },
    });
  };

  const handleDownloadHtml = () => {
    const blob = new Blob([htmlCode], { type: 'text/html;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `${sanitizeThemeName(themeName)}-index.html`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const osApps = builderConfig.apps.filter((a) => a.os === selectedAppOs);

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '100%' }}>
      {messageContextHolder}
      {modalContextHolder}
      <input
        ref={fileInputRef}
        type="file"
        accept=".html,.htm"
        style={{ display: 'none' }}
        onChange={handleUploadFile}
      />
      <input
        ref={logoFileInputRef}
        type="file"
        accept="image/png,image/jpeg,image/webp,image/gif,image/svg+xml"
        style={{ display: 'none' }}
        onChange={handleUploadLogo}
      />

      <Select
        aria-label={t('pages.settings.subThemeDir')}
        loading={loadingList}
        value={selectValue}
        style={{ width: '100%' }}
        onChange={(v) => {
          if (v === CUSTOM_PATH_OPTION) {
            setCustomPathMode(true);
          } else {
            setCustomPathMode(false);
            onChange(v);
          }
        }}
        options={[
          { value: '', label: t('pages.settings.subThemeDefaultOption') },
          ...themes.map((th) => ({
            value: th.path,
            label: `${th.name} (${Math.max(1, Math.round(th.sizeBytes / 1024))} KB)`,
          })),
          { value: CUSTOM_PATH_OPTION, label: t('pages.settings.subThemeCustomPathOption') },
        ]}
      />

      {selectValue === CUSTOM_PATH_OPTION && (
        <Input
          aria-label={t('pages.settings.subThemeCustomPathInput')}
          dir="ltr"
          style={{ direction: 'ltr', textAlign: 'left' }}
          value={value}
          placeholder="/etc/x-ui/sub_templates/my-theme/"
          onChange={(e) => onChange(e.target.value)}
        />
      )}

      <Space wrap size={6}>
        <Button
          size="small"
          type="primary"
          ghost
          icon={<BgColorsOutlined aria-hidden />}
          onClick={openVisualBuilder}
        >
          {t('pages.settings.subThemeOpenBuilder')}
        </Button>
        <Button
          size="small"
          icon={<UploadOutlined aria-hidden />}
          onClick={() => fileInputRef.current?.click()}
        >
          {t('pages.settings.subThemeUploadBtn')}
        </Button>
        {matchedTheme && (
          <>
            <Button
              size="small"
              icon={<EyeOutlined aria-hidden />}
              onClick={() => void openExistingTheme('preview')}
            >
              {t('pages.settings.subThemePreviewBtn')}
            </Button>
            <Button
              size="small"
              icon={<EditOutlined aria-hidden />}
              onClick={() => void openExistingTheme('preview')}
            >
              {t('edit')}
            </Button>
            <Button
              size="small"
              danger
              icon={<DeleteOutlined aria-hidden />}
              onClick={handleDeleteTheme}
            >
              {t('delete')}
            </Button>
          </>
        )}
      </Space>

      <Modal
        open={builderOpen}
        onCancel={() => setBuilderOpen(false)}
        width="min(1240px, 96vw)"
        style={{ top: 20 }}
        title={t('pages.settings.subThemeBuilderTitle')}
        footer={
          <Space wrap style={{ width: '100%', justifyContent: 'space-between' }}>
            <Button icon={<DownloadOutlined aria-hidden />} onClick={handleDownloadHtml}>
              {t('pages.settings.subThemeDownloadHtml')}
            </Button>
            <Space>
              <Button onClick={() => setBuilderOpen(false)}>{t('cancel')}</Button>
              <Button
                type="primary"
                loading={savingTheme}
                onClick={() => void handleSaveAndActivate()}
              >
                {t('pages.settings.subThemeSaveActivate')}
              </Button>
            </Space>
          </Space>
        }
      >
        <Space orientation="vertical" size={12} style={{ width: '100%' }}>
          <div style={{ display: 'flex', gap: 10, alignItems: 'center', flexWrap: 'wrap' }}>
            <Typography.Text strong style={{ whiteSpace: 'nowrap' }}>
              {t('pages.settings.subThemeNameLabel')}:
            </Typography.Text>
            <Input
              aria-label={t('pages.settings.subThemeNameLabel')}
              dir="ltr"
              style={{ direction: 'ltr', textAlign: 'left', maxWidth: 230 }}
              value={themeName}
              placeholder="aurora-bento"
              onChange={(e) => setThemeName(e.target.value)}
            />
            <Tag color="blue" style={{ marginInlineEnd: 0 }}>
              <span dir="ltr">
                /etc/x-ui/sub_templates/{sanitizeThemeName(themeName)}/index.html
              </span>
            </Tag>
          </div>

          {previewError && <Alert type="error" showIcon title={previewError} />}

          {/* Split-Screen 2026 Studio: Controls side-by-side with Persistent Live Preview */}
          <div
            style={{
              display: 'grid',
              gridTemplateColumns: 'minmax(340px, 1fr) minmax(360px, 1.12fr)',
              gap: 16,
              alignItems: 'start',
            }}
          >
            {/* Left/Start Pane: Visual Controls */}
            <div style={{ maxHeight: '68vh', overflowY: 'auto', paddingInlineEnd: 4 }}>
              <Tabs
                size="small"
                activeKey={controlTab}
                onChange={(k) => setControlTab(k as 'design' | 'branding' | 'apps' | 'sections')}
                items={[
                  {
                    key: 'design',
                    label: (
                      <Space size={4}>
                        <BgColorsOutlined aria-hidden />
                        <span>{t('pages.settings.subThemeTabDesign')}</span>
                      </Space>
                    ),
                    children: (
                      <Space orientation="vertical" size={14} style={{ width: '100%' }}>
                        <div>
                          <Typography.Text
                            type="secondary"
                            style={{ fontSize: 12, display: 'block', marginBottom: 6 }}
                          >
                            {t('pages.settings.subThemeStarterPresets')}:
                          </Typography.Text>
                          <div
                            style={{
                              display: 'grid',
                              gridTemplateColumns: 'repeat(2, minmax(0, 1fr))',
                              gap: 8,
                            }}
                          >
                            {(
                              [
                                ['aurora-bento', 'subThemePresetAurora'],
                                ['swiss-minimal', 'subThemePresetSwiss'],
                                ['cyber-obsidian', 'subThemePresetCyber'],
                                ['compact-mobile', 'subThemePresetCompact'],
                              ] as const
                            ).map(([presetKey, labelKey]) => (
                              <Button
                                key={presetKey}
                                size="small"
                                type={builderConfig.style === presetKey ? 'primary' : 'default'}
                                ghost={builderConfig.style === presetKey}
                                onClick={() => handleApplyPreset(presetKey)}
                              >
                                {t(`pages.settings.${labelKey}`)}
                              </Button>
                            ))}
                          </div>
                        </div>

                        <div>
                          <Typography.Text
                            style={{ fontSize: 12, display: 'block', marginBottom: 4 }}
                          >
                            {t('pages.settings.subThemeFieldStyle')}
                          </Typography.Text>
                          <Segmented
                            block
                            size="small"
                            value={builderConfig.style}
                            onChange={(v) => updateBuilderConfig({ style: v as BuilderStyle })}
                            options={[
                              { value: 'aurora-bento', label: 'Aurora' },
                              { value: 'swiss-minimal', label: 'Minimal' },
                              { value: 'cyber-obsidian', label: 'Cyber' },
                              { value: 'compact-mobile', label: 'Compact' },
                            ]}
                          />
                        </div>

                        <div>
                          <Typography.Text
                            style={{ fontSize: 12, display: 'block', marginBottom: 4 }}
                          >
                            {t('pages.settings.subThemeFieldDirection')}
                          </Typography.Text>
                          <Segmented
                            block
                            size="small"
                            value={builderConfig.dir}
                            onChange={(v) =>
                              updateBuilderConfig({
                                dir: v as 'rtl' | 'ltr',
                                calendar: v === 'rtl' ? 'jalali' : 'gregorian',
                              })
                            }
                            options={[
                              { value: 'rtl', label: 'فارسی (RTL · شمسی)' },
                              { value: 'ltr', label: 'English (LTR · Gregorian)' },
                            ]}
                          />
                        </div>

                        <div>
                          <Typography.Text
                            style={{ fontSize: 12, display: 'block', marginBottom: 6 }}
                          >
                            {t('pages.settings.subThemeFieldAccent')}
                          </Typography.Text>
                          <Space wrap size={8} align="center">
                            {ACCENT_COLORS.map((color) => (
                              <button
                                key={color}
                                type="button"
                                aria-label={color}
                                onClick={() => updateBuilderConfig({ accent: color })}
                                style={{
                                  width: 26,
                                  height: 26,
                                  borderRadius: '50%',
                                  background: color,
                                  cursor: 'pointer',
                                  border:
                                    builderConfig.accent === color
                                      ? '3px solid var(--ant-color-text, #fff)'
                                      : '1px solid rgba(128,128,128,0.4)',
                                }}
                              />
                            ))}
                            <input
                              type="color"
                              aria-label={t('pages.settings.subThemeFieldAccent')}
                              value={builderConfig.accent}
                              onChange={(e) => updateBuilderConfig({ accent: e.target.value })}
                              style={{
                                width: 32,
                                height: 26,
                                padding: 0,
                                border: 'none',
                                background: 'transparent',
                                cursor: 'pointer',
                              }}
                            />
                          </Space>
                        </div>
                      </Space>
                    ),
                  },
                  {
                    key: 'branding',
                    label: (
                      <Space size={4}>
                        <CrownOutlined aria-hidden />
                        <span>{t('pages.settings.subThemeTabBranding')}</span>
                      </Space>
                    ),
                    children: (
                      <Space orientation="vertical" size={10} style={{ width: '100%' }}>
                        <div>
                          <Typography.Text
                            style={{ fontSize: 12, display: 'block', marginBottom: 4 }}
                          >
                            {t('pages.settings.subThemeBrandName')}
                          </Typography.Text>
                          <Input
                            aria-label={t('pages.settings.subThemeBrandName')}
                            value={builderConfig.brandName}
                            onChange={(e) => updateBuilderConfig({ brandName: e.target.value })}
                          />
                        </div>
                        <div>
                          <Typography.Text
                            style={{ fontSize: 12, display: 'block', marginBottom: 4 }}
                          >
                            {t('pages.settings.subThemeBrandTagline')}
                          </Typography.Text>
                          <Input
                            aria-label={t('pages.settings.subThemeBrandTagline')}
                            value={builderConfig.brandTagline}
                            onChange={(e) => updateBuilderConfig({ brandTagline: e.target.value })}
                          />
                        </div>
                        <div>
                          <Typography.Text
                            style={{ fontSize: 12, display: 'block', marginBottom: 4 }}
                          >
                            {t('pages.settings.subThemeLogoBadge')}
                          </Typography.Text>
                          <Space wrap size={6} style={{ marginBottom: 6 }}>
                            {LOGO_EMOJIS.map((em) => (
                              <Button
                                key={em}
                                size="small"
                                type={
                                  builderConfig.logoEmoji === em && !builderConfig.logoUrl
                                    ? 'primary'
                                    : 'default'
                                }
                                ghost={builderConfig.logoEmoji === em && !builderConfig.logoUrl}
                                onClick={() => updateBuilderConfig({ logoEmoji: em, logoUrl: '' })}
                              >
                                {em}
                              </Button>
                            ))}
                            <Button
                              size="small"
                              type="primary"
                              ghost
                              icon={<PictureOutlined aria-hidden />}
                              onClick={() => logoFileInputRef.current?.click()}
                            >
                              {t('pages.settings.subThemeUploadLogoBtn')}
                            </Button>
                            {builderConfig.logoUrl && (
                              <Button
                                size="small"
                                danger
                                icon={<DeleteOutlined aria-hidden />}
                                onClick={() => updateBuilderConfig({ logoUrl: '' })}
                              >
                                {t('pages.settings.subThemeRemoveLogoBtn')}
                              </Button>
                            )}
                          </Space>
                          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                            {builderConfig.logoUrl && (
                              <img
                                src={builderConfig.logoUrl}
                                alt={builderConfig.brandName || 'logo'}
                                style={{
                                  width: 32,
                                  height: 32,
                                  borderRadius: 8,
                                  objectFit: 'cover',
                                  flexShrink: 0,
                                  border:
                                    '1px solid var(--ant-color-border-secondary, rgba(128,128,128,0.3))',
                                }}
                              />
                            )}
                            <Input
                              aria-label={t('pages.settings.subThemeLogoUrl')}
                              dir="ltr"
                              style={{ direction: 'ltr', textAlign: 'left' }}
                              placeholder="https://example.com/logo.png"
                              value={
                                builderConfig.logoUrl.startsWith('data:image/')
                                  ? ''
                                  : builderConfig.logoUrl
                              }
                              onChange={(e) => updateBuilderConfig({ logoUrl: e.target.value })}
                            />
                          </div>
                          {builderConfig.logoUrl.startsWith('data:image/') && (
                            <Typography.Text type="secondary" style={{ fontSize: 11 }}>
                              {t('pages.settings.subThemeLogoUploadedHint')}
                            </Typography.Text>
                          )}
                        </div>
                        <div
                          style={{
                            padding: 10,
                            borderRadius: 10,
                            background: 'var(--color-bg-subtle, rgba(128,128,128,0.07))',
                            display: 'flex',
                            flexDirection: 'column',
                            gap: 8,
                          }}
                        >
                          <Typography.Text strong style={{ fontSize: 12 }}>
                            {t('pages.settings.subThemeRenewalSection')}
                          </Typography.Text>
                          <Input
                            aria-label={t('pages.settings.subThemeRenewalLabel')}
                            placeholder={t('pages.settings.subThemeRenewalLabel')}
                            value={builderConfig.renewalLabel}
                            onChange={(e) => updateBuilderConfig({ renewalLabel: e.target.value })}
                          />
                          <Input
                            aria-label={t('pages.settings.subThemeRenewalUrl')}
                            dir="ltr"
                            style={{ direction: 'ltr', textAlign: 'left' }}
                            placeholder="https://t.me/your_sales_bot"
                            value={builderConfig.renewalUrl}
                            onChange={(e) => updateBuilderConfig({ renewalUrl: e.target.value })}
                          />
                          <Typography.Text type="secondary" style={{ fontSize: 11 }}>
                            {t('pages.settings.subThemeRenewalTip')}
                          </Typography.Text>
                        </div>
                        <div
                          style={{
                            display: 'grid',
                            gridTemplateColumns: 'repeat(2, minmax(0, 1fr))',
                            gap: 8,
                          }}
                        >
                          <div>
                            <Typography.Text
                              style={{ fontSize: 12, display: 'block', marginBottom: 4 }}
                            >
                              {t('pages.settings.subThemeSocialTelegram')}
                            </Typography.Text>
                            <Input
                              aria-label={t('pages.settings.subThemeSocialTelegram')}
                              dir="ltr"
                              style={{ direction: 'ltr', textAlign: 'left' }}
                              placeholder="https://t.me/channel"
                              value={builderConfig.telegramChannelUrl}
                              onChange={(e) =>
                                updateBuilderConfig({ telegramChannelUrl: e.target.value })
                              }
                            />
                          </div>
                          <div>
                            <Typography.Text
                              style={{ fontSize: 12, display: 'block', marginBottom: 4 }}
                            >
                              {t('pages.settings.subThemeSocialInstagram')}
                            </Typography.Text>
                            <Input
                              aria-label={t('pages.settings.subThemeSocialInstagram')}
                              dir="ltr"
                              style={{ direction: 'ltr', textAlign: 'left' }}
                              placeholder="https://instagram.com/..."
                              value={builderConfig.instagramUrl}
                              onChange={(e) =>
                                updateBuilderConfig({ instagramUrl: e.target.value })
                              }
                            />
                          </div>
                        </div>
                        <div>
                          <Typography.Text
                            style={{ fontSize: 12, display: 'block', marginBottom: 4 }}
                          >
                            {t('pages.settings.subThemeSocialWebsite')}
                          </Typography.Text>
                          <Input
                            aria-label={t('pages.settings.subThemeSocialWebsite')}
                            dir="ltr"
                            style={{ direction: 'ltr', textAlign: 'left' }}
                            placeholder="https://yourbrand.com"
                            value={builderConfig.websiteUrl}
                            onChange={(e) => updateBuilderConfig({ websiteUrl: e.target.value })}
                          />
                        </div>
                        <div
                          style={{
                            padding: 10,
                            borderRadius: 10,
                            background: 'var(--color-bg-subtle, rgba(128,128,128,0.07))',
                            display: 'flex',
                            flexDirection: 'column',
                            gap: 8,
                          }}
                        >
                          <Typography.Text strong style={{ fontSize: 12 }}>
                            {t('pages.settings.subThemeCustomContactSection')}
                          </Typography.Text>
                          <Input
                            aria-label={t('pages.settings.subThemeCustomContactLabel')}
                            placeholder={t('pages.settings.subThemeCustomContactLabelPlaceholder')}
                            value={builderConfig.customContactLabel}
                            onChange={(e) =>
                              updateBuilderConfig({ customContactLabel: e.target.value })
                            }
                          />
                          <Input
                            aria-label={t('pages.settings.subThemeCustomContactUrl')}
                            dir="ltr"
                            style={{ direction: 'ltr', textAlign: 'left' }}
                            placeholder={t('pages.settings.subThemeCustomContactUrlPlaceholder')}
                            value={builderConfig.customContactUrl}
                            onChange={(e) =>
                              updateBuilderConfig({ customContactUrl: e.target.value })
                            }
                          />
                          <Typography.Text type="secondary" style={{ fontSize: 11 }}>
                            {t('pages.settings.subThemeCustomContactTip')}
                          </Typography.Text>
                        </div>
                        <div>
                          <Typography.Text
                            style={{ fontSize: 12, display: 'block', marginBottom: 4 }}
                          >
                            {t('pages.settings.subThemeFooterText')}
                          </Typography.Text>
                          <Input
                            aria-label={t('pages.settings.subThemeFooterText')}
                            value={builderConfig.footerText}
                            onChange={(e) => updateBuilderConfig({ footerText: e.target.value })}
                          />
                        </div>
                      </Space>
                    ),
                  },
                  {
                    key: 'apps',
                    label: (
                      <Space size={4}>
                        <AppstoreOutlined aria-hidden />
                        <span>{t('pages.settings.subThemeTabApps')}</span>
                      </Space>
                    ),
                    children: (
                      <Space orientation="vertical" size={10} style={{ width: '100%' }}>
                        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                          {t('pages.settings.subThemeAppsIntro')}
                        </Typography.Text>
                        <Segmented
                          block
                          size="small"
                          value={selectedAppOs}
                          onChange={(v) => setSelectedAppOs(v as ClientOS)}
                          options={[
                            { value: 'android', label: t('pages.settings.subThemeOsAndroid') },
                            { value: 'ios', label: t('pages.settings.subThemeOsIos') },
                            { value: 'windows', label: t('pages.settings.subThemeOsWindows') },
                            { value: 'macos', label: t('pages.settings.subThemeOsMacos') },
                          ]}
                        />
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                          {osApps.map((app) => (
                            <div
                              key={app.id}
                              style={{
                                padding: 10,
                                borderRadius: 10,
                                border:
                                  '1px solid var(--ant-color-border-secondary, rgba(128,128,128,0.22))',
                                background: 'var(--color-bg-subtle, rgba(128,128,128,0.05))',
                                display: 'flex',
                                flexDirection: 'column',
                                gap: 6,
                              }}
                            >
                              <div
                                style={{
                                  display: 'flex',
                                  alignItems: 'center',
                                  justifyContent: 'space-between',
                                  gap: 8,
                                }}
                              >
                                <Input
                                  size="small"
                                  aria-label={`${app.name} name`}
                                  style={{ maxWidth: 180, fontWeight: 600 }}
                                  value={app.name}
                                  onChange={(e) => updateApp(app.id, { name: e.target.value })}
                                />
                                <Space size={6}>
                                  <Button
                                    size="small"
                                    type={app.badge ? 'primary' : 'default'}
                                    ghost={Boolean(app.badge)}
                                    icon={
                                      app.badge ? (
                                        <StarFilled aria-hidden />
                                      ) : (
                                        <StarOutlined aria-hidden />
                                      )
                                    }
                                    onClick={() =>
                                      updateApp(app.id, {
                                        badge: app.badge ? undefined : 'Recommended',
                                      })
                                    }
                                  >
                                    {t('pages.settings.subThemeAppRecommendedBtn')}
                                  </Button>
                                  <Switch
                                    size="small"
                                    aria-label={app.name}
                                    checked={app.enabled}
                                    onChange={(v) => updateApp(app.id, { enabled: v })}
                                  />
                                  <Button
                                    size="small"
                                    type="text"
                                    danger
                                    aria-label={`Delete ${app.name}`}
                                    icon={<DeleteOutlined aria-hidden />}
                                    onClick={() => removeApp(app.id)}
                                  />
                                </Space>
                              </div>
                              {app.enabled && (
                                <>
                                  <Input
                                    size="small"
                                    aria-label={`${app.name} download URL`}
                                    dir="ltr"
                                    style={{ direction: 'ltr', textAlign: 'left' }}
                                    addonBefore={t('pages.settings.subThemeAppDownloadUrl')}
                                    value={app.downloadUrl}
                                    onChange={(e) =>
                                      updateApp(app.id, { downloadUrl: e.target.value })
                                    }
                                  />
                                  <Input
                                    size="small"
                                    aria-label={`${app.name} import link`}
                                    dir="ltr"
                                    style={{
                                      direction: 'ltr',
                                      textAlign: 'left',
                                      fontFamily: 'monospace',
                                    }}
                                    addonBefore={t('pages.settings.subThemeAppImportScheme')}
                                    value={app.importUrlTemplate}
                                    onChange={(e) =>
                                      updateApp(app.id, { importUrlTemplate: e.target.value })
                                    }
                                  />
                                </>
                              )}
                            </div>
                          ))}
                        </div>
                        <Space wrap size={8}>
                          <Button
                            size="small"
                            type="dashed"
                            icon={<PlusOutlined aria-hidden />}
                            onClick={addCustomApp}
                          >
                            {t('pages.settings.subThemeAddCustomApp')}
                          </Button>
                          <Button
                            size="small"
                            type="link"
                            icon={<UndoOutlined aria-hidden />}
                            onClick={resetDefaultApps}
                          >
                            {t('pages.settings.subThemeResetApps')}
                          </Button>
                        </Space>
                      </Space>
                    ),
                  },
                  {
                    key: 'sections',
                    label: (
                      <Space size={4}>
                        <SlidersOutlined aria-hidden />
                        <span>{t('pages.settings.subThemeTabSections')}</span>
                      </Space>
                    ),
                    children: (
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                        {(
                          [
                            ['showAccountInfo', 'subThemeToggleAccount'],
                            ['showOnlineStatus', 'subThemeToggleOnline'],
                            ['showTrafficGauge', 'subThemeToggleTraffic'],
                            ['showExpiry', 'subThemeToggleExpiry'],
                            ['showFormatLinks', 'subThemeToggleFormatLinks'],
                            ['showQrCode', 'subThemeToggleQr'],
                            ['showAnnounce', 'subThemeToggleAnnounce'],
                            ['showApps', 'subThemeToggleApps'],
                            ['showConfigList', 'subThemeToggleConfigs'],
                            ['showConnectionGuide', 'subThemeToggleGuide'],
                            ['showSupportButton', 'subThemeToggleSupport'],
                          ] as const
                        ).map(([field, labelKey]) => (
                          <div
                            key={field}
                            style={{
                              display: 'flex',
                              flexDirection: 'column',
                              gap: 8,
                              padding: '8px 12px',
                              borderRadius: 10,
                              background: 'var(--color-bg-subtle, rgba(128,128,128,0.07))',
                            }}
                          >
                            <div
                              style={{
                                display: 'flex',
                                alignItems: 'center',
                                justifyContent: 'space-between',
                              }}
                            >
                              <span style={{ fontSize: 13 }}>
                                {t(`pages.settings.${labelKey}`)}
                              </span>
                              <Switch
                                size="small"
                                aria-label={t(`pages.settings.${labelKey}`)}
                                checked={builderConfig[field]}
                                onChange={(v) => updateBuilderConfig({ [field]: v })}
                              />
                            </div>
                            {field === 'showAnnounce' && builderConfig.showAnnounce && (
                              <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                                <Input.TextArea
                                  rows={2}
                                  aria-label={t('pages.settings.subThemeCustomAnnounceLabel')}
                                  placeholder={t(
                                    'pages.settings.subThemeCustomAnnouncePlaceholder',
                                  )}
                                  value={builderConfig.customAnnounce}
                                  onChange={(e) =>
                                    updateBuilderConfig({ customAnnounce: e.target.value })
                                  }
                                />
                                <Typography.Text type="secondary" style={{ fontSize: 11 }}>
                                  {t('pages.settings.subThemeCustomAnnounceHint')}
                                </Typography.Text>
                              </div>
                            )}
                            {field === 'showConnectionGuide' &&
                              builderConfig.showConnectionGuide && (
                                <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                                  <Input.TextArea
                                    rows={4}
                                    aria-label={t('pages.settings.subThemeCustomGuideLabel')}
                                    placeholder={t('pages.settings.subThemeCustomGuidePlaceholder')}
                                    value={builderConfig.customGuideText}
                                    onChange={(e) =>
                                      updateBuilderConfig({ customGuideText: e.target.value })
                                    }
                                  />
                                  <div
                                    style={{
                                      display: 'flex',
                                      alignItems: 'center',
                                      justifyContent: 'space-between',
                                      gap: 8,
                                      flexWrap: 'wrap',
                                    }}
                                  >
                                    <Typography.Text type="secondary" style={{ fontSize: 11 }}>
                                      {t('pages.settings.subThemeCustomGuideHint')}
                                    </Typography.Text>
                                    <Button
                                      size="small"
                                      type="link"
                                      style={{ padding: 0, height: 'auto', fontSize: 11 }}
                                      onClick={() =>
                                        updateBuilderConfig({
                                          customGuideText: getDefaultGuideTips(
                                            builderConfig.dir === 'rtl',
                                          ).join('\n'),
                                        })
                                      }
                                    >
                                      {t('pages.settings.subThemeLoadDefaultGuideBtn')}
                                    </Button>
                                  </div>
                                </div>
                              )}
                          </div>
                        ))}
                      </div>
                    ),
                  },
                ]}
              />
            </div>

            {/* Right/End Pane: Persistent Live Preview / HTML Code */}
            <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
              <div
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 8,
                  flexWrap: 'wrap',
                }}
              >
                <Segmented
                  size="small"
                  value={previewPaneMode}
                  onChange={(v) => setPreviewPaneMode(v as 'preview' | 'code')}
                  options={[
                    {
                      value: 'preview',
                      icon: <EyeOutlined aria-hidden />,
                      label: t('pages.settings.subThemeLivePreviewTitle'),
                    },
                    {
                      value: 'code',
                      icon: <CodeOutlined aria-hidden />,
                      label: 'HTML',
                    },
                  ]}
                />
                <Space size={6}>
                  {previewPaneMode === 'preview' && (
                    <Segmented
                      size="small"
                      value={viewportMode}
                      onChange={(v) => setViewportMode(v as 'mobile' | 'desktop')}
                      options={[
                        { value: 'mobile', icon: <MobileOutlined aria-hidden />, label: '390px' },
                        { value: 'desktop', icon: <DesktopOutlined aria-hidden />, label: '100%' },
                      ]}
                    />
                  )}
                  <Button
                    size="small"
                    aria-label={t('pages.settings.subThemeRefreshPreview')}
                    icon={<ReloadOutlined aria-hidden />}
                    loading={previewLoading}
                    onClick={() =>
                      void runPreview(htmlCode, builderConfig.dir === 'rtl' ? 'fa' : 'en')
                    }
                  />
                </Space>
              </div>

              {previewPaneMode === 'preview' ? (
                <div
                  style={{
                    display: 'flex',
                    justifyContent: 'center',
                    alignItems: 'flex-start',
                    padding: viewportMode === 'mobile' ? 12 : 0,
                    borderRadius: 14,
                    background:
                      viewportMode === 'mobile'
                        ? 'var(--color-bg-subtle, rgba(128,128,128,0.10))'
                        : 'transparent',
                    minHeight: 540,
                  }}
                >
                  <iframe
                    title={t('pages.settings.subThemeLivePreviewTitle')}
                    sandbox="allow-scripts"
                    srcDoc={(() => {
                      if (!previewHtml) return '';
                      const nonceEl =
                        typeof document !== 'undefined'
                          ? document.querySelector<HTMLScriptElement>('script[nonce]')
                          : null;
                      const nonce = nonceEl?.nonce || nonceEl?.getAttribute('nonce') || '';
                      if (!nonce) return previewHtml;
                      const safeNonce = nonce.replaceAll('"', '&quot;');
                      return previewHtml.replace(
                        /<script\b(?![^>]*\bnonce=)/gi,
                        `<script nonce="${safeNonce}"`,
                      );
                    })()}
                    style={{
                      width: viewportMode === 'mobile' ? 390 : '100%',
                      maxWidth: '100%',
                      height: 540,
                      border:
                        viewportMode === 'mobile'
                          ? '6px solid #1e293b'
                          : '1px solid var(--ant-color-border-secondary, rgba(128,128,128,0.25))',
                      borderRadius: viewportMode === 'mobile' ? 28 : 12,
                      background: '#0b1020',
                      boxShadow:
                        viewportMode === 'mobile' ? '0 18px 40px -16px rgba(0,0,0,0.65)' : 'none',
                    }}
                  />
                </div>
              ) : (
                <Input.TextArea
                  aria-label="index.html"
                  dir="ltr"
                  style={{
                    direction: 'ltr',
                    textAlign: 'left',
                    fontFamily: 'monospace',
                    fontSize: 12,
                  }}
                  rows={24}
                  value={htmlCode}
                  onChange={(e) => setHtmlCode(e.target.value)}
                />
              )}
            </div>
          </div>
        </Space>
      </Modal>
    </div>
  );
}
