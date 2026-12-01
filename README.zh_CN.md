[English](/README.md) | [فارسی](/README.fa_IR.md) | [العربية](/README.ar_EG.md) | [中文](/README.zh_CN.md) | [Español](/README.es_ES.md) | [Русский](/README.ru_RU.md) | [Türkçe](/README.tr_TR.md)

<p align="center">
  <img src="media/mikrozia-readme.svg" alt="Mikrozia" width="280" />
</p>

<h1 align="center">Mikrozia — RouterOS 原生 Xray 控制面板</h1>

<p align="center">
  <strong>专为 MikroTik RouterOS Container（CHR 与 ARM）打造的独立、不可变、多架构 Xray 与 AmneziaWG 控制面板。</strong>
</p>

<p align="center">
  <a href="https://hub.docker.com/r/echodev7/mikrozia"><img src="https://img.shields.io/badge/Docker%20Hub-echodev7%2Fmikrozia-2496ED.svg?logo=docker&logoColor=white" alt="Docker Hub" /></a>
  <a href="https://github.com/EchoDev7/Mikrozia/releases/latest"><img src="https://img.shields.io/badge/release-v2.5.0--mikrozia-2EA043.svg" alt="Release v2.5.0-mikrozia" /></a>
  <a href="https://mikrotik.com"><img src="https://img.shields.io/badge/RouterOS-7.25%2B-D92B4B.svg" alt="RouterOS 7.25+" /></a>
  <a href="https://t.me/mikrozia_bot"><img src="https://img.shields.io/badge/Telegram-@mikrozia__bot-26A5E4.svg?logo=telegram&logoColor=white" alt="Telegram Support Bot" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPLv3-blue.svg" alt="License GPL-3.0" /></a>
</p>

<p align="center">
  <a href="https://echodev7.github.io/Mikrozia/">在线文档</a> ·
  <a href="docs/MIKROZIA_CHR_INSTALL_FA.md">波斯语 CHR 指南</a> ·
  <a href="https://github.com/EchoDev7/Mikrozia/releases">发布版本</a> ·
  <a href="https://t.me/mikrozia_bot">支持与更新机器人 (@mikrozia_bot)</a>
</p>

---

## 为什么选择 Mikrozia？

Mikrozia 从底层围绕 **MikroTik RouterOS Container** 契约设计，以 **CHR `x86_64`** 为首选参考平台，同时支持 `arm64/v8` 与 `arm/v7`。所有二进制文件均在构建镜像时锁定版本并完成校验和验证，用户数据仅存于持久化挂载目录，RouterOS 集成保持透明、可审计且严格可选。

### `v2.5.0-mikrozia` 核心特性

- **RouterOS 原生概览仪表盘：**
  - 对称的 **2×3 KPI 网格**（`CPU`、`RAM`、`Clients`、`Top Inbounds`、`Storage`、`SSL Certificate`），支持点击快速跳转至客户端、入站和证书设置。
  - 全宽 **60 秒实时吞吐曲线（`Overall Speed`）**，通过 MikroTik `/interface/monitor-traffic` 读取精确的每秒上传/下载速率，并从 `veth` 的 `/interface/print` 读取持久化 `Sent/Received` 流量总计（与 WinBox/WebFig 一致，容器升级不丢失）。
  - **RouterOS 与 NAT 健康状态条：** 展示设备型号/架构、RouterOS 版本、Managed NAT 实时同步/漂移状态、RouterOS 运行时间，以及支持隐私切换的容器和 WAN IP 地址。
  - **可执行告警与更新徽章：** 健康时保持静默；针对资源压力、RouterOS API 异常、Managed NAT 漂移、SSL 证书即将过期（< 14 天）、SSL 启用后 80 端口未关闭、RouterOS 时钟偏差（> 60 秒）以及 Mikrozia 新版本提供直接告警。
- **面板内 SSL 证书签发与续期（ACME / Let's Encrypt）：**
  - 直接在 **Settings → General → Certificates** 中通过内置且校验和验证的 `acme.sh` 签发与续期 TLS 证书，持久化存储于 `/root/cert/<domain>/`。
  - **HTTP-01（80 端口）：** 一键签发，可选**自动临时 80 端口 NAT 规则**（`mikrozia:managed:acme:http01`）——前置检查 `/ip/service`（`www:80`）及非托管 NAT 冲突，仅在验证期间开放 80 端口并通过 `defer` 无条件关闭（容器启动时自动清理残留规则）。
  - **Cloudflare DNS-01（自动续期）：** 使用最小权限 Cloudflare API Token（`Zone:DNS:Edit`），由内置调度器自动续期，无需暴露 80 端口。
  - **灵活应用目标（`Panel + Subscription` / `Panel Only` / `Subscription Only`）：** 可先共用单域名，随时拆分订阅域名；续期时自动保留独立的面板与订阅证书，并支持失败原子回滚的在线重载。
