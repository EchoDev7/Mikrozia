[English](/README.md) · [فارسی](/README.fa_IR.md) · [مستندات رسمی فارسی](https://echodev7.github.io/Mikrozia/fa/) · [Official Docs (EN)](https://echodev7.github.io/Mikrozia/)

<p align="center">
  <img src="media/mikrozia-readme.svg" alt="Mikrozia" width="300" />
</p>

<h1 align="center">Mikrozia — پنل مدیریت Xray، AmneziaWG و پایش هوشمند سلامت اپراتورها در RouterOS</h1>

<p align="center">
  <strong>یک پنل کنترل مستقل، تغییرناپذیر (Immutable) و چندمعماری برای Xray-core، AmneziaWG و MTProto — طراحی‌شده به‌طور اختصاصی برای MikroTik RouterOS Container (CHR و ARM) به همراه موتور هوشمند <em>Mikrozia Insight (ISP Health)</em>.</strong>
</p>

<p align="center">
  <a href="https://github.com/EchoDev7/Mikrozia/stargazers"><img src="https://img.shields.io/github/stars/EchoDev7/Mikrozia?style=for-the-badge&logo=github&color=f59e0b" alt="GitHub Stars" /></a>
  <a href="https://hub.docker.com/r/echodev7/mikrozia"><img src="https://img.shields.io/docker/pulls/echodev7/mikrozia?style=for-the-badge&logo=docker&color=2496ED" alt="Docker Pulls" /></a>
  <a href="https://github.com/EchoDev7/Mikrozia/releases/latest"><img src="https://img.shields.io/badge/Release-v2.16.10--mikrozia-D92B4B.svg?style=for-the-badge" alt="Release v2.16.10-mikrozia" /></a>
  <a href="https://echodev7.github.io/Mikrozia/fa/"><img src="https://img.shields.io/badge/مستندات-راهنمای%20فارسی-3E73AD.svg?style=for-the-badge&logo=readthedocs&logoColor=white" alt="مستندات فارسی" /></a>
  <a href="https://mikrotik.com"><img src="https://img.shields.io/badge/RouterOS-7.25%2B-E5B32E.svg?style=for-the-badge" alt="RouterOS 7.25+" /></a>
  <a href="https://t.me/Mikrozia"><img src="https://img.shields.io/badge/Telegram-@Mikrozia-26A5E4.svg?style=for-the-badge&logo=telegram&logoColor=white" alt="کانال تلگرام" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPLv3-2EA043.svg?style=for-the-badge" alt="License GPL-3.0" /></a>
</p>

<p align="center">
  <a href="#-ویژگی-شاخص-mikrozia-insight-پایش-هوشمند-سلامت-اپراتورها"><strong>🎯 سلامت اپراتورها (ISP Health)</strong></a> ·
  <a href="https://echodev7.github.io/Mikrozia/fa/docs/guide/installation/">نصب از صفر روی میکروتیک</a> ·
  <a href="https://echodev7.github.io/Mikrozia/fa/docs/panel-guide/">راهنمای کامل پنل</a> ·
  <a href="https://echodev7.github.io/Mikrozia/">English Docs</a> ·
  <a href="https://t.me/mikrozia_bot">ربات پشتیبانی (@mikrozia_bot)</a>
</p>

> **⭐ اگر میکروزیا کارتان را راحت‌تر کرده، با دادن یک ستاره (Star) در گیت‌هاب از پروژه حمایت کنید!** ستاره‌های شما باعث دیده شدن بیشتر پروژه و سرعت گرفتن توسعه قابلیت‌های جدید می‌شود.

<p align="center">
  <a href="https://echodev7.github.io/Mikrozia/fa/">
    <img src="docs/public/images/guide/01-overview-dark.png" alt="داشبورد بومی Mikrozia در RouterOS" width="920" />
  </a>
</p>

---

## 🎯 ویژگی شاخص: Mikrozia Insight (پایش هوشمند سلامت اپراتورها)

**دیگر لازم نیست حدس بزنید کدام پروتکل، پورت یا سرور روی همراه اول، ایرانسل یا مخابرات بهتر کار می‌کند!** موتور داخلی **Mikrozia Insight** (`/panel/isp-health`) تله‌متری زنده را روی **همه اینباندهای فعال** (لوکال و نودهای ریموت) بدون هیچ تغییری در فایروال میکروتیک تحلیل می‌کند:

| ماژول Insight | کارکرد خودکار |
| --- | --- |
| **📊 ماتریس زنده اپراتور × اینباند** | امتیاز سلامت `۰ تا ۱۰۰` برای هر اپراتور و اینباند، **نشانگر روند ۶ ساعت نسبت به ۲۴ ساعت (`▲`/`▼`)**، نوار ۲۴ ساعته سلامت، فریز دوجهته (Freeze Panes)، حالت تمام‌صفحه، فیلتر خودکار اسکنرهای اینترنتی و نمایش **استان‌های ایران**. |
| **🔌 Conntrack خواندنی میکروتیک + Xray + AmneziaWG** | خواندن زنده Conntrack روتر از طریق سشن پایدار API (به‌همراه جایگزین خودکار `/proc/net/nf_conntrack` روی VPSهای لینوکسی) برای تشخیص بلاک UDP (`!seen-reply`)، دراپ SYN، قطع زودهنگام DPI، محدودیت سرعت (Throttling) و پرش کاربر (Switch-Away). |
| **🔎 جست‌وجوی مستقیم بر اساس نام کاربر** | اسم هر کاربر (مثلاً `Mehdi`) را بزنید تا بلافاصله اپراتور، استان، اپ کلاینت (`Happ`، `v2rayNG`، `V2Box`، `Hiddify`)، اینباندهای متصل، حجم مصرفی و قطعی‌های اخیرش را ببینید. |
| **💡 طراح هوشمند کانفیگ پایدار (ساخت تک‌کلیکی)** | پیشنهاد بهترین ترکیب پروتکل، پورت، ترنسپورت، SNI و نود برای کل کاربران و هر اپراتور به همراه **ساخت تک‌کلیکی اینباند** و اتصال اختیاری به گروه کاربری. |
| **📡 رادار پروب و هشدارهای هوشمند** | تشخیص پروب پیش از فیلتر، **فیلترینگ سراسری UDP/QUIC**، **محدودیت سرعت**، تفکیک اختلال سراسری اپراتور از بلاک یک سرور، پینگ گیت‌وی میکروتیک و وضعیت لینک مستر به نودها — با **هشدار هوشمند تلگرام** و **تغییر تک‌کلیکی پورت/SNI**. |
| **⚡ مرتب‌سازی تک‌کلیکی ساب و قرنطینه خودکار** | مرتب‌سازی خودکار لینک اشتراک هر کاربر بر اساس بهترین اینباند روی اپراتور فعلی او، مخفی‌سازی موقت کانفیگ‌های مسدودشده (با حفظ کانفیگ جایگزین) و **شبیه‌ساز زنده ترتیب ساب**. |

---

## تور تصویری پنل

| اینباندها و پروتکل‌ها | کلاینت‌ها، گروه‌ها و HWID |
| :---: | :---: |
| <img src="docs/public/images/guide/02-inbounds-dark.png" alt="اینباندها و پروتکل‌ها" width="440" /> | <img src="docs/public/images/guide/03-clients-dark.png" alt="کلاینت‌ها و HWID" width="440" /> |
| **گواهی‌های SSL / ACME** | **NAT خودکار میکروتیک و آپدیت‌ها** |
| <img src="docs/public/images/guide/04-certificates-dark.png" alt="گواهی‌های ACME" width="440" /> | <img src="docs/public/images/guide/05-routeros-nat-dark.png" alt="NAT خودکار و عیب‌یابی میکروتیک" width="440" /> |

---

## چرا Mikrozia؟

میکروزیا از پایه بر اساس قرارداد **MikroTik RouterOS Container** مهندسی شده است — با **CHR `x86_64`** به‌عنوان پلتفرم مرجع در کنار `arm64/v8` و `arm/v7`. تمامی باینری‌ها هنگام ساخت ایمیج با نسخهٔ ثابت و تأیید Checksum نصب می‌شوند، داده‌های کاربر منحصراً روی مانت‌های دائمی (`/etc/x-ui` و `/root/cert`) ذخیره می‌شوند و یکپارچه‌سازی با RouterOS کاملاً شفاف و اختیاری است.

<p align="center">
  <img src="docs/public/images/guide/mikrozia-architecture.jpg" alt="معماری Mikrozia روی MikroTik RouterOS" width="840" />
</p>

| بخش | امکانات کلیدی در `v2.16.10-mikrozia` |
| --- | --- |
| **Mikrozia Insight (سلامت اپراتورها)** | ماتریس زنده اپراتور × اینباند، روند ۶ساعته (`▲`/`▼`)، جست‌وجوی کاربر، استان‌های ایران، طراح هوشمند کانفیگ، رادار پروب، مرتب‌سازی تک‌کلیکی ساب و قرنطینه خودکار. |
| **پایش بومی RouterOS** | کارت‌های ۲×۳ (`CPU`، `RAM`، `Clients`، `Top Inbounds`، `Storage`، `SSL`)، نمودار زنده ۶۰ ثانیه‌ای `veth` از `/interface/monitor-traffic` و نوار سلامت روتر. |
| **NAT خودکار و عیب‌یابی** | همگام‌سازی اختیاری فقط برای رول‌های `mikrozia:managed:*` به‌همراه شمارنده ترافیک میکروتیک و عیب‌یابی پیش از پرواز دیسک، `Conntrack`، `VETH` و تداخل پورت. |
| **گواهی‌ساز داخلی ACME** | صدور یک‌کلیکی `HTTP-01` (با مدیریت موقت پورت ۸۰) و تمدید خودکار `Cloudflare DNS-01` روی مانت `/root/cert` با تفکیک دامنه پنل و اشتراک. |
| **پروتکل‌های ضد فیلترینگ** | `Xray-core v26.11.9`، `VLESS` (`ML-KEM-768`)، `XHTTP` (`XMUX`)، `REALITY` (+ `Auto-Failover` و اسکنر)، `Hysteria2`، `TUIC v5`، `AmneziaWG` و `MTProto`. |
| **آپدیت بدون SSH و هوش مصنوعی** | آپدیت مستقیم از تب `Updates`، سرور داخلی **MCP** (`/panel/api/mcp`)، محدودیت و مسدودسازی **HWID**، چندنودی `mTLS` و ربات‌های تلگرام و دیسکورد. |

> **مالکیت شبکه:** به‌صورت پیش‌فرض، Mikrozia هیچ رول فایروال، NAT، پورت‌فوروارد، masquerade، مسیریابی یا کنترل دسترسی در RouterOS ایجاد یا تغییر نمی‌دهد. Managed RouterOS NAT و مدیریت موقت پورت 80 برای ACME کاملاً اختیاری بوده و صرفاً محدود به رول‌های برچسب‌دار Mikrozia هستند.

---

## نسخهٔ فعلی

```text
echodev7/mikrozia:v2.16.10-mikrozia
```

ایمیج‌های چندمعماری منتشرشده (ساخته، اجرا و تست‌شده در CI):

| معماری | پلتفرم هدف |
|---|---|
| `linux/amd64` | MikroTik CHR `x86_64` (پلتفرم مرجع) |
| `linux/arm64/v8` | روترهای ARM64 (مانند RB5009، CCR2004، CCR2116، hAP ax²) |
| `linux/arm/v7` | روترهای ARM 32-bit دارای پشتیبانی کانتینر |

Always pin a versioned tag in production instead of `latest`. (در محیط عملیاتی همیشه از تگ نسخه‌دار به جای `latest` استفاده کنید.)

---

## پیش‌نیازها (CHR / RouterOS)

- **RouterOS `7.25.0` یا جدیدتر** (کانال Stable) به همراه پکیج اضافهٔ هم‌نسخهٔ `container`
- فعال بودن **Device Mode** با `container=yes` (نیازمند ریبوت سرد)
- حداقل **2 GiB RAM** و **2 GiB فضای آزاد دیسک** (CHR `x86_64` برای اولین نصب توصیه می‌شود)

---

## نصب سریع (RouterOS 7.25+)

مراحل زیر را در **RouterOS Terminal** یا **WinBox** اجرا کنید. اگر رنج `172.16.10.0/24` یا نام‌های پیش‌فرض قبلاً استفاده شده‌اند، آن‌ها را به‌صورت یکسان در همهٔ دستورات تغییر دهید.

> **در طول نصب به راهنمایی نیاز دارید؟** ربات رسمی تلگرام ما **[@mikrozia_bot](https://t.me/mikrozia_bot)** برای پشتیبانی، عیب‌یابی و اطلاع از نسخه‌های جدید در دسترس است. *(تأییدیهٔ نصب روی CHR خام با شناسهٔ `P1-CHR-01` در گزارش پروژه پیگیری می‌شود؛ پیش از استقرار عملیاتی روی یک CHR تستی بررسی کنید.)*

### ۱. ساخت پوشه‌های دائمی

```routeros
/file/add name=containers type=directory
/file/add name=containers/mikrozia type=directory
/file/add name=containers/mikrozia/data type=directory
/file/add name=containers/mikrozia/cert type=directory
/file/add name=containers/mikrozia/tmp type=directory
```

*(در صورت وجود قبلی هر پوشه، از خط مربوطه صرف‌نظر کنید.)*

### ۲. ساخت Bridge و VETH کانتینر

```routeros
/interface/bridge/add name=br-mikrozia comment="[Mikrozia:container] Bridge"
/ip/address/add address=172.16.10.1/24 interface=br-mikrozia comment="[Mikrozia:container] Gateway"
/interface/veth/add name=veth-mikrozia address=172.16.10.2/24 gateway=172.16.10.1 comment="[Mikrozia:container] VETH"
/interface/bridge/port/add bridge=br-mikrozia interface=veth-mikrozia comment="[Mikrozia:container] Bridge Port"
```

> مطمئن شوید رنج `172.16.10.0/24` از طریق رول NAT (`masquerade`) روتر به اینترنت خروجی دسترسی دارد تا کانتینر بتواند گواهی SSL بگیرد، آپدیت‌ها را چک کند و ترافیک خروجی Xray را ارسال نماید.

### ۳. تنظیم مانت‌های دائمی و متغیرهای ادمین

```routeros
/container/mounts/add list=MIKROZIA_DATA src=containers/mikrozia/data dst="/etc/x-ui" comment="[Mikrozia:container] Data Mount"
/container/mounts/add list=MIKROZIA_CERT src=containers/mikrozia/cert dst="/root/cert" comment="[Mikrozia:container] Cert Mount"
/container/envs/add list=MIKROZIA_ENV key=XUI_PORT value="2053" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=HOME value="/root" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_USERNAME value="YOUR_ADMIN_USERNAME" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_PASSWORD value="YOUR_STRONG_PASSWORD" comment="[Mikrozia:container] Environment"
```

> **نکتهٔ امنیتی:** متغیرهای محیطی کانتینر در RouterOS تنظیمات هستند، نه مخزن امن رمز (Secret Store). هر کسی که به `/container/envs` یا خروجی کانفیگ RouterOS دسترسی داشته باشد می‌تواند آن‌ها را بخواند. `MIKROZIA_ADMIN_USERNAME` و `MIKROZIA_ADMIN_PASSWORD` باید **با هم** تنظیم شوند؛ مقداردهی فقط یکی از آن‌ها مانع اجرای پنل می‌شود. Mikrozia هرگز این مقادیر را در لاگ چاپ یا از طریق API برنمی‌گرداند.

### ۴. دریافت ایمیج و اجرای کانتینر

```routeros
/container/config/set registry-url="https://registry-1.docker.io" tmpdir=containers/mikrozia/tmp
/container/add remote-image="echodev7/mikrozia:v2.16.10-mikrozia" interface=veth-mikrozia root-dir=containers/mikrozia/root-v2.16.10-mikrozia mountlists="MIKROZIA_DATA,MIKROZIA_CERT" envlist=MIKROZIA_ENV dns="1.1.1.1,8.8.8.8" memory-high=512M memory-max=1024M logging=yes start-on-boot=yes comment="[Mikrozia:container] Container"
```

پس از پایان استخراج (extraction)، کانتینر را استارت کنید:

```routeros
/container/print detail
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
```

### ۵. اتصال RouterOS API (ضروری برای عملکرد کامل پنل)

تله‌متری زندهٔ RouterOS (`CPU`، `RAM`، `Uptime` و سرعت دقیق `veth`)، لاگ و ری‌استارت کانتینر، مدیریت خودکار پورت 80 برای SSL، سرویس Managed NAT، عیب‌یابی پیش‌نیازها و آپدیت درون‌پنلی همگی از یک اکانت اختصاصی RouterOS API استفاده می‌کنند.

دستورات زیر را در **RouterOS Terminal** اجرا کنید تا یک کاربر API اختصاصی و محدود به ساب‌نت کانتینر ساخته شود (هرگز روی WAN باز نمی‌شود):

```routeros
/user/group/add name=mikrozia-nat policy=read,write,api,policy,test,ftp
/user/add name=mikrozia-nat group=mikrozia-nat password="YOUR_STRONG_API_PASSWORD"
/ip/service/set api disabled=no port=8728 address=172.16.10.0/24
```

> اگر فایروال `input` روتر شما ترافیک ورودی از `br-mikrozia` را مسدود می‌کند، دسترسی `172.16.10.0/24` به پورت TCP `8728` روتر را مجاز کنید.

### ۶. راه‌اندازی اولیه در پنل

1. پنل را در آدرس `http://<YOUR_ROUTER_IP>:2053` باز کنید (پس از باز کردن دسترسی پورت `2053` در RouterOS) و با `MIKROZIA_ADMIN_USERNAME` و `MIKROZIA_ADMIN_PASSWORD` وارد شوید.
2. به مسیر **Settings → RouterOS → Connection & NAT** بروید و اطلاعات زیر را وارد کنید:
   - **RouterOS API Host:** `172.16.10.1`
   - **API Port:** `8728`
   - **Username:** `mikrozia-nat`
   - **Password:** `YOUR_STRONG_API_PASSWORD`
   - روی **Test Connection** کلیک کنید و سپس **Save** را بزنید *(در صورت تمایل **Managed NAT** را هم فعال کنید تا رول‌های پورت‌فوروارد اینباندها خودکار همگام‌سازی شوند)*.
3. به مسیر **Settings → General → Certificates** بروید و تنها با یک کلیک برای دامنهٔ خود گواهی SSL از Let's Encrypt دریافت کنید (**HTTP-01** با پورت 80 موقت خودکار یا **Cloudflare DNS-01**).

---

## پشتیبانی، جامعه و اطلاع‌رسانی

برای راهنمایی در نصب RouterOS، گواهی SSL، Managed NAT یا اطلاع از نسخه‌های جدید Mikrozia:

- **ربات رسمی تلگرام:** **[@mikrozia_bot](https://t.me/mikrozia_bot)** — پشتیبانی کاربران، راهنمای عیب‌یابی، منابع آموزشی و اعلان انتشار نسخه‌های جدید.
- **مستندات کامل:** [https://echodev7.github.io/Mikrozia/](https://echodev7.github.io/Mikrozia/)
- **راهنمای جامع نصب و عیب‌یابی CHR (فارسی):** [docs/MIKROZIA_CHR_INSTALL_FA.md](docs/MIKROZIA_CHR_INSTALL_FA.md)
- **گزارش باگ و پیشنهاد ویژگی:** [GitHub Issues](https://github.com/EchoDev7/Mikrozia/issues)

---

## قرارداد اجرا (Runtime Contract)

| مورد | مقدار |
|---|---|
| دیتابیس و تنظیمات پنل | `/etc/x-ui` (مانت `MIKROZIA_DATA`) |
| گواهی‌های TLS و وضعیت ACME | `/root/cert` (مانت `MIKROZIA_CERT`) |
| `HOME` | `/root` |
| پورت داخلی پنل | `2053/TCP` |
| پورت داخلی سابسکریپشن | `2096/TCP` |
| ابزارهای فایروال میزبان در ایمیج | ندارد |
| لاگ‌ها | `stdout`/`stderr` ← لاگ کانتینر RouterOS |
| اجرا هنگام بوت | فعال (`start-on-boot=yes`) |
| محدودیت حافظه (`high / max`) | `512M / 1024M` |

مسیر استاندارد گواهی ACME برای `vpn.yourdomain.com`:

```text
/root/cert/vpn.yourdomain.com/fullchain.pem
/root/cert/vpn.yourdomain.com/privkey.pem
```

### چرخهٔ حیات کانتینر و CLI ابزار `x-ui`

#### ورود به شل کانتینر

از طریق **SSH** به روتر میکروتیک متصل شوید یا در **WinBox / WebFig** پنجرهٔ **New Terminal** را باز کرده و دستور زیر را اجرا کنید:

```routeros
/container/shell [find where comment="[Mikrozia:container] Container"]
```

> **نکته:** اگر کامنت کانتینر خود را تغییر داده‌اید، با `/container/print` شمارهٔ آن را (مثلاً `0`) ببینید و با `/container/shell 0` وارد شوید.
> برای خروج از شل کانتینر و بازگشت به RouterOS بدون متوقف کردن میکروزیا، `exit` تایپ کنید یا `Ctrl+D` بزنید.

#### دستورات `x-ui` داخل کانتینر

پس از ورود به شل، با دستور `x-ui` منوی تعاملی (`0–16`) باز می‌شود یا می‌توانید هر زیرفرمان را مستقیم اجرا کنید:

| دستور | عملکرد در RouterOS Container |
|---|---|
| `x-ui` | باز کردن منوی تعاملی مدیریت (`0–16`: تنظیمات، پورت/مسیر، ری‌لود/ری‌استارت، وضعیت، لاگ‌ها، گواهی‌های TLS/ACME، ابزارهای دیتابیس) |
| `x-ui version` | نمایش نسخهٔ در حال اجرای Mikrozia |
| `x-ui status` | نمایش وضعیت اجرای پنل و هستهٔ Xray |
| `x-ui restart` | بارگذاری مجدد وب‌سرور پنل (`SIGHUP`) و ری‌استارت Xray (`SIGUSR1`) بدون توقف کانتینر |
| `x-ui restart-xray` | ری‌استارت فقط هستهٔ Xray (`SIGUSR1`) |
| `x-ui start` / `stop` / `enable` / `disable` | هرگز چرخهٔ کانتینر را تغییر نمی‌دهد؛ دستور معادل RouterOS `/container/...` را برای `[find where comment="[Mikrozia:container] Container"]` چاپ می‌کند |
| `x-ui settings` | نمایش تنظیمات فعلی پنل (مقادیر محرمانه مخفی می‌شوند) |
| `x-ui setting [flags]` | پیکربندی مستقیم تنظیمات از طریق خط فرمان |
| `x-ui log` | مشاهدهٔ لاگ‌های برنامهٔ پنل |
| `x-ui cert [flags]` | تنظیم مسیر فایل گواهی و کلید خصوصی TLS |
| `x-ui acme <command>` | صدور، تمدید یا بررسی گواهی‌های ACME زیر `/root/cert` |
| `x-ui routeros-api` | چاپ دستورات آمادهٔ راه‌اندازی اکانت `mikrozia-nat` برای RouterOS API |
| `x-ui migrateDB [file]` | تبدیل SQLite `.db` ↔ `.dump` (تشخیص خودکار جهت) |

#### مدیریت چرخهٔ کانتینر از RouterOS

برای ری‌استارت، توقف، اجرا یا مشاهدهٔ لحظه‌ای لاگ‌های کانتینر از ترمینال RouterOS یا WinBox:

```routeros
/container/restart [find where comment="[Mikrozia:container] Container"]
/container/stop [find where comment="[Mikrozia:container] Container"]
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
```

---

## به‌روزرسانی و بازگشت به نسخهٔ قبل (Rollback)

دیتابیس و گواهی‌های TLS روی مانت‌های دائمی ذخیره می‌شوند و هر نسخه `root-dir` مجزای خود را دارد:

- **به‌روزرسانی درون‌پنلی (توصیه‌شده):** به **Settings → RouterOS → Updates** بروید، ایمیج نسخهٔ جدید را آماده کرده و با یک کلیک جابه‌جایی (همراه با گزینهٔ پاکسازی خودکار کانتینر قبلی) را انجام دهید.
- **به‌روزرسانی دستی / بازگشت فوری:**
  1. از پوشه‌های `containers/mikrozia/data` و `containers/mikrozia/cert` بکاپ بگیرید.
  2. کانتینر در حال اجرا را متوقف کنید.
  3. کانتینر جدید را با تگ نسخهٔ جدید و یک `root-dir` تازه بسازید و همان `MIKROZIA_DATA`، `MIKROZIA_CERT` و `MIKROZIA_ENV` را متصل کنید.
  4. کانتینر جدید را اجرا و بررسی کنید و تا زمان اطمینان، کانتینر قبلی را برای بازگشت فوری نگه دارید.

هرگز از روش‌های به‌روزرسانی درجا برای بازنویسی RootFS کانتینر استفاده نکنید.

---

## محدودیت‌ها

- ایمیج به‌طور عمدی فاقد Fail2ban، iptables، nftables و UFW است.
- محدودیت IP مبتنی بر Fail2ban در RouterOS Container در دسترس نیست (داده‌های ذخیره‌شدهٔ کاربران به‌صورت امن حفظ می‌شوند). محدودیت حجم و تاریخ انقضا به‌طور کامل کار می‌کنند.
- دستور استاندارد `docker compose` به‌طور مستقیم درون `/container` میکروتیک اجرا نمی‌شود.
- ویژگی‌های وابسته به کرنل میزبان (مانند Kernel BBR sysctl، Kernel AmneziaWG و TUN/TProxy) فرض نمی‌شوند و به جای آن‌ها از پیاده‌سازی‌های فضای کاربر (`amneziawg-go`، TUIC/QUIC BBR) استفاده می‌شود.

---

## پروژهٔ بالادست و مجوز

- مخزن: [EchoDev7/Mikrozia](https://github.com/EchoDev7/Mikrozia) (فورک اولیه از MHSanaei/3x-ui نسخهٔ v3.11.0)
- هستهٔ Xray: [XTLS/Xray-core](https://github.com/XTLS/Xray-core)
- ربات پشتیبانی و اطلاع‌رسانی: [@mikrozia_bot](https://t.me/mikrozia_bot)
- ساخت از سورس و مشارکت: [CONTRIBUTING.md](CONTRIBUTING.md)
- مجوز: [GPL-3.0](LICENSE)
