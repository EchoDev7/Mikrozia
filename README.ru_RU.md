[English](/README.md) | [فارسی](/README.fa_IR.md) | [العربية](/README.ar_EG.md) | [中文](/README.zh_CN.md) | [Español](/README.es_ES.md) | [Русский](/README.ru_RU.md) | [Türkçe](/README.tr_TR.md)

<p align="center">
  <img src="media/mikrozia-readme.svg" alt="Mikrozia" width="280" />
</p>

<h1 align="center">Mikrozia — Нативная панель управления Xray для RouterOS</h1>

<p align="center">
  <strong>Независимая, неизменяемая (immutable) мультиархитектурная панель управления Xray и AmneziaWG, созданная специально для MikroTik RouterOS Container (CHR и ARM).</strong>
</p>

<p align="center">
  <a href="https://hub.docker.com/r/echodev7/mikrozia"><img src="https://img.shields.io/badge/Docker%20Hub-echodev7%2Fmikrozia-2496ED.svg?logo=docker&logoColor=white" alt="Docker Hub" /></a>
  <a href="https://github.com/EchoDev7/Mikrozia/releases/latest"><img src="https://img.shields.io/badge/release-v2.5.0--mikrozia-2EA043.svg" alt="Release v2.5.0-mikrozia" /></a>
  <a href="https://mikrotik.com"><img src="https://img.shields.io/badge/RouterOS-7.25%2B-D92B4B.svg" alt="RouterOS 7.25+" /></a>
  <a href="https://t.me/mikrozia_bot"><img src="https://img.shields.io/badge/Telegram-@mikrozia__bot-26A5E4.svg?logo=telegram&logoColor=white" alt="Telegram Support Bot" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPLv3-blue.svg" alt="License GPL-3.0" /></a>
</p>

<p align="center">
  <a href="https://echodev7.github.io/Mikrozia/">Документация</a> ·
  <a href="docs/MIKROZIA_CHR_INSTALL_FA.md">Гайд CHR (персидский)</a> ·
  <a href="https://github.com/EchoDev7/Mikrozia/releases">Релизы</a> ·
  <a href="https://t.me/mikrozia_bot">Бот поддержки и обновлений (@mikrozia_bot)</a>
</p>

---

## Почему Mikrozia?

Mikrozia спроектирована с нуля под контракт **MikroTik RouterOS Container** с **CHR `x86_64`** в качестве эталонной платформы наряду с `arm64/v8` и `arm/v7`. Все бинарные файлы фиксируются по версии и проверяются по контрольным суммам на этапе сборки образа, пользовательские данные хранятся исключительно на постоянных томах, а интеграция с RouterOS остаётся прозрачной, проверяемой и строго опциональной.

### Ключевые возможности `v2.5.0-mikrozia`

- **Нативный дашборд Overview для RouterOS:**
  - Симметричная **сетка KPI 2×3** (`CPU`, `RAM`, `Clients`, `Top Inbounds`, `Storage`, `SSL Certificate`) с быстрым переходом по клику к клиентам, инбаундам и настройкам сертификатов.
  - Полноширинный **живой график скорости за 60 секунд (`Overall Speed`)**, считывающий точные 1-секундные скорости отдачи/загрузки из `/interface/monitor-traffic` и постоянные счётчики `Sent/Received` из `/interface/print` на `veth` (совпадает с WinBox/WebFig и сохраняется после обновлений).
  - **Полоса состояния RouterOS и NAT** с моделью/архитектурой, версией RouterOS, статусом синхронизации Managed NAT, аптаймом роутера и IP-адресами контейнера и WAN с кнопкой скрытия.
  - **Действенные уведомления и значок обновления:** скрыты при нормальной работе; предупреждают о нагрузке, ошибках RouterOS API, расхождении Managed NAT, скором истечении SSL (< 14 дней), открытом порте 80 при активном SSL, рассинхронизации часов (> 60 с) и новых релизах Mikrozia.