- **统一 RouterOS API 集成与可选 Managed NAT：**
  - 在 **Settings → RouterOS** 配置单一专用 RouterOS API 账号，即可驱动实时遥测、容器状态/日志/重启、只读前置诊断、Managed NAT 及面板内 Docker Hub 更新。
  - **Managed NAT（可选）：** 默认关闭。启用后仅管理带 Mikrozia 标记的规则（`mikrozia:managed:inbound:*` 及可选的 `mikrozia:managed:service:panel|sub`），在各入站显示实时 NAT 状态与字节/数据包计数，自动识别 WAN 接口，绝不修改管理员手动规则。
- **免 SSH 面板内更新：** 直接在 **Settings → RouterOS → Updates** 拉取新版本、一键切换并可选自动清理旧容器，完整复用持久化挂载。
- **环境变量托管管理员账号：** `MIKROZIA_ADMIN_USERNAME` 与 `MIKROZIA_ADMIN_PASSWORD` 为面板管理员账号的唯一权威来源（无默认密码，日志永不打印明文凭据）。
- **用户态 AmneziaWG 与完整 Xray 协议栈：** 纯用户态运行 `amneziawg-go`，同时支持 VLESS、VMess、Trojan、Shadowsocks、Hysteria2、TUIC、MASQUE、XHTTP 与 Reality。
- **与 3x-ui `v3.12.0` 的安全与功能同步：** Xray-core `v26.11.9`、MTProto `mtg` `v1.17.0`、加固的会话 / 订阅 / 节点输入、**内置 MCP 服务器**（`/panel/api/mcp`，默认关闭）、**REALITY 自动故障转移**、**客户端用量与变更历史**、**HWID 设备封禁**、XHTTP 独立下载端点、跟随系统主题、AmneziaWG `vpn://` Outbound 导入以及 Subscription Balancer 诊断——全部适配不可变的 RouterOS 容器契约。

> **网络所有权：** 默认情况下，Mikrozia 绝不创建或修改任何 RouterOS 防火墙、NAT、端口转发、masquerade、路由或访问控制规则。Managed RouterOS NAT 与临时 ACME 80 端口规则均为严格可选，且仅作用于 Mikrozia 标记的规则。

---

## 当前版本

```text
echodev7/mikrozia:v2.5.0-mikrozia
```

已发布的多架构 OCI 镜像（均在 CI 中构建、启动并通过冒烟测试）：

| 架构 | 目标平台 |
|---|---|
| `linux/amd64` | MikroTik CHR `x86_64`（参考平台） |
| `linux/arm64/v8` | ARM64 路由器（如 RB5009、CCR2004、CCR2116、hAP ax²） |
| `linux/arm/v7` | 支持容器的 32 位 ARM 路由器 |

Always pin a versioned tag in production instead of `latest`.（生产环境请始终固定版本号标签，不要使用 `latest`。）

---

## 环境要求（CHR / RouterOS）

- **RouterOS `7.25.0` 或更高版本**（Stable 通道）及同版本 `container` 扩展包
- 已启用 **Device Mode** 的 `container=yes`（需冷重启）
- 至少 **2 GiB RAM** 和 **2 GiB 可用存储空间**（首次部署推荐使用 CHR `x86_64`）

---

## 快速安装（RouterOS 7.25+）

在 **RouterOS Terminal** 或 **WinBox** 中执行以下步骤。如 `172.16.10.0/24` 或默认名称已被占用，请在所有命令中保持一致地修改。

