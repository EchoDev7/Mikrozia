[English](/README.md) | [فارسی](/README.fa_IR.md) | [العربية](/README.ar_EG.md) | [中文](/README.zh_CN.md) | [Español](/README.es_ES.md) | [Русский](/README.ru_RU.md) | [Türkçe](/README.tr_TR.md) | [Upstream history](/README.upstream.md)

<p align="center">
  <img src="media/mikrozia-readme.svg" alt="Mikrozia" width="280" />
</p>

<h1 align="center">Mikrozia — RouterOS-Native Xray Control Panel</h1>

<p align="center">
  <strong>An independent, immutable, multi-architecture Xray &amp; AmneziaWG control panel purpose-built for MikroTik RouterOS Container (CHR &amp; ARM).</strong>
</p>

<p align="center">
  <a href="https://hub.docker.com/r/echodev7/mikrozia"><img src="https://img.shields.io/badge/Docker%20Hub-echodev7%2Fmikrozia-2496ED.svg?logo=docker&logoColor=white" alt="Docker Hub" /></a>
  <a href="https://github.com/EchoDev7/Mikrozia/releases/latest"><img src="https://img.shields.io/badge/release-v2.1.0--mikrozia-2EA043.svg" alt="Release v2.1.0-mikrozia" /></a>
  <a href="https://mikrotik.com"><img src="https://img.shields.io/badge/RouterOS-7.25%2B-D92B4B.svg" alt="RouterOS 7.25+" /></a>
  <a href="https://t.me/mikrozia_bot"><img src="https://img.shields.io/badge/Telegram-@mikrozia__bot-26A5E4.svg?logo=telegram&logoColor=white" alt="Telegram Support Bot" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPLv3-blue.svg" alt="License GPL-3.0" /></a>
</p>

<p align="center">
  <a href="https://echodev7.github.io/Mikrozia/">Documentation</a> ·
  <a href="docs/MIKROZIA_CHR_INSTALL_FA.md">Persian CHR Guide</a> ·
  <a href="https://github.com/EchoDev7/Mikrozia/releases">Releases</a> ·
  <a href="https://t.me/mikrozia_bot">Support &amp; Updates Bot (@mikrozia_bot)</a>
</p>

---

## Why Mikrozia?

Mikrozia is engineered from the ground up around the **MikroTik RouterOS Container** contract — with **CHR `x86_64`** as the first-class reference platform alongside `arm64/v8` and `arm/v7`. Every binary is pinned and checksum-verified at image build time, user data lives exclusively on persistent mounts, and RouterOS integration stays transparent, auditable, and strictly opt-in.

### Key Features in `v2.1.0-mikrozia`

- **RouterOS-Native Overview Dashboard:**
  - Symmetrical **2×3 KPI grid** (`CPU`, `RAM`, `Clients`, `Top Inbounds`, `Storage`, `SSL Certificate`) with click-through quick navigation to Clients, Inbounds, and Certificate settings.
  - Full-width **Live 60s Throughput Sparkline** (`Overall Speed`) reading exact 1s upload/download rates from MikroTik `/interface/monitor-traffic` and persistent `Sent/Received` byte totals from `/interface/print` on `veth` (matching WinBox/WebFig and surviving container upgrades).
  - **RouterOS & NAT Health strip** displaying board/architecture, RouterOS version, live Managed NAT sync/drift status, RouterOS host uptime, and container + WAN network addresses behind a privacy eye-toggle.
  - **Actionable Alerts & Update Badge:** Silent when healthy; surfaces direct-action alerts for resource pressure, RouterOS API errors, Managed NAT drift, SSL expiry (< 14 days), Port 80 left open with active SSL, RouterOS clock skew (> 60s), and new Mikrozia releases.
