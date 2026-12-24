[English](/README.md) · [فارسی](/README.fa_IR.md) · [Official Docs (EN)](https://echodev7.github.io/Mikrozia/) · [مستندات فارسی](https://echodev7.github.io/Mikrozia/fa/)

<p align="center">
  <img src="media/mikrozia-readme.svg" alt="Mikrozia" width="300" />
</p>

<h1 align="center">Mikrozia — RouterOS-Native Xray, AmneziaWG &amp; ISP Health Panel</h1>

<p align="center">
  <strong>An independent, immutable, multi-architecture control panel for Xray-core, AmneziaWG, and MTProto — purpose-built for MikroTik RouterOS Container (CHR &amp; ARM) with real-time <em>Mikrozia Insight</em> ISP Health intelligence.</strong>
</p>

<p align="center">
  <a href="https://github.com/EchoDev7/Mikrozia/stargazers"><img src="https://img.shields.io/github/stars/EchoDev7/Mikrozia?style=for-the-badge&logo=github&color=f59e0b" alt="GitHub Stars" /></a>
  <a href="https://hub.docker.com/r/echodev7/mikrozia"><img src="https://img.shields.io/docker/pulls/echodev7/mikrozia?style=for-the-badge&logo=docker&color=2496ED" alt="Docker Pulls" /></a>
  <a href="https://github.com/EchoDev7/Mikrozia/releases/latest"><img src="https://img.shields.io/badge/Release-v3.11.11--mikrozia-D92B4B.svg?style=for-the-badge" alt="Release v3.11.11-mikrozia" /></a>
  <a href="https://echodev7.github.io/Mikrozia/"><img src="https://img.shields.io/badge/Docs-Official%20Guide-3E73AD.svg?style=for-the-badge&logo=readthedocs&logoColor=white" alt="Official Docs" /></a>
  <a href="https://mikrotik.com"><img src="https://img.shields.io/badge/RouterOS-7.25%2B-E5B32E.svg?style=for-the-badge" alt="RouterOS 7.25+" /></a>
  <a href="https://t.me/Mikrozia"><img src="https://img.shields.io/badge/Telegram-@Mikrozia-26A5E4.svg?style=for-the-badge&logo=telegram&logoColor=white" alt="Telegram Channel" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPLv3-2EA043.svg?style=for-the-badge" alt="License GPL-3.0" /></a>
</p>

<p align="center">
  <a href="#-flagship-mikrozia-insight-real-time-isp-health"><strong>🎯 ISP Health (Insight)</strong></a> ·
  <a href="https://echodev7.github.io/Mikrozia/docs/guide/installation/">Install on RouterOS</a> ·
  <a href="https://echodev7.github.io/Mikrozia/docs/panel-guide/">Complete Panel Guide</a> ·
  <a href="https://echodev7.github.io/Mikrozia/fa/">مستندات فارسی</a> ·
  <a href="https://t.me/mikrozia_bot">Support Bot (@mikrozia_bot)</a>
</p>

> **⭐ If Mikrozia helps you run faster, more resilient RouterOS tunnels, please star this repository!** Stars help more MikroTik and self-hosted engineers discover the project and keep development moving fast.

<p align="center">
  <a href="https://echodev7.github.io/Mikrozia/">
    <img src="docs/public/images/guide/01-overview-dark.png" alt="Mikrozia RouterOS-Native Overview Dashboard" width="920" />
  </a>
</p>

---

## 🎯 Flagship: Mikrozia Insight (Real-Time ISP Health)

**Stop guessing which protocol, port, or server still works on your users' ISPs.** Built natively into Mikrozia (`/panel/isp-health`), **Mikrozia Insight** correlates live passive telemetry across **every enabled inbound** (local & remote nodes) with zero RouterOS firewall modifications:

| Insight Module | What It Does Automatically |
| --- | --- |
| **📊 Live ISP × Inbound Health Matrix** | Real-time `0–100` score per operator & inbound, **6h-vs-24h trend deltas (`▲` / `▼`)**, 24h hourly health bar, 2-axis freeze panes, fullscreen mode, automatic internet scanner filtering (`Show scanners`), and regional/province tagging. |
| **🔌 Read-Only MikroTik Conntrack + Xray + AmneziaWG** | Reads live RouterOS Conntrack over a single persistent API session (plus automatic Linux `/proc/net/nf_conntrack` fallback on VPS/Docker nodes) to detect UDP blackholing (`!seen-reply`), TCP SYN drops, DPI early resets, speed throttling, and client switch-aways. |
| **🔎 Per-User Health Lookup** | Search any subscriber username (e.g., `Mehdi`) to immediately see their ISP, region/province, client app (`Happ`, `v2rayNG`, `V2Box`, `Hiddify`, `Clash`), connected inbounds, traffic volume, and recent drops or switch-aways. |
| **💡 Smart Config Blueprints (1-Click Deploy)** | Synthesizes the highest-scoring protocol, port, transport, REALITY/TLS SNI, and node combination overall and per ISP — with **1-Click Create Inbound** and optional client-group attachment. |
| **📡 Probing Radar & Smart Alerts** | Detects pre-block probing bursts, **UDP/QUIC protocol whitelisting**, **speed throttling**, ISP-wide outages vs. single-node blocks, Master ↔ Remote Node link latency, and MikroTik gateway ping — with **30m-cooldown Telegram alerts** and **1-Click Port/SNI Rotation**. |
| **⚡ 1-Click ISP-Aware Sub Sorting & Auto-Quarantine** | Ranks every subscriber's subscription configs by live health on their current ISP, optionally hides confirmed-blocked paths (always keeping a fallback), and includes a live **ISP Subscription Order Simulator**. |

---

## Visual Tour

| Inbounds &amp; Protocols | Clients, Groups &amp; HWID |
| :---: | :---: |
| <img src="docs/public/images/guide/02-inbounds-dark.png" alt="Inbounds and Protocols" width="440" /> | <img src="docs/public/images/guide/03-clients-dark.png" alt="Clients, Groups and HWID" width="440" /> |
| **ACME TLS Certificates** | **Managed RouterOS NAT &amp; Updates** |
| <img src="docs/public/images/guide/04-certificates-dark.png" alt="In-Panel ACME Certificates" width="440" /> | <img src="docs/public/images/guide/05-routeros-nat-dark.png" alt="Managed RouterOS NAT and Diagnostics" width="440" /> |

---

## Why Mikrozia?

Mikrozia is engineered from the ground up around the **MikroTik RouterOS Container** contract — with **CHR `x86_64`** as the first-class reference platform alongside `arm64/v8` and `arm/v7`. Every binary is pinned and checksum-verified at image build time, user data lives exclusively on persistent mounts (`/etc/x-ui` and `/root/cert`), and RouterOS integration stays transparent, auditable, and strictly opt-in.

<p align="center">
  <img src="docs/public/images/guide/mikrozia-architecture.jpg" alt="Mikrozia Architecture on MikroTik RouterOS" width="840" />
</p>

| Capability | What Mikrozia Gives You in `v3.11.11-mikrozia` |
| --- | --- |
| **Mikrozia Insight (ISP Health)** | Real-time ISP × Inbound heatmap, 6h-vs-24h trend deltas (`▲`/`▼`), Per-User Health Lookup, Smart Config Blueprints, Probing Radar, 1-click ISP-Aware Sub Sorting, Auto-Quarantine, and Telegram Smart Alerts. |
| **RouterOS-Native Telemetry** | 2×3 KPI grid (`CPU`, `RAM`, `Clients`, `Top Inbounds`, `Storage`, `SSL`), live 60s `veth` throughput sparkline from `/interface/monitor-traffic`, RouterOS health bar, and actionable drift/expiry alerts. |
| **Opt-in Managed NAT &amp; Diagnostics** | Automatic `dst-nat` sync scoped strictly to `mikrozia:managed:*` rules with live RouterOS counters, plus read-only Pre-flight Diagnostics for disk, Conntrack, VETH, and port conflicts. |
| **In-Panel ACME SSL (`Let's Encrypt`)** | One-click `HTTP-01` (with temporary Port 80 handling) and auto-renewed `Cloudflare DNS-01` stored under `/root/cert`, supporting separate Panel &amp; Subscription domains. |
| **Modern Anti-DPI Protocol Suite** | `Xray-core v26.11.9`, `VLESS` (`ML-KEM-768`), `XHTTP` (`XMUX`), `REALITY` (+ Auto-Failover &amp; target scanner), `Hysteria2`, `TUIC v5`, userspace `AmneziaWG`, and `MTProto` (`mtg v1.17.0`). |
| **Zero-SSH Updates &amp; AI Automation** | One-click image updates from **Settings → RouterOS → Updates**, built-in **MCP server** (`/panel/api/mcp`), **HWID** device limits/bans, multi-node `mTLS`, and **Telegram / Discord** bots. |

> **Network ownership:** By default, Mikrozia never creates or modifies RouterOS firewall, NAT, port-forward, masquerade, routing, or access-control rules. Managed RouterOS NAT Integration and temporary ACME Port 80 handling are strictly opt-in, scoped exclusively to Mikrozia-tagged rules, and never modify operator-created rules.

---

## Current Release

```text
echodev7/mikrozia:v3.11.11-mikrozia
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

> Ensure `172.16.10.0/24` has outbound internet access via your RouterOS NAT (`masquerade`) policy so the container can issue SSL certificates, check for updates, and route Xray outbound traffic.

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
/container/add remote-image="echodev7/mikrozia:v3.11.11-mikrozia" interface=veth-mikrozia root-dir=containers/mikrozia/root-v3.11.11-mikrozia mountlists="MIKROZIA_DATA,MIKROZIA_CERT" envlist=MIKROZIA_ENV dns="1.1.1.1,8.8.8.8" memory-high=512M memory-max=1024M logging=yes start-on-boot=yes comment="[Mikrozia:container] Container"
```

Wait for extraction to finish, then start:

```routeros
/container/print detail
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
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

## Limitations

- The image intentionally contains no Fail2ban, iptables, nftables, or UFW.
- Fail2ban-based IP Limit enforcement is unavailable in RouterOS Container (stored user data is preserved safely). Traffic quotas and expiry work normally.
- Standard `docker compose` does not run directly inside RouterOS `/container`.
- Host-kernel features (kernel BBR sysctl, kernel AmneziaWG, TUN/TProxy) are not assumed; userspace equivalents (`amneziawg-go`, TUIC/QUIC BBR) are used instead.

---

## Upstream & License

- Repository: [EchoDev7/Mikrozia](https://github.com/EchoDev7/Mikrozia) (originally forked from MHSanaei/3x-ui v3.11.0)
- Xray: [XTLS/Xray-core](https://github.com/XTLS/Xray-core)
- Support & Announcements Bot: [@mikrozia_bot](https://t.me/mikrozia_bot)
- Building from Source & Contributing: [CONTRIBUTING.md](CONTRIBUTING.md)
- License: [GPL-3.0](LICENSE)
