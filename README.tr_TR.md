[English](/README.md) | [فارسی](/README.fa_IR.md) | [العربية](/README.ar_EG.md) | [中文](/README.zh_CN.md) | [Español](/README.es_ES.md) | [Русский](/README.ru_RU.md) | [Türkçe](/README.tr_TR.md)

<p align="center">
  <img src="media/mikrozia-readme.svg" alt="Mikrozia" width="280" />
</p>

<h1 align="center">Mikrozia — RouterOS Yerel Xray Kontrol Paneli</h1>

<p align="center">
  <strong>MikroTik RouterOS Container (CHR ve ARM) için özel olarak geliştirilmiş bağımsız, değiştirilemez (immutable) ve çok mimarili Xray &amp; AmneziaWG kontrol paneli.</strong>
</p>

<p align="center">
  <a href="https://hub.docker.com/r/echodev7/mikrozia"><img src="https://img.shields.io/badge/Docker%20Hub-echodev7%2Fmikrozia-2496ED.svg?logo=docker&logoColor=white" alt="Docker Hub" /></a>
  <a href="https://github.com/EchoDev7/Mikrozia/releases/latest"><img src="https://img.shields.io/badge/release-v2.5.0--mikrozia-2EA043.svg" alt="Release v2.5.0-mikrozia" /></a>
  <a href="https://mikrotik.com"><img src="https://img.shields.io/badge/RouterOS-7.25%2B-D92B4B.svg" alt="RouterOS 7.25+" /></a>
  <a href="https://t.me/mikrozia_bot"><img src="https://img.shields.io/badge/Telegram-@mikrozia__bot-26A5E4.svg?logo=telegram&logoColor=white" alt="Telegram Support Bot" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPLv3-blue.svg" alt="License GPL-3.0" /></a>
</p>

<p align="center">
  <a href="https://echodev7.github.io/Mikrozia/">Dokümantasyon</a> ·
  <a href="docs/MIKROZIA_CHR_INSTALL_FA.md">Farsça CHR Rehberi</a> ·
  <a href="https://github.com/EchoDev7/Mikrozia/releases">Sürümler</a> ·
  <a href="https://t.me/mikrozia_bot">Destek &amp; Güncelleme Botu (@mikrozia_bot)</a>
</p>

---

## Neden Mikrozia?

Mikrozia, **MikroTik RouterOS Container** sözleşmesi etrafında sıfırdan tasarlanmıştır; `arm64/v8` ve `arm/v7` ile birlikte **CHR `x86_64`** birincil referans platformdur. Tüm ikili dosyalar imaj derleme aşamasında sabitlenir ve sağlama toplamı (checksum) ile doğrulanır, kullanıcı verileri yalnızca kalıcı bağlama noktalarında (mount) saklanır ve RouterOS entegrasyonu şeffaf, denetlenebilir ve isteğe bağlıdır.

### `v2.5.0-mikrozia` Öne Çıkan Özellikler

- **RouterOS Yerel Genel Bakış (Overview) Paneli:**
  - İstemciler, Inbound'lar ve Sertifika ayarlarına tek tıkla geçiş sunan simetrik **2×3 KPI ızgarası** (`CPU`, `RAM`, `Clients`, `Top Inbounds`, `Storage`, `SSL Certificate`).
  - MikroTik `/interface/monitor-traffic` üzerinden saniyelik kesin yükleme/indirme hızlarını ve `veth` üzerinde `/interface/print` üzerinden kalıcı `Sent/Received` toplamlarını okuyan tam genişlikte **60 sn Canlı Hız Grafiği (`Overall Speed`)** (WinBox/WebFig ile birebir uyumludur ve güncellemelerde sıfırlanmaz).
  - Kart/mimari, RouterOS sürümü, canlı Managed NAT senkronizasyon durumu, RouterOS çalışma süresi ve gizlilik düğmeli konteyner/WAN IP adreslerini gösteren **RouterOS & NAT Sağlık şeridi**.
  - **Eyleme Dönük Uyarılar ve Güncelleme Rozeti:** Sistem sağlıklıyken sessizdir; kaynak baskısı, RouterOS API hataları, Managed NAT kayması, yaklaşan SSL bitişi (< 14 gün), aktif SSL ile açık kalan Port 80, RouterOS saat farkı (> 60 sn) ve yeni Mikrozia sürümleri için doğrudan uyarı gösterir.
