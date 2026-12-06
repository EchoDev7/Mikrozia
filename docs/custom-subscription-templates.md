# Mikrozia Custom Subscription Templates

Mikrozia can render your users' subscription pages from your own custom HTML templates.

## How to use a Custom Template

### Option A: Built-in Visual Page Studio & HTML Upload (Recommended for MikroTik RouterOS)

1. Go to **Settings → Subscription → Profile** in the Mikrozia panel.
2. Under **Subscription Page Theme**, click **Visual Page Builder** to open the split-screen studio:
   - Choose from 4 starter styles (**Aurora Bento**, **Swiss Minimal**, **Cyber Obsidian**, **Compact Mobile**) with live side-by-side Mobile (`390px`) / Desktop preview.
   - Customize your **Branding & Sales** identity: upload a custom logo image (auto-resized and embedded offline) or pick an icon/URL, brand name, tagline, prominent **Renewal / Sales Bot CTA**, social links (Telegram Channel, Instagram, Website — with or without `https://`), **Custom Contact / Messenger** button (WhatsApp, Discord, helpdesk, etc.), and custom footer copyright.
   - Configure **Recommended Apps per OS** (`Android`, `iOS`, `Windows`, `macOS`): toggle the **Recommended** badge on any app, set custom install/download links and one-click subscription import deep links (`{{SUB_URL}}`, `{{CLASH_URL}}`, `{{SUB_URL_B64}}`, `{{TITLE}}`), or add your own custom apps.
   - Toggle and customize end-user VPN info sections: Account ID + Last Seen + Auto-Refresh interval, live online status (`?format=info`), circular SVG traffic gauge with download/upload breakdown, Jalali/Gregorian expiry countdown, Clash/JSON quick-copy buttons, offline QR code, editable announcement banner (or Profile Announce fallback), readable individual server config list, and editable Quick Connection & Troubleshooting Tips.
   - Or click **Upload HTML** to upload your own `index.html`.
3. Click **Save & Activate Theme** — Mikrozia validates your Go `html/template` syntax and saves it automatically under the persistent `/etc/x-ui/sub_templates/<theme-name>/index.html` mount so it survives RouterOS container updates.
4. You can switch between multiple saved themes anytime from the **Subscription Page Theme** dropdown (and re-edit any Studio-built theme visually), then click **Save**.

### Option B: Manual Directory Path (Advanced)

1. Select **Custom directory path (Advanced)** in the **Subscription Page Theme** dropdown under **Settings → Subscription → Profile**.
2. Provide the absolute path to the folder containing your template inside the persistent `/etc/x-ui` RouterOS container mount (e.g. `/etc/x-ui/sub_templates/my-theme/`) so it survives container updates.
3. Save the settings.

> **Note:** Leave the dropdown on **Built-in default page** (empty `subThemeDir`) to use the default built-in subscription page.

## Creating a Template

A custom template must be an HTML file named `index.html` or `sub.html` located within the directory you specified in the settings.
The panel uses standard Go `html/template` to render the subscription page.

### Available Variables

When rendering the template, the following variables are injected into the template context (`{{ .variable }}`):

- `{{ .sId }}`: Subscription ID (UUID).
- `{{ .enabled }}`: Whether the subscription/client is enabled (boolean).
- `{{ .isOnline }}`: Whether the subscription's client has a live connection right now (boolean). Computed from the panel's online-client tracking (local Xray plus any remote nodes) at render time.
- `{{ .download }}`: Formatted download traffic (e.g. "2.5 GB").
- `{{ .upload }}`: Formatted upload traffic.
- `{{ .total }}`: Formatted total traffic limit.
- `{{ .used }}`: Formatted used traffic (download + upload).
- `{{ .remained }}`: Formatted remaining traffic.
- `{{ .expire }}`: Expiration time as an int64 Unix timestamp in **seconds** (`0` means never). Multiply by 1000 for a JavaScript `Date`.
- `{{ .lastOnline }}`: Last online time as an int64 Unix timestamp in **milliseconds** (`0` means never seen).
- `{{ .downloadByte }}`: Download traffic in exact bytes (int64).
- `{{ .uploadByte }}`: Upload traffic in exact bytes (int64).
- `{{ .totalByte }}`: Total traffic limit in exact bytes (int64).
- `{{ .subUrl }}`: The URL of the subscription page.
- `{{ .subJsonUrl }}`: The URL for the JSON configuration of the subscription.
- `{{ .subClashUrl }}`: The URL for the Clash/Mihomo configuration.
- `{{ .subTitle }}`: The subscription title configured in the panel (Subscription → Profile). Useful for page branding/headings. May be empty.
- `{{ .subSupportUrl }}`: The support URL configured in the panel. Useful for a "Contact support" link. May be empty.
- `{{ .links }}`: A list (slice) of string configurations (VMess, VLESS, etc. URLs). You can loop through them using `{{ range .links }} ... {{ end }}`.
- `{{ .emails }}`: A list (slice) of client emails, parallel to `links` — the email at index _i_ owns the link at index _i_. May contain duplicates when one client has several links.
- `{{ .announce }}`: The announcement text configured in the panel (Settings → Subscription → Announce). May be empty.
- `{{ .datepicker }}`: Current calendar format used by the panel (e.g. "gregorian" or "jalali").

## Live Status JSON (`?format=info`)

Every subscription URL also answers `GET <sub URL>?format=info` with the same view-model as JSON —
minus `links`, and with `emails` deduplicated — so a template can poll it and update usage or
online status live without reloading the page:

```json
{
  "sId": "…",
  "enabled": true,
  "isOnline": true,
  "used": "1.2 GB",
  "remained": "8.8 GB",
  "expire": 0,
  "lastOnline": 1735680000000,
  "…": "…"
}
```

Example polling snippet for a template:

```html
<span id="status"></span>
<script>
  async function refreshStatus() {
    const res = await fetch(window.location.pathname + '?format=info');
    if (!res.ok) return;
    const info = await res.json();
    document.getElementById('status').textContent = info.isOnline ? 'Online' : 'Offline';
  }
  refreshStatus();
  setInterval(refreshStatus, 10000);
</script>
```