> **安装过程需要帮助？** 打开官方 Telegram 机器人 **[@mikrozia_bot](https://t.me/mikrozia_bot)** 获取安装引导、故障排查与新版本通知。*（纯净 CHR 验收项 `P1-CHR-01` 记录于项目台账中；上线生产前请先在测试 CHR 验证。）*

### 1. 创建持久化目录

```routeros
/file/add name=containers type=directory
/file/add name=containers/mikrozia type=directory
/file/add name=containers/mikrozia/data type=directory
/file/add name=containers/mikrozia/cert type=directory
/file/add name=containers/mikrozia/tmp type=directory
```

*（已存在的目录可跳过对应 `/file/add` 行。）*

### 2. 创建网桥与容器 VETH

```routeros
/interface/bridge/add name=br-mikrozia comment="[Mikrozia:container] Bridge"
/ip/address/add address=172.16.10.1/24 interface=br-mikrozia comment="[Mikrozia:container] Gateway"
/interface/veth/add name=veth-mikrozia address=172.16.10.2/24 gateway=172.16.10.1 comment="[Mikrozia:container] VETH"
/interface/bridge/port/add bridge=br-mikrozia interface=veth-mikrozia comment="[Mikrozia:container] Bridge Port"
```

> 请确保 `172.16.10.0/24` 已通过 RouterOS NAT（`masquerade`）策略访问公网，以便容器签发 SSL 证书、检查更新及转发 Xray 出站流量。

### 3. 配置持久化挂载与管理员环境变量

```routeros
/container/mounts/add list=MIKROZIA_DATA src=containers/mikrozia/data dst="/etc/x-ui" comment="[Mikrozia:container] Data Mount"
/container/mounts/add list=MIKROZIA_CERT src=containers/mikrozia/cert dst="/root/cert" comment="[Mikrozia:container] Cert Mount"
/container/envs/add list=MIKROZIA_ENV key=XUI_PORT value="2053" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=HOME value="/root" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_USERNAME value="YOUR_ADMIN_USERNAME" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_PASSWORD value="YOUR_STRONG_PASSWORD" comment="[Mikrozia:container] Environment"
```

> **安全提示：** RouterOS 容器环境变量属于配置项而非密钥库，任何可读取或导出 RouterOS 配置的用户均可查看 `/container/envs`。`MIKROZIA_ADMIN_USERNAME` 与 `MIKROZIA_ADMIN_PASSWORD` 必须**同时提供**，仅设置其一将在启动时安全拒绝。Mikrozia 绝不会在日志打印或通过 API 返回这些值。

### 4. 拉取镜像并启动容器

```routeros
/container/config/set registry-url="https://registry-1.docker.io" tmpdir=containers/mikrozia/tmp
/container/add remote-image="echodev7/mikrozia:v2.5.0-mikrozia" interface=veth-mikrozia root-dir=containers/mikrozia/root-v2.5.0-mikrozia mountlists="MIKROZIA_DATA,MIKROZIA_CERT" envlist=MIKROZIA_ENV dns="1.1.1.1,8.8.8.8" memory-high=512M memory-max=1024M logging=yes start-on-boot=yes comment="[Mikrozia:container] Container"
```

等待解压完成后启动：

```routeros
/container/print detail
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
```

### 5. 连接 RouterOS API（完整面板功能必需）

RouterOS 实时遥测（`CPU`、`RAM`、`Uptime`、`veth` 精确速率）、容器日志/重启、一键 SSL 80 端口托管、Managed NAT、前置诊断和面板内 Docker Hub 更新均依赖同一个专用 RouterOS API 账号。

在 **RouterOS Terminal** 中运行以下命令，创建仅限容器网段访问的专用 API 账号（绝不暴露到 WAN）：

```routeros
/user/group/add name=mikrozia-nat policy=read,write,api,policy,test,ftp
/user/add name=mikrozia-nat group=mikrozia-nat password="YOUR_STRONG_API_PASSWORD"
/ip/service/set api disabled=no port=8728 address=172.16.10.0/24
```

> 如果你的 RouterOS `input` 防火墙丢弃来自 `br-mikrozia` 的流量，请放行 `172.16.10.0/24` 访问路由器 TCP `8728` 端口。

### 6. 首次面板配置

1. 访问 `http://<YOUR_ROUTER_IP>:2053`（通过你在 RouterOS 中配置的访问规则放行 `2053` 端口），使用 `MIKROZIA_ADMIN_USERNAME` / `MIKROZIA_ADMIN_PASSWORD` 登录。
2. 前往 **Settings → RouterOS → Connection & NAT** 并填写：
   - **RouterOS API Host:** `172.16.10.1`
   - **API Port:** `8728`
   - **Username:** `mikrozia-nat`
   - **Password:** `YOUR_STRONG_API_PASSWORD`
   - 点击 **Test Connection** 验证后点击 **Save** *（可选开启 **Managed NAT** 以自动同步入站端口转发规则）*。
3. 前往 **Settings → General → Certificates**，一键为域名签发 Let's Encrypt SSL 证书（**HTTP-01** 自动临时 80 端口，或 **Cloudflare DNS-01**）。

---

## 支持、社区与公告

- **官方 Telegram 机器人：** **[@mikrozia_bot](https://t.me/mikrozia_bot)** — 用户支持、故障排查、部署资料与新版本发布通知。
- **完整文档：** [https://echodev7.github.io/Mikrozia/](https://echodev7.github.io/Mikrozia/)
- **波斯语 CHR 安装与排障指南：** [docs/MIKROZIA_CHR_INSTALL_FA.md](docs/MIKROZIA_CHR_INSTALL_FA.md)
- **问题反馈与功能建议：** [GitHub Issues](https://github.com/EchoDev7/Mikrozia/issues)

---

## 运行时契约

| 项目 | 值 |
|---|---|
| 数据库与面板设置 | `/etc/x-ui`（`MIKROZIA_DATA` 挂载） |
| TLS 证书与 ACME 状态 | `/root/cert`（`MIKROZIA_CERT` 挂载） |
| `HOME` | `/root` |
| 面板内部端口 | `2053/TCP` |
| 订阅内部端口 | `2096/TCP` |
| 镜像内宿主机防火墙工具 | 无 |
| 日志 | `stdout`/`stderr` → RouterOS 容器日志 |
| 开机自启 | 已启用 |
| 内存限制 (`high / max`) | `512M / 1024M` |

域名 `vpn.yourdomain.com` 的标准 ACME 证书路径：

```text
/root/cert/vpn.yourdomain.com/fullchain.pem
/root/cert/vpn.yourdomain.com/privkey.pem
```

### 容器生命周期与 `x-ui` CLI

#### 进入容器 Shell

通过 **SSH** 连接 MikroTik 路由器，或在 **WinBox / WebFig** 中打开 **New Terminal**，然后附加到运行中的 Mikrozia 容器：

```routeros
/container/shell [find where comment="[Mikrozia:container] Container"]
```

> **提示：** 如果修改了容器注释，请先运行 `/container/print` 查看编号（如 `0`），再执行 `/container/shell 0`。
> 退出容器 Shell 返回 RouterOS（不会停止 Mikrozia）：输入 `exit` 或按 `Ctrl+D`。

#### `x-ui` CLI 命令（容器内）

| 命令 | 在 RouterOS Container 中的行为 |
|---|---|
| `x-ui` | 打开交互式管理菜单（`0–16`：设置、端口/路径、重载/重启、状态、日志、TLS/ACME 证书、数据库工具） |
| `x-ui version` | 显示当前运行的 Mikrozia 版本 |
| `x-ui status` | 显示面板与 Xray 运行状态 |
| `x-ui restart` | 重载面板 Web 服务（`SIGHUP`）并重启 Xray（`SIGUSR1`），不停止容器 |
| `x-ui restart-xray` | 仅重启 Xray（`SIGUSR1`） |
| `x-ui start` / `stop` / `enable` / `disable` | 绝不更改容器生命周期；仅打印针对 `[find where comment="[Mikrozia:container] Container"]` 的等效 RouterOS `/container/...` 命令 |
| `x-ui settings` | 查看当前面板设置（敏感信息已脱敏） |
| `x-ui setting [flags]` | 非交互式命令行配置面板参数 |
| `x-ui log` | 查看面板应用日志 |
| `x-ui cert [flags]` | 配置面板 TLS 证书与私钥路径 |
| `x-ui acme <command>` | 在 `/root/cert` 下签发、续期或检查 ACME TLS 证书 |
| `x-ui routeros-api` | 打印 `mikrozia-nat` 的一键复制 RouterOS API 配置命令 |
| `x-ui migrateDB [file]` | 转换 SQLite `.db` ↔ `.dump`（自动检测方向） |

#### 在 RouterOS 中管理容器生命周期

```routeros
/container/restart [find where comment="[Mikrozia:container] Container"]
/container/stop [find where comment="[Mikrozia:container] Container"]
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
```

---

## 更新与回滚

数据库和 TLS 证书保存在持久化挂载中，每个版本使用独立的 `root-dir`：

- **面板内更新（推荐）：** 打开 **Settings → RouterOS → Updates**，拉取新版本镜像并一键切换，可选自动清理旧容器。
- **手动更新 / 即时回滚：**
  1. 备份 `containers/mikrozia/data` 与 `containers/mikrozia/cert`。
  2. 停止正在运行的容器。
  3. 使用新版本标签和新的 `root-dir` 创建新容器，复用 `MIKROZIA_DATA`、`MIKROZIA_CERT` 与 `MIKROZIA_ENV`。
  4. 启动并验证新容器；确认正常前保留旧容器以便即时回滚。

切勿使用就地更新方式覆盖容器 RootFS。

---

## 已知限制

- 镜像刻意不包含 Fail2ban、iptables、nftables 或 UFW。
- RouterOS Container 中无法使用基于 Fail2ban 的 IP 限制（已存储的用户数据会安全保留）；流量配额和到期时间正常工作。
- 标准 `docker compose` 无法直接在 RouterOS `/container` 内运行。
- 不依赖宿主机内核特性（内核 BBR sysctl、内核 AmneziaWG、TUN/TProxy），改用用户态实现（`amneziawg-go`、TUIC/QUIC BBR）。

---

## 上游项目与许可证

- 仓库：[EchoDev7/Mikrozia](https://github.com/EchoDev7/Mikrozia)（最初派生自 MHSanaei/3x-ui v3.11.0）
- Xray：[XTLS/Xray-core](https://github.com/XTLS/Xray-core)
- 支持与公告机器人：[@mikrozia_bot](https://t.me/mikrozia_bot)
- 从源码构建与贡献：[CONTRIBUTING.md](CONTRIBUTING.md)
- 许可证：[GPL-3.0](LICENSE)