- **Panel İçi SSL Sertifika Oluşturma ve Yenileme (ACME / Let's Encrypt):**
  - Sağlama toplamı doğrulanmış yerleşik `acme.sh` ile doğrudan **Settings → General → Certificates** içinden TLS sertifikası oluşturun ve yenileyin — `/root/cert/<domain>/` altında kalıcı olarak saklanır.
  - **HTTP-01 (Port 80):** İsteğe bağlı **otomatik geçici Port 80 NAT kuralı** (`mikrozia:managed:acme:http01`) ile tek tıkla kurulum — `/ip/service` (`www:80`) ve yönetilmeyen NAT çakışmalarını önceden denetler, Port 80'i yalnızca doğrulama sırasında açar ve `defer` ile kesin olarak kapatır (artı konteyner başlangıcında artık kural temizliği).
  - **Cloudflare DNS-01 (Otomatik Yenileme):** En az ayrıcalıklı Cloudflare API belirteci (`Zone:DNS:Edit`) ile yerleşik zamanlayıcı üzerinden otomatik yenileme ve sıfır Port 80 maruziyeti.
  - **Esnek Hedefler (`Panel + Subscription` / `Panel Only` / `Subscription Only`):** Tek ortak alan adıyla başlayın veya Abonelik alan adınızı dilediğiniz zaman ayırın; yenilemeler ayrı Panel ve Abonelik sertifikalarını korur ve hata durumunda atomik geri alma ile canlı yeniden yükleme yapar.
- **Birleşik RouterOS API Entegrasyonu ve İsteğe Bağlı Managed NAT:**
  - Canlı telemetri, konteyner durumu/günlükleri/yeniden başlatma, ön tanılama, Managed NAT ve panel içi Docker Hub güncellemeleri için **Settings → RouterOS** altında tek bir özel RouterOS API hesabı yapılandırın.
  - **Managed NAT (İsteğe Bağlı):** Varsayılan olarak kapalıdır. Etkinleştirildiğinde yalnızca Mikrozia etiketli kuralları (`mikrozia:managed:inbound:*` ve isteğe bağlı `mikrozia:managed:service:panel|sub`) yönetir, her inbound için bayt/paket sayaçlı canlı NAT rozetleri gösterir, WAN arayüzünü otomatik algılar ve operatör kurallarına asla dokunmaz.
- **SSH Olmadan Panel İçi Güncelleme:** Kalıcı bağlama noktalarını koruyarak **Settings → RouterOS → Updates** üzerinden yeni sürümü hazırlayın, tek tıkla geçiş yapın ve eski konteyneri otomatik temizleyin.
- **Ortam Değişkeni Kontrollü Yönetici Hesabı:** `MIKROZIA_ADMIN_USERNAME` ve `MIKROZIA_ADMIN_PASSWORD` yönetici hesabının tek yetkili kaynağıdır (varsayılan şifre yoktur ve günlüklere düz metin parola yazılmaz).
- **Kullanıcı Alanı AmneziaWG ve Tam Xray Protokol Paketi:** `amneziawg-go` tamamen kullanıcı alanında çalışır; VLESS, VMess, Trojan, Shadowsocks, Hysteria2, TUIC, MASQUE, XHTTP ve Reality desteklenir.
- **3x-ui `v3.12.0` Güvenlik ve Özellik Senkronizasyonu:** Xray-core `v26.11.9`, MTProto `mtg` `v1.17.0`, güçlendirilmiş oturum / abonelik / düğüm girdileri, **yerleşik MCP sunucusu** (`/panel/api/mcp`, varsayılan kapalı), **REALITY Auto-Failover**, **istemci kullanım ve değişiklik geçmişi**, **HWID cihaz engelleme**, XHTTP ayrı indirme uç noktası, sistemi izleyen tema, AmneziaWG `vpn://` Outbound içe aktarma ve Subscription Balancer teşhisi — tümü değiştirilemez RouterOS sözleşmesine uyarlandı.

> **Ağ sahipliği:** Varsayılan olarak Mikrozia, RouterOS güvenlik duvarı, NAT, port yönlendirme, masquerade, yönlendirme veya erişim kontrol kurallarını asla oluşturmaz ya da değiştirmez. Managed RouterOS NAT ve geçici ACME Port 80 yönetimi tamamen isteğe bağlıdır ve yalnızca Mikrozia etiketli kurallarla sınırlıdır.

---

## Güncel Sürüm

```text
echodev7/mikrozia:v2.5.0-mikrozia
```

Yayınlanan çok mimarili OCI imajları (CI ortamında derlenmiş ve test edilmiştir):

| Mimari | Hedef Platform |
|---|---|
| `linux/amd64` | MikroTik CHR `x86_64` (referans platform) |
| `linux/arm64/v8` | ARM64 yönlendiriciler (RB5009, CCR2004, CCR2116, hAP ax²) |
| `linux/arm/v7` | Konteyner destekli 32-bit ARM yönlendiriciler |

Always pin a versioned tag in production instead of `latest`. *(Üretimde `latest` yerine her zaman sürüm etiketini sabitleyin.)*

---

## Gereksinimler (CHR / RouterOS)

- Eşleşen `container` ek paketiyle birlikte **RouterOS `7.25.0` veya üzeri** (Stable kanalı)
- `container=yes` etkin **Device Mode** (soğuk yeniden başlatma gerekir)
- En az **2 GiB RAM** ve **2 GiB boş depolama alanı** (ilk kurulum için CHR `x86_64` önerilir)

---

## Hızlı Kurulum (RouterOS 7.25+)

Aşağıdaki adımları **RouterOS Terminal** veya **WinBox** içinde çalıştırın. `172.16.10.0/24` veya varsayılan adlar zaten kullanılıyorsa tüm komutlarda tutarlı biçimde değiştirin.

> **Kurulum sırasında yardıma mı ihtiyacınız var?** Rehberlik, sorun giderme ve sürüm bildirimleri için resmi Telegram botumuzu açın: **[@mikrozia_bot](https://t.me/mikrozia_bot)**. *(Temiz CHR kabul testi `P1-CHR-01` proje defterinde takip edilir; üretimden önce geçici bir CHR üzerinde test edin.)*

### 1. Kalıcı Dizinleri Oluşturun

```routeros
/file/add name=containers type=directory
/file/add name=containers/mikrozia type=directory
/file/add name=containers/mikrozia/data type=directory
/file/add name=containers/mikrozia/cert type=directory
/file/add name=containers/mikrozia/tmp type=directory
```

*(Zaten var olan dizinler için ilgili `/file/add` satırını atlayın.)*

### 2. Bridge ve Konteyner VETH Oluşturun

```routeros
/interface/bridge/add name=br-mikrozia comment="[Mikrozia:container] Bridge"
/ip/address/add address=172.16.10.1/24 interface=br-mikrozia comment="[Mikrozia:container] Gateway"
/interface/veth/add name=veth-mikrozia address=172.16.10.2/24 gateway=172.16.10.1 comment="[Mikrozia:container] VETH"
/interface/bridge/port/add bridge=br-mikrozia interface=veth-mikrozia comment="[Mikrozia:container] Bridge Port"
```

> Konteynerin SSL sertifikası alabilmesi, güncellemeleri denetleyebilmesi ve Xray giden trafiğini yönlendirebilmesi için `172.16.10.0/24` ağının RouterOS NAT (`masquerade`) politikanız üzerinden internete eriştiğinden emin olun.

### 3. Kalıcı Mount ve Yönetici Ortam Değişkenlerini Ayarlayın

```routeros
/container/mounts/add list=MIKROZIA_DATA src=containers/mikrozia/data dst="/etc/x-ui" comment="[Mikrozia:container] Data Mount"
/container/mounts/add list=MIKROZIA_CERT src=containers/mikrozia/cert dst="/root/cert" comment="[Mikrozia:container] Cert Mount"
/container/envs/add list=MIKROZIA_ENV key=XUI_PORT value="2053" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=HOME value="/root" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_USERNAME value="YOUR_ADMIN_USERNAME" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_PASSWORD value="YOUR_STRONG_PASSWORD" comment="[Mikrozia:container] Environment"
```

> **Güvenlik uyarısı:** RouterOS konteyner ortam değişkenleri bir gizli anahtar deposu değil, yapılandırmadır; RouterOS yapılandırmasını okuyabilen veya dışa aktarabilen herkes `/container/envs` içeriğini görebilir. `MIKROZIA_ADMIN_USERNAME` ve `MIKROZIA_ADMIN_PASSWORD` **birlikte** sağlanmalıdır; yalnızca birinin verilmesi başlatmayı güvenli biçimde durdurur. Mikrozia bu değerleri asla günlüklere yazmaz veya API üzerinden döndürmez.

### 4. İmajı Çekin ve Konteyneri Başlatın

```routeros
/container/config/set registry-url="https://registry-1.docker.io" tmpdir=containers/mikrozia/tmp
/container/add remote-image="echodev7/mikrozia:v2.5.0-mikrozia" interface=veth-mikrozia root-dir=containers/mikrozia/root-v2.5.0-mikrozia mountlists="MIKROZIA_DATA,MIKROZIA_CERT" envlist=MIKROZIA_ENV dns="1.1.1.1,8.8.8.8" memory-high=512M memory-max=1024M logging=yes start-on-boot=yes comment="[Mikrozia:container] Container"
```

Çıkarma tamamlandıktan sonra başlatın:

```routeros
/container/print detail
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
```

### 5. RouterOS API Bağlantısı (Tam Panel İşlevselliği İçin Gerekli)

Canlı telemetri (`CPU`, `RAM`, `Uptime`, kesin `veth` hızı), konteyner günlükleri/yeniden başlatma, tek tıkla SSL Port 80 yönetimi, Managed NAT, ön tanılama ve panel içi Docker Hub güncellemeleri tek bir özel RouterOS API hesabını kullanır.

Yalnızca konteyner alt ağına açık (WAN'a asla açılmayan) özel bir API kullanıcısı oluşturmak için **RouterOS Terminal** içinde çalıştırın:

```routeros
/user/group/add name=mikrozia-nat policy=read,write,api,policy,test,ftp
/user/add name=mikrozia-nat group=mikrozia-nat password="YOUR_STRONG_API_PASSWORD"
/ip/service/set api disabled=no port=8728 address=172.16.10.0/24
```

> RouterOS `input` güvenlik duvarınız `br-mikrozia` trafiğini engelliyorsa `172.16.10.0/24` ağının yönlendirici TCP `8728` portuna erişmesine izin verin.

### 6. İlk Panel Kurulumu

1. Paneli `http://<YOUR_ROUTER_IP>:2053` adresinden açın (RouterOS erişim kuralınızla `2053` portunu açtıktan sonra) ve `MIKROZIA_ADMIN_USERNAME` / `MIKROZIA_ADMIN_PASSWORD` ile giriş yapın.
2. **Settings → RouterOS → Connection & NAT** bölümüne gidip şu bilgileri girin:
   - **RouterOS API Host:** `172.16.10.1`
   - **API Port:** `8728`
   - **Username:** `mikrozia-nat`
   - **Password:** `YOUR_STRONG_API_PASSWORD`
   - **Test Connection** ile doğrulayıp **Save**'e tıklayın *(inbound port yönlendirmelerinin otomatik senkronizasyonu için isteğe bağlı **Managed NAT**'ı etkinleştirebilirsiniz)*.
3. Alan adınız için tek tıkla Let's Encrypt SSL sertifikası oluşturmak üzere **Settings → General → Certificates** bölümüne gidin (otomatik geçici Port 80 ile **HTTP-01** veya **Cloudflare DNS-01**).

---

## Destek, Topluluk ve Duyurular

- **Resmi Telegram Botu:** **[@mikrozia_bot](https://t.me/mikrozia_bot)** — kullanıcı desteği, sorun giderme, kurulum kaynakları ve sürüm bildirimleri.
- **Tam Dokümantasyon:** [https://echodev7.github.io/Mikrozia/](https://echodev7.github.io/Mikrozia/)
- **Farsça CHR Kurulum ve Sorun Giderme Rehberi:** [docs/MIKROZIA_CHR_INSTALL_FA.md](docs/MIKROZIA_CHR_INSTALL_FA.md)
- **Hata Bildirimi ve Özellik İstekleri:** [GitHub Issues](https://github.com/EchoDev7/Mikrozia/issues)

---

## Çalışma Zamanı Sözleşmesi

| Öğe | Değer |
|---|---|
| Veritabanı ve panel ayarları | `/etc/x-ui` (`MIKROZIA_DATA` mount) |
| TLS sertifikaları ve ACME durumu | `/root/cert` (`MIKROZIA_CERT` mount) |
| `HOME` | `/root` |
| Dahili panel portu | `2053/TCP` |
| Dahili abonelik portu | `2096/TCP` |
| İmajdaki ana makine güvenlik duvarı araçları | Yok |
| Günlükler | `stdout`/`stderr` → RouterOS konteyner günlüğü |
| Açılışta başlatma | Etkin |
| Bellek (`high / max`) | `512M / 1024M` |

`vpn.yourdomain.com` için standart ACME sertifika yolları:

```text
/root/cert/vpn.yourdomain.com/fullchain.pem
/root/cert/vpn.yourdomain.com/privkey.pem
```

### Konteyner Yaşam Döngüsü ve `x-ui` CLI

#### Konteyner Kabuğuna (Shell) Giriş

MikroTik yönlendiricinize **SSH** ile bağlanın veya **WinBox / WebFig** içinde **New Terminal** açıp çalışan Mikrozia konteynerine bağlanın:

```routeros
/container/shell [find where comment="[Mikrozia:container] Container"]
```

> **İpucu:** Konteyner yorumunuz farklıysa `/container/print` ile sıra numarasını (ör. `0`) görüp `/container/shell 0` ile girin.
> Mikrozia'yı durdurmadan kabuktan çıkıp RouterOS'a dönmek için `exit` yazın veya `Ctrl+D` tuşlayın.

#### `x-ui` CLI Komutları (Konteyner İçi)

| Komut | RouterOS Container Davranışı |
|---|---|
| `x-ui` | Etkileşimli yönetim menüsünü açar (`0–16`: ayarlar, port/yol, yeniden yükleme/başlatma, durum, günlükler, TLS/ACME sertifikaları, veritabanı araçları) |
| `x-ui version` | Çalışan Mikrozia sürümünü gösterir |
| `x-ui status` | Panel ve Xray çalışma durumunu gösterir |
| `x-ui restart` | Konteyneri durdurmadan panel web sunucusunu (`SIGHUP`) yeniden yükler ve Xray'i (`SIGUSR1`) yeniden başlatır |
| `x-ui restart-xray` | Yalnızca Xray'i (`SIGUSR1`) yeniden başlatır |
| `x-ui start` / `stop` / `enable` / `disable` | Konteyner yaşam döngüsünü asla değiştirmez; `[find where comment="[Mikrozia:container] Container"]` hedefli eşdeğer RouterOS `/container/...` komutunu yazdırır |
| `x-ui settings` | Mevcut panel ayarlarını gösterir (gizli bilgiler maskelenir) |
| `x-ui setting [flags]` | Etkileşimsiz doğrudan CLI ayar yapılandırması |
| `x-ui log` | Panel uygulama günlüklerini görüntüler |
| `x-ui cert [flags]` | Panel TLS sertifika ve özel anahtar yollarını yapılandırır |
| `x-ui acme <command>` | `/root/cert` altındaki ACME TLS sertifikalarını oluşturur, yeniler veya inceler |
| `x-ui routeros-api` | `mikrozia-nat` için kopyala-yapıştır RouterOS API kurulum komutlarını yazdırır |
| `x-ui migrateDB [file]` | SQLite `.db` ↔ `.dump` dönüşümü yapar (yönü otomatik algılar) |

#### RouterOS Üzerinden Konteyner Yaşam Döngüsü

```routeros
/container/restart [find where comment="[Mikrozia:container] Container"]
/container/stop [find where comment="[Mikrozia:container] Container"]
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
```

---

## Güncelleme ve Geri Alma (Rollback)

Veritabanı ve TLS sertifikaları kalıcı bağlama noktalarında dururken her sürüm kendi `root-dir` dizinini kullanır:

- **Panel İçi Güncelleme (Önerilen):** **Settings → RouterOS → Updates** bölümünü açın, yeni sürüm imajını hazırlayın ve eski konteyneri isteğe bağlı otomatik temizleme ile tek tıkla geçiş yapın.
- **Manuel Güncelleme / Anında Geri Alma:**
  1. `containers/mikrozia/data` ve `containers/mikrozia/cert` dizinlerini yedekleyin.
  2. Çalışan konteyneri durdurun.
  3. Yeni sürüm etiketi ve yeni bir `root-dir` ile `MIKROZIA_DATA`, `MIKROZIA_CERT` ve `MIKROZIA_ENV` değerlerini yeniden kullanarak yeni konteyner ekleyin.
  4. Yeni konteyneri başlatıp doğrulayın; anında geri alma için doğrulanana kadar eski konteyneri saklayın.

Konteyner RootFS'ini üzerine yazan yerinde (in-place) güncelleyicileri asla kullanmayın.

---

## Sınırlamalar

- İmaj bilinçli olarak Fail2ban, iptables, nftables veya UFW içermez.
- Fail2ban tabanlı IP Sınırı RouterOS Container'da kullanılamaz (kayıtlı kullanıcı verileri güvenle korunur). Trafik kotaları ve bitiş tarihleri normal çalışır.
- Standart `docker compose` doğrudan RouterOS `/container` içinde çalışmaz.
- Ana makine çekirdek özellikleri (kernel BBR sysctl, kernel AmneziaWG, TUN/TProxy) varsayılmaz; kullanıcı alanı karşılıkları (`amneziawg-go`, TUIC/QUIC BBR) kullanılır.

---

## Kaynak Proje ve Lisans

- Depo: [EchoDev7/Mikrozia](https://github.com/EchoDev7/Mikrozia) (başlangıçta MHSanaei/3x-ui v3.11.0'dan çatallanmıştır)
- Xray: [XTLS/Xray-core](https://github.com/XTLS/Xray-core)
- Destek ve Duyuru Botu: [@mikrozia_bot](https://t.me/mikrozia_bot)
- Kaynaktan Derleme ve Katkı: [CONTRIBUTING.md](CONTRIBUTING.md)
- Lisans: [GPL-3.0](LICENSE)