- **Выпуск и продление SSL-сертификатов внутри панели (ACME / Let's Encrypt):**
  - Выпуск и продление TLS-сертификатов прямо в **Settings → General → Certificates** через встроенный клиент `acme.sh` с проверкой контрольных сумм — хранятся постоянно в `/root/cert/<domain>/`.
  - **HTTP-01 (Порт 80):** Выпуск в один клик с опциональным **автоматическим временным NAT-правилом для порта 80** (`mikrozia:managed:acme:http01`): предварительная проверка `/ip/service` (`www:80`) и конфликтов NAT, открытие порта 80 только на время проверки и гарантированное удаление через `defer` (плюс автоочистка при старте контейнера).
  - **Cloudflare DNS-01 (Автопродление):** Токен Cloudflare API с минимальными правами (`Zone:DNS:Edit`), автоматическое продление встроенным планировщиком без открытия порта 80.
  - **Гибкие цели (`Panel + Subscription` / `Panel Only` / `Subscription Only`):** Начните с одного общего домена или выделите отдельный домен для подписки в любой момент; продление сохраняет раздельные сертификаты и перезагружает TLS-слушатели с атомарным откатом при сбое.
- **Единая интеграция RouterOS API и опциональный Managed NAT:**
  - Одна выделенная учётная запись RouterOS API в **Settings → RouterOS** обеспечивает живую телеметрию, статус/логи/перезапуск контейнера, диагностику, Managed NAT и обновления с Docker Hub из панели.
  - **Managed NAT (опционально):** Отключён по умолчанию. При включении управляет только правилами с тегами Mikrozia (`mikrozia:managed:inbound:*` и опционально `mikrozia:managed:service:panel|sub`), показывает NAT-бейджи со счётчиками байтов/пакетов по инбаундам, автоопределяет WAN-интерфейс и никогда не трогает правила администратора.
- **Обновления из панели без SSH:** Загрузка новой версии, переключение в один клик и опциональная автоочистка предыдущего контейнера в **Settings → RouterOS → Updates** с сохранением постоянных томов.
- **Учётная запись администратора из Environment:** `MIKROZIA_ADMIN_USERNAME` и `MIKROZIA_ADMIN_PASSWORD` — единственный источник учётных данных администратора (без паролей по умолчанию и вывода секретов в логи).
- **Userspace AmneziaWG и полный стек Xray:** `amneziawg-go` работает полностью в userspace вместе с VLESS, VMess, Trojan, Shadowsocks, Hysteria2, TUIC, MASQUE, XHTTP и Reality.
- **Синхронизация безопасности и функций с 3x-ui `v3.12.0`:** Xray-core `v26.11.9`, MTProto `mtg` `v1.17.0`, усиленные сессии / подписки / входные данные нод, **встроенный MCP-сервер** (`/panel/api/mcp`, по умолчанию выключен), **REALITY Auto-Failover**, **история использования и изменений клиента**, **блокировка устройств HWID**, отдельная точка загрузки XHTTP, тема «как в системе», импорт Outbound по ссылкам `vpn://` для AmneziaWG и диагностика Subscription Balancer — всё адаптировано под неизменяемый контракт RouterOS.

> **Владение сетью:** По умолчанию Mikrozia никогда не создаёт и не изменяет правила firewall, NAT, проброса портов, masquerade, маршрутизации или контроля доступа в RouterOS. Managed RouterOS NAT и временное управление портом 80 для ACME строго опциональны и ограничены правилами с тегами Mikrozia.

---

## Текущий релиз

```text
echodev7/mikrozia:v2.5.0-mikrozia
```

Опубликованные мультиархитектурные OCI-образы (собраны и протестированы в CI):

| Архитектура | Целевая платформа |
|---|---|
| `linux/amd64` | MikroTik CHR `x86_64` (эталонная платформа) |
| `linux/arm64/v8` | Роутеры ARM64 (RB5009, CCR2004, CCR2116, hAP ax²) |
| `linux/arm/v7` | 32-битные ARM-роутеры с поддержкой контейнеров |

Always pin a versioned tag in production instead of `latest`. *(В продакшене всегда фиксируйте тег версии вместо `latest`.)*

---

## Требования (CHR / RouterOS)

- **RouterOS `7.25.0` или новее** (канал Stable) с соответствующим пакетом `container`
- Включённый **Device Mode** с `container=yes` (требуется холодная перезагрузка)
- Минимум **2 GiB RAM** и **2 GiB свободного места** (для первого запуска рекомендуется CHR `x86_64`)

---

## Быстрая установка (RouterOS 7.25+)

Выполните следующие шаги в **RouterOS Terminal** или **WinBox**. Если подсеть `172.16.10.0/24` или имена по умолчанию уже заняты, измените их согласованно во всех командах.

> **Нужна помощь при установке?** Откройте официального Telegram-бота **[@mikrozia_bot](https://t.me/mikrozia_bot)** для пошаговой поддержки, диагностики и уведомлений о релизах. *(Приёмка на чистом CHR `P1-CHR-01` отслеживается в журнале проекта; всегда проверяйте на тестовом CHR перед продакшеном.)*

### 1. Создание постоянных каталогов

```routeros
/file/add name=containers type=directory
/file/add name=containers/mikrozia type=directory
/file/add name=containers/mikrozia/data type=directory
/file/add name=containers/mikrozia/cert type=directory
/file/add name=containers/mikrozia/tmp type=directory
```

*(Пропустите строки `/file/add` для уже существующих каталогов.)*

### 2. Создание Bridge и VETH контейнера

```routeros
/interface/bridge/add name=br-mikrozia comment="[Mikrozia:container] Bridge"
/ip/address/add address=172.16.10.1/24 interface=br-mikrozia comment="[Mikrozia:container] Gateway"
/interface/veth/add name=veth-mikrozia address=172.16.10.2/24 gateway=172.16.10.1 comment="[Mikrozia:container] VETH"
/interface/bridge/port/add bridge=br-mikrozia interface=veth-mikrozia comment="[Mikrozia:container] Bridge Port"
```

> Убедитесь, что для подсети `172.16.10.0/24` настроен исходящий доступ в интернет через NAT (`masquerade`) на RouterOS, чтобы контейнер мог выпускать SSL-сертификаты, проверять обновления и маршрутизировать исходящий трафик Xray.

### 3. Настройка постоянных томов и переменных администратора

```routeros
/container/mounts/add list=MIKROZIA_DATA src=containers/mikrozia/data dst="/etc/x-ui" comment="[Mikrozia:container] Data Mount"
/container/mounts/add list=MIKROZIA_CERT src=containers/mikrozia/cert dst="/root/cert" comment="[Mikrozia:container] Cert Mount"
/container/envs/add list=MIKROZIA_ENV key=XUI_PORT value="2053" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=HOME value="/root" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_USERNAME value="YOUR_ADMIN_USERNAME" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_PASSWORD value="YOUR_STRONG_PASSWORD" comment="[Mikrozia:container] Environment"
```

> **Примечание о безопасности:** Переменные среды контейнера RouterOS — это конфигурация, а не хранилище секретов; любой, кто может читать или экспортировать конфигурацию RouterOS, видит `/container/envs`. `MIKROZIA_ADMIN_USERNAME` и `MIKROZIA_ADMIN_PASSWORD` должны задаваться **вместе**; указание только одной переменной безопасно блокирует запуск. Mikrozia никогда не выводит их в логи и не возвращает через API.

### 4. Загрузка образа и запуск контейнера

```routeros
/container/config/set registry-url="https://registry-1.docker.io" tmpdir=containers/mikrozia/tmp
/container/add remote-image="echodev7/mikrozia:v2.5.0-mikrozia" interface=veth-mikrozia root-dir=containers/mikrozia/root-v2.5.0-mikrozia mountlists="MIKROZIA_DATA,MIKROZIA_CERT" envlist=MIKROZIA_ENV dns="1.1.1.1,8.8.8.8" memory-high=512M memory-max=1024M logging=yes start-on-boot=yes comment="[Mikrozia:container] Container"
```

Дождитесь распаковки и запустите контейнер:

```routeros
/container/print detail
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
```

### 5. Подключение RouterOS API (Обязательно для полного функционала)

Живая телеметрия (`CPU`, `RAM`, `Uptime`, точная скорость `veth`), логи/перезапуск контейнера, автоуправление портом 80 для SSL, Managed NAT, диагностика и обновления из Docker Hub работают через единую учётную запись RouterOS API.

Выполните команды в **RouterOS Terminal**, чтобы создать выделенного API-пользователя, доступного только из подсети контейнера (без доступа из WAN):

```routeros
/user/group/add name=mikrozia-nat policy=read,write,api,policy,test,ftp
/user/add name=mikrozia-nat group=mikrozia-nat password="YOUR_STRONG_API_PASSWORD"
/ip/service/set api disabled=no port=8728 address=172.16.10.0/24
```

> Если ваш firewall `input` блокирует трафик с `br-mikrozia`, разрешите доступ из `172.16.10.0/24` на TCP-порт `8728` роутера.

### 6. Первичная настройка в панели

1. Откройте панель по адресу `http://<YOUR_ROUTER_IP>:2053` (после открытия порта `2053` вашим правилом доступа в RouterOS) и войдите с `MIKROZIA_ADMIN_USERNAME` / `MIKROZIA_ADMIN_PASSWORD`.
2. Перейдите в **Settings → RouterOS → Connection & NAT** и укажите:
   - **RouterOS API Host:** `172.16.10.1`
   - **API Port:** `8728`
   - **Username:** `mikrozia-nat`
   - **Password:** `YOUR_STRONG_API_PASSWORD`
   - Нажмите **Test Connection**, затем **Save** *(опционально включите **Managed NAT** для автосинхронизации правил проброса портов)*.
3. Перейдите в **Settings → General → Certificates**, чтобы выпустить SSL-сертификат Let's Encrypt в один клик (**HTTP-01** с временным портом 80 или **Cloudflare DNS-01**).

---

## Поддержка, сообщество и новости

- **Официальный Telegram-бот:** **[@mikrozia_bot](https://t.me/mikrozia_bot)** — поддержка, помощь в диагностике, материалы по настройке и уведомления о релизах.
- **Полная документация:** [https://echodev7.github.io/Mikrozia/](https://echodev7.github.io/Mikrozia/)
- **Руководство CHR (персидский):** [docs/MIKROZIA_CHR_INSTALL_FA.md](docs/MIKROZIA_CHR_INSTALL_FA.md)
- **Ошибки и предложения:** [GitHub Issues](https://github.com/EchoDev7/Mikrozia/issues)

---

## Контракт выполнения (Runtime Contract)

| Параметр | Значение |
|---|---|
| База данных и настройки панели | `/etc/x-ui` (том `MIKROZIA_DATA`) |
| TLS-сертификаты и состояние ACME | `/root/cert` (том `MIKROZIA_CERT`) |
| `HOME` | `/root` |
| Внутренний порт панели | `2053/TCP` |
| Внутренний порт подписки | `2096/TCP` |
| Утилиты firewall хоста в образе | Нет |
| Логи | `stdout`/`stderr` → лог контейнера RouterOS |
| Автозапуск при загрузке | Включён |
| Память (`high / max`) | `512M / 1024M` |

Стандартные пути сертификата ACME для `vpn.yourdomain.com`:

```text
/root/cert/vpn.yourdomain.com/fullchain.pem
/root/cert/vpn.yourdomain.com/privkey.pem
```

### Жизненный цикл контейнера и CLI `x-ui`

#### Вход в оболочку контейнера (Container Shell)

Подключитесь к роутеру MikroTik по **SSH** или откройте **New Terminal** в **WinBox / WebFig**, затем подключитесь к работающему контейнеру:

```routeros
/container/shell [find where comment="[Mikrozia:container] Container"]
```

> **Совет:** Если комментарий контейнера изменён, выполните `/container/print`, узнайте его индекс (например `0`) и войдите через `/container/shell 0`.
> Чтобы выйти из оболочки контейнера без остановки Mikrozia, введите `exit` или нажмите `Ctrl+D`.

#### Команды `x-ui` CLI (Внутри контейнера)

| Команда | Поведение в RouterOS Container |
|---|---|
| `x-ui` | Открывает интерактивное меню управления (`0–16`: настройки, порт/путь, перезагрузка/рестарт, статус, логи, TLS/ACME, база данных) |
| `x-ui version` | Показывает текущую версию Mikrozia |
| `x-ui status` | Показывает статус панели и Xray |
| `x-ui restart` | Перезагружает веб-сервер панели (`SIGHUP`) и перезапускает Xray (`SIGUSR1`) без остановки контейнера |
| `x-ui restart-xray` | Перезапускает только Xray (`SIGUSR1`) |
| `x-ui start` / `stop` / `enable` / `disable` | Никогда не меняет жизненный цикл контейнера; выводит эквивалентную команду RouterOS `/container/...` для `[find where comment="[Mikrozia:container] Container"]` |
| `x-ui settings` | Показывает текущие настройки панели (секреты скрыты) |
| `x-ui setting [flags]` | Прямая неинтерактивная настройка через CLI |
| `x-ui log` | Просмотр логов приложения панели |
| `x-ui cert [flags]` | Настройка путей к TLS-сертификату и приватному ключу |
| `x-ui acme <command>` | Выпуск, продление или проверка ACME-сертификатов в `/root/cert` |
| `x-ui routeros-api` | Выводит готовые команды настройки RouterOS API для `mikrozia-nat` |
| `x-ui migrateDB [file]` | Конвертация SQLite `.db` ↔ `.dump` (автоопределение направления) |

#### Управление жизненным циклом контейнера из RouterOS

```routeros
/container/restart [find where comment="[Mikrozia:container] Container"]
/container/stop [find where comment="[Mikrozia:container] Container"]
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
```

---

## Обновление и откат (Rollback)

База данных и TLS-сертификаты хранятся на постоянных томах, а каждая версия использует собственный `root-dir`:

- **Обновление из панели (Рекомендуется):** Откройте **Settings → RouterOS → Updates**, подготовьте новый образ и выполните переключение в один клик с опциональной очисткой предыдущего контейнера.
- **Ручное обновление / Мгновенный откат:**
  1. Сделайте резервную копию `containers/mikrozia/data` и `containers/mikrozia/cert`.
  2. Остановите текущий контейнер.
  3. Добавьте новый контейнер с новым тегом версии и новым `root-dir`, переиспользовав `MIKROZIA_DATA`, `MIKROZIA_CERT` и `MIKROZIA_ENV`.
  4. Запустите и проверьте новый контейнер; сохраните старый до проверки для мгновенного отката.

Никогда не используйте обновление на месте (in-place) для перезаписи RootFS контейнера.

---

## Ограничения

- Образ намеренно не содержит Fail2ban, iptables, nftables и UFW.
- Ограничение по IP на базе Fail2ban недоступно в RouterOS Container (сохранённые данные пользователей в безопасности). Квоты трафика и сроки действия работают штатно.
- Стандартный `docker compose` не запускается напрямую внутри `/container` RouterOS.
- Возможности ядра хоста (kernel BBR sysctl, kernel AmneziaWG, TUN/TProxy) не предполагаются; используются userspace-аналоги (`amneziawg-go`, TUIC/QUIC BBR).

---

## Исходный проект и лицензия

- Репозиторий: [EchoDev7/Mikrozia](https://github.com/EchoDev7/Mikrozia) (первоначальный форк MHSanaei/3x-ui v3.11.0)
- Xray: [XTLS/Xray-core](https://github.com/XTLS/Xray-core)
- Бот поддержки и анонсов: [@mikrozia_bot](https://t.me/mikrozia_bot)
- Сборка из исходников и участие: [CONTRIBUTING.md](CONTRIBUTING.md)
- Лицензия: [GPL-3.0](LICENSE)