- **In-Panel SSL Certificate Issuance & Renewal (ACME / Let's Encrypt):**
  - Issue and renew TLS certificates directly inside **Settings → General → Certificates** using the bundled, checksum-verified `acme.sh` client — stored persistently under `/root/cert/<domain>/`.
  - **HTTP-01 (Port 80):** One-click issuance with optional **automatic temporary Port 80 NAT rule** (`mikrozia:managed:acme:http01`) — pre-flight checks `/ip/service` (`www:80`) and unmanaged NAT conflicts, opens Port 80 only for the challenge, and unconditionally removes it via `defer` (plus automatic orphan cleanup on container startup).
  - **Cloudflare DNS-01 (Auto-Renew):** Least-privilege Cloudflare API token (`Zone:DNS:Edit`) with automatic renewal via Mikrozia's built-in scheduler and zero Port 80 exposure.
  - **Flexible Targets (`Panel + Subscription` / `Panel Only` / `Subscription Only`):** Start with one shared domain or separate your Subscription domain at any time; renewals automatically preserve separate Panel and Subscription certificates and live-reload TLS listeners with atomic rollback on failure.
- **Unified RouterOS API Integration & Opt-in Managed NAT:**
  - Configure one dedicated RouterOS API account in **Settings → RouterOS** to power live telemetry, container status/logs/restart, read-only pre-flight diagnostics, Managed NAT, and in-panel Docker Hub updates.
  - **Managed NAT (Opt-in):** Off by default. When enabled, reconciles only Mikrozia-tagged rules (`mikrozia:managed:inbound:*` and optional `mikrozia:managed:service:panel|sub`), displays live per-inbound NAT badges with RouterOS byte/packet counters, supports automatic WAN interface detection, and never touches operator-owned firewall/NAT rules.
- **Zero-SSH In-Panel Updates:** Stage, cut over, and auto-clean previous container versions directly from **Settings → RouterOS → Updates** while reusing your persistent mounts.
- **Environment-Owned Admin Account:** `MIKROZIA_ADMIN_USERNAME` and `MIKROZIA_ADMIN_PASSWORD` are the sole authoritative source for the panel administrator account (no default credentials and no plaintext secrets printed to logs).
- **Userspace AmneziaWG & Full Xray Protocol Suite:** Runs `amneziawg-go` purely in userspace alongside VLESS, VMess, Trojan, Shadowsocks, Hysteria2, TUIC, MASQUE, XHTTP, and Reality.

> **Network ownership:** By default, Mikrozia never creates or modifies RouterOS firewall, NAT, port-forward, masquerade, routing, or access-control rules. Managed RouterOS NAT Integration and temporary ACME Port 80 handling are strictly opt-in, scoped exclusively to Mikrozia-tagged rules, and never modify operator-created rules.

---

## Current Release

```text
echodev7/mikrozia:v2.1.0-mikrozia
```

Published multi-architecture OCI images (built, started, and smoke-tested in CI):

| Architecture | Target Platform |
|---|---|
| `linux/amd64` | MikroTik CHR `x86_64` (reference platform) |
| `linux/arm64/v8` | ARM64 routers (e.g., RB5009, CCR2004, CCR2116, hAP ax²) |
| `linux/arm/v7` | ARM 32-bit routers with container support |

Always pin a versioned tag in production instead of `latest`.

---

## Requirements (CHR / RouterOS)

- **RouterOS `7.25.0` or newer** (Stable channel) with the matching `container` extra package
- **Device Mode** enabled with `container=yes` (requires cold reboot)
- At least **2 GiB RAM** and **2 GiB free storage** (CHR `x86_64` recommended for first-time setup)

---

## Quick Install (RouterOS 7.25+)

Run the following steps in **RouterOS Terminal** or **WinBox**. If `172.16.10.0/24` or the default names are already in use, adjust them consistently across all commands.

> **Need interactive help during installation?** Open our official Telegram bot **[@mikrozia_bot](https://t.me/mikrozia_bot)** for guided setup, troubleshooting, and release notifications. *(Clean-CHR acceptance for `P1-CHR-01` is tracked in the project ledger; always test on a temporary CHR before production deployment.)*

### 1. Create Persistent Directories

```routeros
/file/add name=containers type=directory
/file/add name=containers/mikrozia type=directory
/file/add name=containers/mikrozia/data type=directory
/file/add name=containers/mikrozia/cert type=directory
/file/add name=containers/mikrozia/tmp type=directory
```

*(Skip any `/file/add` line for a directory that already exists.)*

### 2. Create Bridge & Container VETH

```routeros
/interface/bridge/add name=br-mikrozia comment="[Mikrozia:container] Bridge"
/ip/address/add address=172.16.10.1/24 interface=br-mikrozia comment="[Mikrozia:container] Gateway"
/interface/veth/add name=veth-mikrozia address=172.16.10.2/24 gateway=172.16.10.1 comment="[Mikrozia:container] VETH"
/interface/bridge/port/add bridge=br-mikrozia interface=veth-mikrozia comment="[Mikrozia:container] Bridge Port"
```

### 3. Configure Persistent Mounts & Admin Environment

```routeros
/container/mounts/add list=MIKROZIA_DATA src=containers/mikrozia/data dst="/etc/x-ui" comment="[Mikrozia:container] Data Mount"
/container/mounts/add list=MIKROZIA_CERT src=containers/mikrozia/cert dst="/root/cert" comment="[Mikrozia:container] Cert Mount"
/container/envs/add list=MIKROZIA_ENV key=XUI_PORT value="2053" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=HOME value="/root" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_USERNAME value="YOUR_ADMIN_USERNAME" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_PASSWORD value="YOUR_STRONG_PASSWORD" comment="[Mikrozia:container] Environment"
```

> **Sensitivity notice:** RouterOS container environment variables are configuration, not a secret store. Anyone who can read or export RouterOS configuration can read `/container/envs`. `MIKROZIA_ADMIN_USERNAME` and `MIKROZIA_ADMIN_PASSWORD` must be supplied **together**; supplying only one fails closed at startup. Mikrozia never prints these values to logs or returns them via API.

### 4. Pull, Verify & Start the Container

```routeros
/container/config/set registry-url="https://registry-1.docker.io" tmpdir=containers/mikrozia/tmp
/container/add remote-image="echodev7/mikrozia:v2.1.0-mikrozia" interface=veth-mikrozia root-dir=containers/mikrozia/root-v2.1.0-mikrozia mountlists="MIKROZIA_DATA,MIKROZIA_CERT" envlist=MIKROZIA_ENV dns="1.1.1.1,8.8.8.8" memory-high=512M memory-max=1024M logging=yes start-on-boot=yes comment="[Mikrozia:container] Container"
```

Wait for extraction to finish, then start:

```routeros
/container/print detail
/log/print follow-only where topics~"container"
/container/start [find where comment="[Mikrozia:container] Container"]
```

### 5. Connect RouterOS API (Required for Full Panel Functionality)

Live RouterOS telemetry (`CPU`, `RAM`, `Uptime`, exact `veth` `Overall Speed`), container logs/restart, one-click SSL Port 80 handling, Managed NAT, pre-flight diagnostics, and in-panel Docker Hub updates all use one dedicated RouterOS API account.

Run these commands in **RouterOS Terminal** to create a dedicated, container-subnet-only API user (never exposed to WAN):

```routeros
/user/group/add name=mikrozia-nat policy=read,write,api,policy,test,ftp
/user/add name=mikrozia-nat group=mikrozia-nat password="YOUR_STRONG_API_PASSWORD"
/ip/service/set api disabled=no port=8728 address=172.16.10.0/24
```

> If your RouterOS input firewall drops traffic from `br-mikrozia`, make sure `172.16.10.0/24` is allowed to reach TCP port `8728` on the router.

### 6. First-Time Panel Setup

1. Open the panel at `http://<YOUR_ROUTER_IP>:2053` (after exposing port `2053` through your preferred RouterOS access rule) and sign in with `MIKROZIA_ADMIN_USERNAME` / `MIKROZIA_ADMIN_PASSWORD`.
2. Go to **Settings → RouterOS → Connection & NAT** and enter:
   - **RouterOS API Host:** `172.16.10.1`
   - **API Port:** `8728`
   - **Username:** `mikrozia-nat`
   - **Password:** `YOUR_STRONG_API_PASSWORD`
   - Click **Test Connection** to verify, then **Save** *(optionally enable **Managed NAT** to let Mikrozia sync inbound port-forwarding rules automatically)*.
3. Go to **Settings → General → Certificates** to issue a Let's Encrypt SSL certificate for your domain in one click (**HTTP-01** with automatic temporary Port 80 or **Cloudflare DNS-01**).

---

## Support, Community & Announcements

Need help with RouterOS setup, SSL certificates, Managed NAT, or want to stay updated on new Mikrozia releases?

- **Official Telegram Bot:** **[@mikrozia_bot](https://t.me/mikrozia_bot)** — user support, troubleshooting assistance, setup resources, and release notifications.
- **Full Documentation:** [https://echodev7.github.io/Mikrozia/](https://echodev7.github.io/Mikrozia/)
- **Persian CHR Install & Troubleshooting Guide:** [docs/MIKROZIA_CHR_INSTALL_FA.md](docs/MIKROZIA_CHR_INSTALL_FA.md)
- **Bug Reports & Feature Requests:** [GitHub Issues](https://github.com/EchoDev7/Mikrozia/issues)

---

## Runtime Contract

| Item | Value |
|---|---|
| Database & panel settings | `/etc/x-ui` (`MIKROZIA_DATA` mount) |
| TLS certificates & ACME state | `/root/cert` (`MIKROZIA_CERT` mount) |
| `HOME` | `/root` |
| Internal panel port | `2053/TCP` |
| Internal subscription port | `2096/TCP` |
| Host firewall tools in image | None |
| Logs | `stdout`/`stderr` → RouterOS container log |
| Start on boot | Enabled |
| Memory high / max | `512M / 1024M` |

Standard ACME certificate paths for `vpn.yourdomain.com`:

```text
/root/cert/vpn.yourdomain.com/fullchain.pem
/root/cert/vpn.yourdomain.com/privkey.pem
```

### Container Lifecycle & `x-ui` CLI

#### Entering the Container Shell

Connect to your MikroTik router via **SSH** or open **New Terminal** in **WinBox / WebFig**, then attach to the running Mikrozia container:

```routeros
/container/shell [find where comment="[Mikrozia:container] Container"]
```

> **Tip:** If your container uses a different comment, run `/container/print` to see its index number (for example `0`) and enter with `/container/shell 0`.
> To leave the container shell and return to RouterOS without stopping Mikrozia, type `exit` or press `Ctrl+D`.

#### `x-ui` CLI Commands (Inside the Container)

Once inside the shell, run `x-ui` for the interactive management menu (`0–16`) or invoke any subcommand directly:

| Command | Behavior in RouterOS Container |
|---|---|
| `x-ui` | Opens the interactive management menu (`0–16`: settings, port/base-path, reload/restart, status, logs, TLS/ACME certificates, database tools) |
| `x-ui version` | Shows the running Mikrozia release version |
| `x-ui status` | Shows panel and Xray runtime status |
| `x-ui restart` | Reloads the panel web server (`SIGHUP`) and restarts Xray (`SIGUSR1`) without stopping the container |
| `x-ui restart-xray` | Restarts Xray only (`SIGUSR1`) |
| `x-ui start` / `stop` / `enable` / `disable` | Never mutates the container lifecycle; prints the equivalent RouterOS `/container/...` command targeting `[find where comment="[Mikrozia:container] Container"]` |
| `x-ui settings` | Displays current panel settings (secrets redacted) |
| `x-ui setting [flags]` | Direct non-interactive CLI setting configuration |
| `x-ui log` | Views panel application logs |
| `x-ui cert [flags]` | Configures panel TLS certificate and private key paths |
| `x-ui acme <command>` | Issues, renews, or inspects ACME TLS certificates under `/root/cert` |
| `x-ui routeros-api` | Prints the copy-paste RouterOS API setup commands for `mikrozia-nat` |
| `x-ui migrateDB [file]` | Converts SQLite `.db` ↔ `.dump` (auto-detects direction) |

#### Container Lifecycle from RouterOS

To start, stop, restart, or follow logs of the container from RouterOS Terminal or WinBox:

```routeros
/container/restart [find where comment="[Mikrozia:container] Container"]
/container/stop [find where comment="[Mikrozia:container] Container"]
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
```

---

## Updating & Rollback

Database state and TLS certificates live on persistent mounts, while each version uses its own versioned `root-dir`:

- **In-Panel Update (Recommended):** Open **Settings → RouterOS → Updates**, stage the new versioned image, and trigger one-click cutover with optional automatic cleanup of the previous container.
- **Manual Update / Instant Rollback:**
  1. Back up `containers/mikrozia/data` and `containers/mikrozia/cert`.
  2. Stop the running container.
  3. Add a new container with the new versioned tag and a new `root-dir`, reusing `MIKROZIA_DATA`, `MIKROZIA_CERT`, and `MIKROZIA_ENV`.
  4. Start and verify the new container, keeping the previous container until verified for instant rollback.

Never use an in-place updater to overwrite the container RootFS.

---

## Releases & Local Docker Build

- Release workflow: `.github/workflows/docker.yml`
- Required GitHub Secrets: `DOCKER_HUB_USERNAME`, `DOCKER_HUB_TOKEN`
- Release tag format: `v<major>.<minor>.<patch>-mikrozia` (e.g. `v2.1.0-mikrozia`)
- CI builds and smoke-tests all three architectures before publishing `amd64`, `arm64`, and `arm/v7` images with SBOM, provenance, and digests to `echodev7/mikrozia`.

To build the Docker image locally, pass the pinned version files as build arguments:

```bash
docker build \
  --build-arg MIKROZIA_VERSION="$(cat MIKROZIA_VERSION)" \
  --build-arg XRAY_VERSION="$(tr -d '[:space:]' < XRAY_VERSION)" \
  --build-arg MTG_VERSION="$(tr -d '[:space:]' < MTG_VERSION)" \
  -t mikrozia:local .
```

## Limitations

- The image intentionally contains no Fail2ban, iptables, nftables, or UFW.
- Fail2ban-based IP Limit enforcement is unavailable in RouterOS Container (stored user data is preserved safely). Traffic quotas and expiry work normally.
- Standard `docker compose` does not run directly inside RouterOS `/container`.
- Host-kernel features (kernel BBR sysctl, kernel AmneziaWG, TUN/TProxy) are not assumed; userspace equivalents (`amneziawg-go`, TUIC/QUIC BBR) are used instead.

## Testing

```bash
go test ./...
python3 -m unittest discover -s tests -p 'test_*.py'
bash -n DockerEntrypoint.sh
sh -n DockerInit.sh
bash -n x-ui.sh
```

## Upstream & License

- Repository: [EchoDev7/Mikrozia](https://github.com/EchoDev7/Mikrozia) (originally forked from MHSanaei/3x-ui v3.11.0)
- Xray: [XTLS/Xray-core](https://github.com/XTLS/Xray-core)
- Support & Announcements Bot: [@mikrozia_bot](https://t.me/mikrozia_bot)
- License: [GPL-3.0](LICENSE)
