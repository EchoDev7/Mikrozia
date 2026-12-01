[English](/README.md) | [فارسی](/README.fa_IR.md) | [العربية](/README.ar_EG.md) | [中文](/README.zh_CN.md) | [Español](/README.es_ES.md) | [Русский](/README.ru_RU.md) | [Türkçe](/README.tr_TR.md)

<p align="center">
  <img src="media/mikrozia-readme.svg" alt="Mikrozia" width="280" />
</p>

<h1 align="center">Mikrozia — لوحة تحكم Xray أصلية لـ RouterOS</h1>

<p align="center">
  <strong>لوحة تحكم مستقلة، غير قابلة للتعديل (Immutable) ومتعددة المعماريات لـ Xray و AmneziaWG، مصممة خصيصاً لـ MikroTik RouterOS Container (CHR و ARM).</strong>
</p>

<p align="center">
  <a href="https://hub.docker.com/r/echodev7/mikrozia"><img src="https://img.shields.io/badge/Docker%20Hub-echodev7%2Fmikrozia-2496ED.svg?logo=docker&logoColor=white" alt="Docker Hub" /></a>
  <a href="https://github.com/EchoDev7/Mikrozia/releases/latest"><img src="https://img.shields.io/badge/release-v2.5.0--mikrozia-2EA043.svg" alt="Release v2.5.0-mikrozia" /></a>
  <a href="https://mikrotik.com"><img src="https://img.shields.io/badge/RouterOS-7.25%2B-D92B4B.svg" alt="RouterOS 7.25+" /></a>
  <a href="https://t.me/mikrozia_bot"><img src="https://img.shields.io/badge/Telegram-@mikrozia__bot-26A5E4.svg?logo=telegram&logoColor=white" alt="Telegram Support Bot" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPLv3-blue.svg" alt="License GPL-3.0" /></a>
</p>

<p align="center">
  <a href="https://echodev7.github.io/Mikrozia/">التوثيق</a> ·
  <a href="docs/MIKROZIA_CHR_INSTALL_FA.md">دليل CHR بالفارسية</a> ·
  <a href="https://github.com/EchoDev7/Mikrozia/releases">الإصدارات</a> ·
  <a href="https://t.me/mikrozia_bot">بوت الدعم والتحديثات (@mikrozia_bot)</a>
</p>

---

## لماذا Mikrozia؟

صُممت Mikrozia من الأساس وفق عقد **MikroTik RouterOS Container** — مع **CHR `x86_64`** كمنصة مرجعية أولى إلى جانب `arm64/v8` و `arm/v7`. جميع الملفات التنفيذية مثبتة بإصدارات محددة ومتحقق من بصمتها (Checksum) أثناء بناء الصورة، وتُخزن بيانات المستخدم حصرياً على وحدات تخزين دائمة، ويبقى التكامل مع RouterOS شفافاً وقابلاً للتدقيق واختيارياً بالكامل.

### أبرز الميزات في `v2.5.0-mikrozia`

- **لوحة نظرة عامة (Overview) أصلية لـ RouterOS:**
  - شبكة متناظرة **2×3 لبطاقات KPI** (`CPU`، `RAM`، `Clients`، `Top Inbounds`، `Storage`، `SSL Certificate`) مع انتقال مباشر عند النقر إلى العملاء والمداخل وإعدادات الشهادات.
  - مخطط سرعة حيّ بعرض كامل لآخر 60 ثانية (**Overall Speed**) يقرأ معدلات الرفع/التنزيل الدقيقة كل ثانية من `/interface/monitor-traffic` وإجماليات البايتات الدائمة `Sent/Received` من `/interface/print` على واجهة `veth` (متطابق مع WinBox/WebFig ويبقى بعد تحديث الحاوية).
  - **شريط صحة RouterOS و NAT** يعرض نوع اللوحة/المعمارية، إصدار RouterOS، حالة مزامنة Managed NAT، مدة تشغيل الموجه، وعناوين IP للحاوية و WAN خلف زر إخفاء للخصوصية.
  - **تنبيهات عملية وشارة تحديث:** صامتة عند سلامة النظام؛ وتعرض تنبيهات فورية عند ضغط الموارد، أخطاء RouterOS API، انحراف Managed NAT، قرب انتهاء شهادة SSL (أقل من 14 يوماً)، بقاء المنفذ 80 مفتوحاً مع SSL نشط، فرق ساعة RouterOS (أكثر من 60 ثانية)، أو توفر إصدار جديد من Mikrozia.
- **إصدار وتجديد شهادات SSL داخل اللوحة (ACME / Let's Encrypt):**
  - إصدار وتجديد شهادات TLS مباشرة من **Settings → General → Certificates** باستخدام عميل `acme.sh` المدمج والمتحقق من بصمته — وتُحفظ بشكل دائم في `/root/cert/<domain>/`.
  - **HTTP-01 (المنفذ 80):** إصدار بنقرة واحدة مع خيار **قاعدة NAT مؤقتة تلقائية للمنفذ 80** (`mikrozia:managed:acme:http01`) — يفحص مسبقاً `/ip/service` (`www:80`) وتعارضات NAT غير المدارة، يفتح المنفذ 80 للتحقق فقط، ويغلقه حتماً عبر `defer` (مع تنظيف تلقائي للقواعد المتبقية عند تشغيل الحاوية).
  - **Cloudflare DNS-01 (تجديد تلقائي):** رمز Cloudflare API بأقل صلاحيات (`Zone:DNS:Edit`) مع تجديد تلقائي عبر المجدول الداخلي ودون فتح المنفذ 80 إطلاقاً.
  - **أهداف مرنة (`Panel + Subscription` / `Panel Only` / `Subscription Only`):** ابدأ بنطاق مشترك أو افصل نطاق الاشتراك في أي وقت؛ تحافظ التجديدات تلقائياً على شهادات اللوحة والاشتراك المنفصلة وتعيد تحميل المستمعين مع تراجع ذري عند الفشل.
- **تكامل موحد مع RouterOS API و Managed NAT اختياري:**
  - إعداد حساب RouterOS API مخصص واحد في **Settings → RouterOS** لتشغيل القياسات الحية، حالة/سجلات/إعادة تشغيل الحاوية، فحوصات الجاهزية، Managed NAT، وتحديثات Docker Hub من داخل اللوحة.
  - **Managed NAT (اختياري):** معطّل افتراضياً. عند تفعيله، يدير فقط القواعد الموسومة بـ Mikrozia (`mikrozia:managed:inbound:*` واختيارياً `mikrozia:managed:service:panel|sub`)، ويعرض شارات NAT حية مع عدادات البايتات والحزم، ويكتشف واجهة WAN تلقائياً، ولا يمس أبداً قواعد المشغّل اليدوية.
- **تحديثات داخل اللوحة بدون SSH:** تجهيز الإصدار الجديد والانتقال بنقرة واحدة مع خيار حذف الحاوية السابقة تلقائياً من **Settings → RouterOS → Updates** مع الحفاظ على وحدات التخزين الدائمة.
- **حساب المدير عبر متغيرات البيئة:** المتغيران `MIKROZIA_ADMIN_USERNAME` و `MIKROZIA_ADMIN_PASSWORD` هما المصدر المعتمد الوحيد لحساب المدير (لا توجد بيانات دخول افتراضية ولا تُطبع كلمات مرور في السجلات).
- **AmneziaWG في مساحة المستخدم وحزمة بروتوكولات Xray الكاملة:** تشغيل `amneziawg-go` بالكامل في مساحة المستخدم بجانب VLESS و VMess و Trojan و Shadowsocks و Hysteria2 و TUIC و MASQUE و XHTTP و Reality.
- **مزامنة الأمان والميزات مع 3x-ui `v3.12.0`:** Xray-core `v26.11.9`، MTProto `mtg` `v1.17.0`، تحصين الجلسات والاشتراكات ومدخلات العقد، **خادم MCP مدمج** (`/panel/api/mcp`، متوقف افتراضيًا)، **REALITY Auto-Failover**، **سجل استخدام وتغييرات العميل**، **حظر أجهزة HWID**، نقطة تنزيل منفصلة لـ XHTTP، سمة تتبع النظام، استيراد Outbound عبر روابط `vpn://` لـ AmneziaWG، وتشخيص Subscription Balancer — كلها متوافقة مع عقد صورة RouterOS غير القابلة للتغيير.

> **ملكية الشبكة:** افتراضياً، لا تنشئ Mikrozia ولا تعدّل أي قواعد جدار ناري أو NAT أو توجيه منافذ أو masquerade أو توجيه في RouterOS. كل من Managed RouterOS NAT وإدارة المنفذ 80 المؤقتة لـ ACME اختيارية بالكامل ومقصورة على القواعد الموسومة بـ Mikrozia فقط.

---

## الإصدار الحالي

```text
echodev7/mikrozia:v2.5.0-mikrozia
```

صور OCI متعددة المعماريات المنشورة (مبنية ومختبرة في CI):

| المعمارية | المنصة المستهدفة |
|---|---|
| `linux/amd64` | MikroTik CHR `x86_64` (المنصة المرجعية) |
| `linux/arm64/v8` | موجهات ARM64 (مثل RB5009، CCR2004، CCR2116، hAP ax²) |
| `linux/arm/v7` | موجهات ARM 32-bit الداعمة للحاويات |

Always pin a versioned tag in production instead of `latest`. (ثبّت دائماً وسماً مرقماً في بيئة الإنتاج بدلاً من `latest`.)

---

## المتطلبات (CHR / RouterOS)

- **RouterOS `7.25.0` أو أحدث** (القناة المستقرة Stable) مع حزمة `container` الإضافية المطابقة
- تفعيل **Device Mode** مع `container=yes` (يتطلب إعادة تشغيل باردة)
- ذاكرة **2 GiB RAM** على الأقل و **2 GiB** مساحة تخزين فارغة (يُوصى بـ CHR `x86_64` لأول تجربة)

---

## التثبيت السريع (RouterOS 7.25+)

نفّذ الخطوات التالية في **RouterOS Terminal** أو **WinBox**. إذا كان النطاق `172.16.10.0/24` أو الأسماء الافتراضية مستخدمة مسبقاً، عدّلها بشكل متسق في جميع الأوامر.

> **هل تحتاج إلى مساعدة تفاعلية أثناء التثبيت؟** افتح بوت تيليغرام الرسمي **[@mikrozia_bot](https://t.me/mikrozia_bot)** للحصول على إرشاد الإعداد وحل المشكلات وإشعارات الإصدارات الجديدة. *(يتم تتبع قبول التثبيت على CHR نظيف تحت `P1-CHR-01` في سجل المشروع؛ اختبر دائماً على CHR مؤقت قبل النشر الإنتاجي.)*

### 1. إنشاء المجلدات الدائمة

```routeros
/file/add name=containers type=directory
/file/add name=containers/mikrozia type=directory
/file/add name=containers/mikrozia/data type=directory
/file/add name=containers/mikrozia/cert type=directory
/file/add name=containers/mikrozia/tmp type=directory
```

*(تجاوز أي سطر `/file/add` لمجلد موجود مسبقاً.)*

### 2. إنشاء الجسر (Bridge) وواجهة VETH للحاوية

```routeros
/interface/bridge/add name=br-mikrozia comment="[Mikrozia:container] Bridge"
/ip/address/add address=172.16.10.1/24 interface=br-mikrozia comment="[Mikrozia:container] Gateway"
/interface/veth/add name=veth-mikrozia address=172.16.10.2/24 gateway=172.16.10.1 comment="[Mikrozia:container] VETH"
/interface/bridge/port/add bridge=br-mikrozia interface=veth-mikrozia comment="[Mikrozia:container] Bridge Port"
```

> تأكد من أن النطاق `172.16.10.0/24` يمتلك اتصالاً خارجياً بالإنترنت عبر سياسة NAT (`masquerade`) في RouterOS لكي تتمكن الحاوية من إصدار شهادات SSL والتحقق من التحديثات وتوجيه حركة Xray الخارجة.

### 3. إعداد وحدات التخزين الدائمة ومتغيرات المدير

```routeros
/container/mounts/add list=MIKROZIA_DATA src=containers/mikrozia/data dst="/etc/x-ui" comment="[Mikrozia:container] Data Mount"
/container/mounts/add list=MIKROZIA_CERT src=containers/mikrozia/cert dst="/root/cert" comment="[Mikrozia:container] Cert Mount"
/container/envs/add list=MIKROZIA_ENV key=XUI_PORT value="2053" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=HOME value="/root" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_USERNAME value="YOUR_ADMIN_USERNAME" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_PASSWORD value="YOUR_STRONG_PASSWORD" comment="[Mikrozia:container] Environment"
```

> **تنبيه أمني:** متغيرات بيئة الحاوية في RouterOS هي إعدادات وليست مخزناً سرياً. يمكن لأي شخص يقرأ أو يصدّر إعدادات RouterOS الاطلاع على `/container/envs`. يجب تزويد `MIKROZIA_ADMIN_USERNAME` و `MIKROZIA_ADMIN_PASSWORD` **معاً**؛ تزويد أحدهما فقط يوقف التشغيل بأمان. لا تطبع Mikrozia هذه القيم في السجلات ولا تعيدها عبر API.

### 4. سحب الصورة وتشغيل الحاوية

```routeros
/container/config/set registry-url="https://registry-1.docker.io" tmpdir=containers/mikrozia/tmp
/container/add remote-image="echodev7/mikrozia:v2.5.0-mikrozia" interface=veth-mikrozia root-dir=containers/mikrozia/root-v2.5.0-mikrozia mountlists="MIKROZIA_DATA,MIKROZIA_CERT" envlist=MIKROZIA_ENV dns="1.1.1.1,8.8.8.8" memory-high=512M memory-max=1024M logging=yes start-on-boot=yes comment="[Mikrozia:container] Container"
```

انتظر انتهاء الاستخراج ثم شغّل الحاوية:

```routeros
/container/print detail
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
```

### 5. ربط RouterOS API (مطلوب للوظائف الكاملة للوحة)

تعتمد القياسات الحية (`CPU`، `RAM`، `Uptime`، سرعة `veth`)، سجلات وإعادة تشغيل الحاوية، إدارة المنفذ 80 التلقائية لـ SSL، و Managed NAT، والفحوصات التشخيصية، والتحديثات داخل اللوحة على حساب RouterOS API مخصص واحد.

نفّذ الأوامر التالية في **RouterOS Terminal** لإنشاء مستخدم API مخصص لشبكة الحاوية فقط (غير مكشوف لـ WAN أبداً):

```routeros
/user/group/add name=mikrozia-nat policy=read,write,api,policy,test,ftp
/user/add name=mikrozia-nat group=mikrozia-nat password="YOUR_STRONG_API_PASSWORD"
/ip/service/set api disabled=no port=8728 address=172.16.10.0/24
```

> إذا كان جدار الحماية `input` يمنع حركة المرور القادمة من `br-mikrozia`، فاسمح للشبكة `172.16.10.0/24` بالوصول إلى منفذ TCP `8728` على الموجه.

### 6. الإعداد الأولي داخل اللوحة

1. افتح اللوحة على `http://<YOUR_ROUTER_IP>:2053` (بعد إتاحة المنفذ `2053` عبر قاعدة الوصول المناسبة في RouterOS) وسجّل الدخول بـ `MIKROZIA_ADMIN_USERNAME` و `MIKROZIA_ADMIN_PASSWORD`.
2. انتقل إلى **Settings → RouterOS → Connection & NAT** وأدخل:
   - **RouterOS API Host:** `172.16.10.1`
   - **API Port:** `8728`
   - **Username:** `mikrozia-nat`
   - **Password:** `YOUR_STRONG_API_PASSWORD`
   - اضغط **Test Connection** للتحقق ثم **Save** *(ويمكنك اختيارياً تفعيل **Managed NAT** لمزامنة قواعد توجيه منافذ المداخل تلقائياً)*.
3. انتقل إلى **Settings → General → Certificates** لإصدار شهادة Let's Encrypt SSL لنطاقك بنقرة واحدة (**HTTP-01** مع منفذ 80 مؤقت تلقائي أو **Cloudflare DNS-01**).

---

## الدعم والمجتمع والإعلانات

- **بوت تيليغرام الرسمي:** **[@mikrozia_bot](https://t.me/mikrozia_bot)** — دعم المستخدمين، حل المشكلات، موارد الإعداد، وإشعارات الإصدارات الجديدة.
- **التوثيق الكامل:** [https://echodev7.github.io/Mikrozia/](https://echodev7.github.io/Mikrozia/)
- **دليل تثبيت CHR واستكشاف الأخطاء (فارسي):** [docs/MIKROZIA_CHR_INSTALL_FA.md](docs/MIKROZIA_CHR_INSTALL_FA.md)
- **الإبلاغ عن الأخطاء وطلب الميزات:** [GitHub Issues](https://github.com/EchoDev7/Mikrozia/issues)

---

## عقد التشغيل (Runtime Contract)

| العنصر | القيمة |
|---|---|
| قاعدة البيانات وإعدادات اللوحة | `/etc/x-ui` (مسار `MIKROZIA_DATA`) |
| شهادات TLS وحالة ACME | `/root/cert` (مسار `MIKROZIA_CERT`) |
| `HOME` | `/root` |
| منفذ اللوحة الداخلي | `2053/TCP` |
| منفذ الاشتراك الداخلي | `2096/TCP` |
| أدوات جدار الحماية داخل الصورة | لا يوجد |
| السجلات | `stdout`/`stderr` ← سجل حاوية RouterOS |
| التشغيل عند الإقلاع | مفعّل |
| حد الذاكرة (`high / max`) | `512M / 1024M` |

مسارات شهادة ACME القياسية للنطاق `vpn.yourdomain.com`:

```text
/root/cert/vpn.yourdomain.com/fullchain.pem
/root/cert/vpn.yourdomain.com/privkey.pem
```

### دورة حياة الحاوية وواجهة `x-ui` CLI

#### الدخول إلى طرفية الحاوية (Container Shell)

اتصل بموجه MikroTik عبر **SSH** أو افتح **New Terminal** في **WinBox / WebFig**، ثم اتصل بالحاوية الجارية:

```routeros
/container/shell [find where comment="[Mikrozia:container] Container"]
```

> **تلميح:** إذا كان لحاويتك تعليق مختلف، نفّذ `/container/print` لمعرفة رقمها (مثلاً `0`) وادخل عبر `/container/shell 0`.
> لمغادرة طرفية الحاوية والعودة إلى RouterOS دون إيقاف Mikrozia، اكتب `exit` أو اضغط `Ctrl+D`.

#### أوامر `x-ui` CLI (داخل الحاوية)

| الأمر | السلوك في RouterOS Container |
|---|---|
| `x-ui` | يفتح قائمة الإدارة التفاعلية (`0–16`: الإعدادات، المنفذ/المسار، إعادة التحميل/التشغيل، الحالة، السجلات، شهادات TLS/ACME، أدوات قاعدة البيانات) |
| `x-ui version` | يعرض إصدار Mikrozia الجاري تشغيله |
| `x-ui status` | يعرض حالة اللوحة ونواة Xray |
| `x-ui restart` | يعيد تحميل خادم الويب للوحة (`SIGHUP`) ويعيد تشغيل Xray (`SIGUSR1`) دون إيقاف الحاوية |
| `x-ui restart-xray` | يعيد تشغيل Xray فقط (`SIGUSR1`) |
| `x-ui start` / `stop` / `enable` / `disable` | لا يعدّل دورة حياة الحاوية أبداً؛ يطبع أمر RouterOS المكافئ `/container/...` المستهدف لـ `[find where comment="[Mikrozia:container] Container"]` |
| `x-ui settings` | يعرض إعدادات اللوحة الحالية (مع إخفاء الأسرار) |
| `x-ui setting [flags]` | ضبط الإعدادات مباشرة من سطر الأوامر |
| `x-ui log` | عرض سجلات تطبيق اللوحة |
| `x-ui cert [flags]` | ضبط مسارات شهادة TLS والمفتاح الخاص |
| `x-ui acme <command>` | إصدار أو تجديد أو فحص شهادات ACME تحت `/root/cert` |
| `x-ui routeros-api` | يطبع أوامر إعداد RouterOS API الجاهزة للنسخ لحساب `mikrozia-nat` |
| `x-ui migrateDB [file]` | تحويل SQLite `.db` ↔ `.dump` (يكتشف الاتجاه تلقائياً) |

#### إدارة دورة حياة الحاوية من RouterOS

```routeros
/container/restart [find where comment="[Mikrozia:container] Container"]
/container/stop [find where comment="[Mikrozia:container] Container"]
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
```

---

## التحديث والتراجع (Rollback)

تُحفظ قاعدة البيانات وشهادات TLS على وحدات تخزين دائمة، بينما يستخدم كل إصدار مجلد `root-dir` خاصاً به:

- **التحديث من داخل اللوحة (موصى به):** افتح **Settings → RouterOS → Updates**، جهّز صورة الإصدار الجديد، ونفّذ التبديل بنقرة واحدة مع خيار تنظيف الحاوية السابقة تلقائياً.
- **التحديث اليدوي / التراجع الفوري:**
  1. انسخ `containers/mikrozia/data` و `containers/mikrozia/cert` احتياطياً.
  2. أوقف الحاوية الحالية.
  3. أضف حاوية جديدة بالوسم الجديد ومجلد `root-dir` جديد مع إعادة استخدام `MIKROZIA_DATA` و `MIKROZIA_CERT` و `MIKROZIA_ENV`.
  4. شغّل الحاوية الجديدة وتحقق منها مع الإبقاء على السابقة حتى التأكد لإمكانية التراجع الفوري.

لا تستخدم أبداً محدّثاً داخلياً للكتابة فوق RootFS الحاوية.

---

## القيود

- لا تحتوي الصورة عمداً على Fail2ban أو iptables أو nftables أو UFW.
- فرض حد IP المعتمد على Fail2ban غير متاح في RouterOS Container (مع الحفاظ الآمن على بيانات المستخدم المخزنة). تعمل حصص البيانات وتواريخ الانتهاء بشكل طبيعي.
- لا يعمل `docker compose` القياسي مباشرة داخل `/container` في RouterOS.
- لا تُفترض ميزات نواة المضيف (Kernel BBR sysctl و Kernel AmneziaWG و TUN/TProxy)؛ وتُستخدم بدائل مساحة المستخدم (`amneziawg-go` و TUIC/QUIC BBR).

---

## المشروع الأصلي والترخيص

- المستودع: [EchoDev7/Mikrozia](https://github.com/EchoDev7/Mikrozia) (متفرع أصلاً من MHSanaei/3x-ui v3.11.0)
- Xray: [XTLS/Xray-core](https://github.com/XTLS/Xray-core)
- بوت الدعم والإعلانات: [@mikrozia_bot](https://t.me/mikrozia_bot)
- البناء من المصدر والمساهمة: [CONTRIBUTING.md](CONTRIBUTING.md)
- الترخيص: [GPL-3.0](LICENSE)
