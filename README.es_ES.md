[English](/README.md) | [فارسی](/README.fa_IR.md) | [العربية](/README.ar_EG.md) | [中文](/README.zh_CN.md) | [Español](/README.es_ES.md) | [Русский](/README.ru_RU.md) | [Türkçe](/README.tr_TR.md)

<p align="center">
  <img src="media/mikrozia-readme.svg" alt="Mikrozia" width="280" />
</p>

<h1 align="center">Mikrozia — Panel de Control Xray Nativo para RouterOS</h1>

<p align="center">
  <strong>Un panel de control independiente, inmutable y multiarquitectura para Xray y AmneziaWG diseñado específicamente para MikroTik RouterOS Container (CHR y ARM).</strong>
</p>

<p align="center">
  <a href="https://hub.docker.com/r/echodev7/mikrozia"><img src="https://img.shields.io/badge/Docker%20Hub-echodev7%2Fmikrozia-2496ED.svg?logo=docker&logoColor=white" alt="Docker Hub" /></a>
  <a href="https://github.com/EchoDev7/Mikrozia/releases/latest"><img src="https://img.shields.io/badge/release-v2.5.0--mikrozia-2EA043.svg" alt="Release v2.5.0-mikrozia" /></a>
  <a href="https://mikrotik.com"><img src="https://img.shields.io/badge/RouterOS-7.25%2B-D92B4B.svg" alt="RouterOS 7.25+" /></a>
  <a href="https://t.me/mikrozia_bot"><img src="https://img.shields.io/badge/Telegram-@mikrozia__bot-26A5E4.svg?logo=telegram&logoColor=white" alt="Telegram Support Bot" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPLv3-blue.svg" alt="License GPL-3.0" /></a>
</p>

<p align="center">
  <a href="https://echodev7.github.io/Mikrozia/">Documentación</a> ·
  <a href="docs/MIKROZIA_CHR_INSTALL_FA.md">Guía CHR (Persa)</a> ·
  <a href="https://github.com/EchoDev7/Mikrozia/releases">Lanzamientos</a> ·
  <a href="https://t.me/mikrozia_bot">Bot de Soporte y Actualizaciones (@mikrozia_bot)</a>
</p>

---

## ¿Por qué Mikrozia?

Mikrozia está diseñado desde cero en torno al contrato de **MikroTik RouterOS Container**, con **CHR `x86_64`** como plataforma de referencia junto con `arm64/v8` y `arm/v7`. Todos los binarios se fijan y verifican por suma de comprobación (checksum) al construir la imagen, los datos del usuario residen exclusivamente en montajes persistentes y la integración con RouterOS es transparente, auditable y estrictamente opcional.

### Funciones Clave en `v2.5.0-mikrozia`

- **Panel Overview Nativo de RouterOS:**
  - Cuadrícula simétrica **2×3 de KPI** (`CPU`, `RAM`, `Clients`, `Top Inbounds`, `Storage`, `SSL Certificate`) con navegación directa al hacer clic hacia Clientes, Inbounds y Certificados.
  - Gráfico en vivo de ancho completo de **60s (`Overall Speed`)** que lee las tasas exactas de subida/bajada por segundo desde `/interface/monitor-traffic` y los totales persistentes `Sent/Received` desde `/interface/print` en `veth` (coincide con WinBox/WebFig y sobrevive a actualizaciones).
  - **Barra de estado de RouterOS y NAT** con modelo/arquitectura, versión de RouterOS, estado en vivo de Managed NAT, tiempo de actividad del router y direcciones IP del contenedor y WAN tras un botón de privacidad.
  - **Alertas accionables e insignia de actualización:** Silencioso cuando todo está sano; muestra alertas directas ante presión de recursos, errores de RouterOS API, desfase en Managed NAT, expiración SSL (< 14 días), puerto 80 abierto con SSL activo, desfase de reloj (> 60s) y nuevas versiones de Mikrozia.
- **Emisión y Renovación de Certificados SSL en el Panel (ACME / Let's Encrypt):**
  - Emite y renueva certificados TLS directamente desde **Settings → General → Certificates** con el cliente `acme.sh` incluido y verificado por checksum, guardados de forma persistente en `/root/cert/<domain>/`.
  - **HTTP-01 (Puerto 80):** Emisión en un clic con **regla NAT temporal automática para el puerto 80** (`mikrozia:managed:acme:http01`): comprueba previamente `/ip/service` (`www:80`) y conflictos NAT, abre el puerto 80 solo durante la validación y lo cierra incondicionalmente mediante `defer` (más limpieza automática de huérfanos al iniciar).
  - **Cloudflare DNS-01 (Renovación Automática):** Token API de Cloudflare con permisos mínimos (`Zone:DNS:Edit`), renovación automática mediante el programador interno y sin exponer el puerto 80.
  - **Objetivos Flexibles (`Panel + Subscription` / `Panel Only` / `Subscription Only`):** Comienza con un dominio compartido o separa el dominio de Suscripción en cualquier momento; las renovaciones conservan automáticamente certificados independientes con recarga en caliente y reversión atómica ante fallos.
- **Integración Unificada con RouterOS API y Managed NAT Opcional:**
  - Configura una única cuenta dedicada de RouterOS API en **Settings → RouterOS** para telemetría en vivo, estado/logs/reinicio del contenedor, diagnósticos previos, Managed NAT y actualizaciones desde Docker Hub.
  - **Managed NAT (Opcional):** Desactivado por defecto. Al habilitarlo, solo gestiona reglas etiquetadas por Mikrozia (`mikrozia:managed:inbound:*` y opcionalmente `mikrozia:managed:service:panel|sub`), muestra insignias NAT con contadores de bytes/paquetes por inbound, detecta la interfaz WAN automáticamente y nunca toca reglas creadas por el operador.
- **Actualizaciones en el Panel sin SSH:** Prepara la nueva versión, realiza el cambio en un clic y limpia opcionalmente el contenedor anterior desde **Settings → RouterOS → Updates** reutilizando tus montajes persistentes.
- **Cuenta de Administrador Gestionada por Entorno:** `MIKROZIA_ADMIN_USERNAME` y `MIKROZIA_ADMIN_PASSWORD` son la única fuente autorizada para la cuenta administradora (sin credenciales por defecto ni secretos en texto plano en los logs).
- **AmneziaWG en Espacio de Usuario y Suite Completa de Xray:** Ejecuta `amneziawg-go` en espacio de usuario junto con VLESS, VMess, Trojan, Shadowsocks, Hysteria2, TUIC, MASQUE, XHTTP y Reality.
- **Sincronización de seguridad y funciones con 3x-ui `v3.12.0`:** Xray-core `v26.11.9`, MTProto `mtg` `v1.17.0`, sesiones / suscripciones / entradas de nodos reforzadas, **servidor MCP integrado** (`/panel/api/mcp`, desactivado por defecto), **REALITY Auto-Failover**, **historial de uso y cambios del cliente**, **bloqueo de dispositivos HWID**, endpoint de descarga separado para XHTTP, tema que sigue al sistema, importación de Outbound con enlaces `vpn://` de AmneziaWG y diagnóstico de Subscription Balancer, todo adaptado al contrato inmutable de RouterOS.

> **Propiedad de red:** Por defecto, Mikrozia nunca crea ni modifica reglas de firewall, NAT, redirección de puertos, masquerade, enrutamiento o control de acceso en RouterOS. Managed RouterOS NAT y la apertura temporal del puerto 80 para ACME son estrictamente opcionales y se limitan a reglas etiquetadas por Mikrozia.

---

## Lanzamiento Actual

```text
echodev7/mikrozia:v2.5.0-mikrozia
```

Imágenes OCI multiarquitectura publicadas (compiladas y probadas en CI):

| Arquitectura | Plataforma Destino |
|---|---|
| `linux/amd64` | MikroTik CHR `x86_64` (plataforma de referencia) |
| `linux/arm64/v8` | Routers ARM64 (ej. RB5009, CCR2004, CCR2116, hAP ax²) |
| `linux/arm/v7` | Routers ARM 32-bit con soporte de contenedores |

Always pin a versioned tag in production instead of `latest`. *(Fija siempre una etiqueta versionada en producción en lugar de `latest`.)*

---

## Requisitos (CHR / RouterOS)

- **RouterOS `7.25.0` o superior** (canal Stable) con el paquete adicional `container` correspondiente
- **Device Mode** habilitado con `container=yes` (requiere reinicio en frío)
- Al menos **2 GiB de RAM** y **2 GiB de almacenamiento libre** (se recomienda CHR `x86_64` para el primer despliegue)

---

## Instalación Rápida (RouterOS 7.25+)

Ejecuta los siguientes pasos en **RouterOS Terminal** o **WinBox**. Si `172.16.10.0/24` o los nombres por defecto ya están en uso, ajústalos de forma coherente en todos los comandos.

> **¿Necesitas ayuda durante la instalación?** Abre nuestro bot oficial de Telegram **[@mikrozia_bot](https://t.me/mikrozia_bot)** para guía interactiva, solución de problemas y avisos de nuevas versiones. *(La aceptación en CHR limpio `P1-CHR-01` se registra en el libro del proyecto; prueba siempre en un CHR temporal antes de producción.)*

### 1. Crear Directorios Persistentes

```routeros
/file/add name=containers type=directory
/file/add name=containers/mikrozia type=directory
/file/add name=containers/mikrozia/data type=directory
/file/add name=containers/mikrozia/cert type=directory
/file/add name=containers/mikrozia/tmp type=directory
```

*(Omite cualquier línea `/file/add` de un directorio que ya exista.)*

### 2. Crear Bridge y VETH del Contenedor

```routeros
/interface/bridge/add name=br-mikrozia comment="[Mikrozia:container] Bridge"
/ip/address/add address=172.16.10.1/24 interface=br-mikrozia comment="[Mikrozia:container] Gateway"
/interface/veth/add name=veth-mikrozia address=172.16.10.2/24 gateway=172.16.10.1 comment="[Mikrozia:container] VETH"
/interface/bridge/port/add bridge=br-mikrozia interface=veth-mikrozia comment="[Mikrozia:container] Bridge Port"
```

> Asegúrate de que `172.16.10.0/24` tenga salida a Internet mediante tu política NAT (`masquerade`) de RouterOS para que el contenedor pueda emitir certificados SSL, comprobar actualizaciones y enrutar el tráfico saliente de Xray.

### 3. Configurar Montajes Persistentes y Entorno de Administrador

```routeros
/container/mounts/add list=MIKROZIA_DATA src=containers/mikrozia/data dst="/etc/x-ui" comment="[Mikrozia:container] Data Mount"
/container/mounts/add list=MIKROZIA_CERT src=containers/mikrozia/cert dst="/root/cert" comment="[Mikrozia:container] Cert Mount"
/container/envs/add list=MIKROZIA_ENV key=XUI_PORT value="2053" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=HOME value="/root" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_USERNAME value="YOUR_ADMIN_USERNAME" comment="[Mikrozia:container] Environment"
/container/envs/add list=MIKROZIA_ENV key=MIKROZIA_ADMIN_PASSWORD value="YOUR_STRONG_PASSWORD" comment="[Mikrozia:container] Environment"
```

> **Aviso de sensibilidad:** Las variables de entorno en RouterOS son configuración, no un almacén secreto. Cualquiera que pueda leer o exportar la configuración de RouterOS puede ver `/container/envs`. `MIKROZIA_ADMIN_USERNAME` y `MIKROZIA_ADMIN_PASSWORD` deben proporcionarse **juntas**; proporcionar solo una detiene el arranque de forma segura. Mikrozia nunca imprime estos valores en logs ni los devuelve por API.

### 4. Descargar e Iniciar el Contenedor

```routeros
/container/config/set registry-url="https://registry-1.docker.io" tmpdir=containers/mikrozia/tmp
/container/add remote-image="echodev7/mikrozia:v2.5.0-mikrozia" interface=veth-mikrozia root-dir=containers/mikrozia/root-v2.5.0-mikrozia mountlists="MIKROZIA_DATA,MIKROZIA_CERT" envlist=MIKROZIA_ENV dns="1.1.1.1,8.8.8.8" memory-high=512M memory-max=1024M logging=yes start-on-boot=yes comment="[Mikrozia:container] Container"
```

Espera a que finalice la extracción y luego inicia:

```routeros
/container/print detail
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
```

### 5. Conectar RouterOS API (Requerido para Funcionalidad Completa)

La telemetría en vivo (`CPU`, `RAM`, `Uptime`, velocidad exacta de `veth`), logs/reinicio del contenedor, manejo automático del puerto 80 para SSL, Managed NAT, diagnósticos previos y actualizaciones desde Docker Hub utilizan una sola cuenta dedicada de RouterOS API.

Ejecuta estos comandos en **RouterOS Terminal** para crear un usuario API restringido únicamente a la subred del contenedor (nunca expuesto a WAN):

```routeros
/user/group/add name=mikrozia-nat policy=read,write,api,policy,test,ftp
/user/add name=mikrozia-nat group=mikrozia-nat password="YOUR_STRONG_API_PASSWORD"
/ip/service/set api disabled=no port=8728 address=172.16.10.0/24
```

> Si tu firewall `input` bloquea el tráfico desde `br-mikrozia`, asegúrate de permitir que `172.16.10.0/24` acceda al puerto TCP `8728` del router.

### 6. Configuración Inicial en el Panel

1. Abre el panel en `http://<YOUR_ROUTER_IP>:2053` (tras exponer el puerto `2053` mediante tu regla de acceso preferida en RouterOS) e inicia sesión con `MIKROZIA_ADMIN_USERNAME` / `MIKROZIA_ADMIN_PASSWORD`.
2. Ve a **Settings → RouterOS → Connection & NAT** e introduce:
   - **RouterOS API Host:** `172.16.10.1`
   - **API Port:** `8728`
   - **Username:** `mikrozia-nat`
   - **Password:** `YOUR_STRONG_API_PASSWORD`
   - Pulsa **Test Connection** y luego **Save** *(opcionalmente activa **Managed NAT** para sincronizar automáticamente las reglas de redirección de puertos)*.
3. Ve a **Settings → General → Certificates** para emitir un certificado SSL de Let's Encrypt en un clic (**HTTP-01** con puerto 80 temporal automático o **Cloudflare DNS-01**).

---

## Soporte, Comunidad y Anuncios

- **Bot Oficial de Telegram:** **[@mikrozia_bot](https://t.me/mikrozia_bot)** — soporte, ayuda para incidencias, recursos de configuración y avisos de lanzamientos.
- **Documentación Completa:** [https://echodev7.github.io/Mikrozia/](https://echodev7.github.io/Mikrozia/)
- **Guía CHR (Persa):** [docs/MIKROZIA_CHR_INSTALL_FA.md](docs/MIKROZIA_CHR_INSTALL_FA.md)
- **Errores y Sugerencias:** [GitHub Issues](https://github.com/EchoDev7/Mikrozia/issues)

---

## Contrato de Ejecución

| Elemento | Valor |
|---|---|
| Base de datos y ajustes del panel | `/etc/x-ui` (montaje `MIKROZIA_DATA`) |
| Certificados TLS y estado ACME | `/root/cert` (montaje `MIKROZIA_CERT`) |
| `HOME` | `/root` |
| Puerto interno del panel | `2053/TCP` |
| Puerto interno de suscripción | `2096/TCP` |
| Herramientas de firewall en la imagen | Ninguna |
| Registros (logs) | `stdout`/`stderr` → log de contenedor RouterOS |
| Inicio automático | Habilitado |
| Memoria (`high / max`) | `512M / 1024M` |

Rutas estándar de certificado ACME para `vpn.yourdomain.com`:

```text
/root/cert/vpn.yourdomain.com/fullchain.pem
/root/cert/vpn.yourdomain.com/privkey.pem
```

### Ciclo de Vida del Contenedor y CLI `x-ui`

#### Acceder a la Shell del Contenedor

Conéctate a tu router MikroTik por **SSH** o abre **New Terminal** en **WinBox / WebFig**, y accede al contenedor en ejecución:

```routeros
/container/shell [find where comment="[Mikrozia:container] Container"]
```

> **Consejo:** Si cambiaste el comentario del contenedor, ejecuta `/container/print` para ver su índice (por ejemplo `0`) y entra con `/container/shell 0`.
> Para salir de la shell sin detener Mikrozia, escribe `exit` o pulsa `Ctrl+D`.

#### Comandos `x-ui` CLI (Dentro del Contenedor)

| Comando | Comportamiento en RouterOS Container |
|---|---|
| `x-ui` | Abre el menú interactivo de gestión (`0–16`: ajustes, puerto/ruta, recarga/reinicio, estado, logs, certificados TLS/ACME, herramientas de base de datos) |
| `x-ui version` | Muestra la versión en ejecución de Mikrozia |
| `x-ui status` | Muestra el estado del panel y de Xray |
| `x-ui restart` | Recarga el servidor web del panel (`SIGHUP`) y reinicia Xray (`SIGUSR1`) sin detener el contenedor |
| `x-ui restart-xray` | Reinicia únicamente Xray (`SIGUSR1`) |
| `x-ui start` / `stop` / `enable` / `disable` | Nunca altera el ciclo de vida del contenedor; imprime el comando RouterOS `/container/...` equivalente para `[find where comment="[Mikrozia:container] Container"]` |
| `x-ui settings` | Muestra la configuración actual del panel (secretos ocultos) |
| `x-ui setting [flags]` | Configuración directa no interactiva por CLI |
| `x-ui log` | Muestra los logs de la aplicación del panel |
| `x-ui cert [flags]` | Configura las rutas de certificado TLS y clave privada |
| `x-ui acme <command>` | Emite, renueva o inspecciona certificados ACME bajo `/root/cert` |
| `x-ui routeros-api` | Imprime los comandos listos para copiar de `mikrozia-nat` en RouterOS API |
| `x-ui migrateDB [file]` | Convierte SQLite `.db` ↔ `.dump` (detecta dirección automáticamente) |

#### Ciclo de Vida del Contenedor desde RouterOS

```routeros
/container/restart [find where comment="[Mikrozia:container] Container"]
/container/stop [find where comment="[Mikrozia:container] Container"]
/container/start [find where comment="[Mikrozia:container] Container"]
/log/print follow-only where topics~"container"
```

---

## Actualización y Reversión (Rollback)

La base de datos y los certificados TLS residen en montajes persistentes, mientras cada versión usa su propio `root-dir`:

- **Actualización en el Panel (Recomendado):** Abre **Settings → RouterOS → Updates**, prepara la nueva versión y ejecuta el cambio en un clic con limpieza opcional del contenedor anterior.
- **Actualización Manual / Reversión Instantánea:**
  1. Haz copia de seguridad de `containers/mikrozia/data` y `containers/mikrozia/cert`.
  2. Detén el contenedor en ejecución.
  3. Crea un nuevo contenedor con la nueva etiqueta versionada y un nuevo `root-dir`, reutilizando `MIKROZIA_DATA`, `MIKROZIA_CERT` y `MIKROZIA_ENV`.
  4. Inicia y verifica el nuevo contenedor, manteniendo el anterior hasta confirmarlo para una reversión instantánea.

Nunca uses un actualizador in-place para sobrescribir el RootFS del contenedor.

---

## Limitaciones

- La imagen no incluye intencionadamente Fail2ban, iptables, nftables ni UFW.
- El límite de IP basado en Fail2ban no está disponible en RouterOS Container (los datos del usuario se conservan de forma segura). Las cuotas de tráfico y fechas de caducidad funcionan con normalidad.
- `docker compose` estándar no se ejecuta directamente dentro de `/container` en RouterOS.
- No se asumen funciones del kernel del host (kernel BBR sysctl, kernel AmneziaWG, TUN/TProxy); se utilizan equivalentes en espacio de usuario (`amneziawg-go`, TUIC/QUIC BBR).

---

## Proyecto Base y Licencia

- Repositorio: [EchoDev7/Mikrozia](https://github.com/EchoDev7/Mikrozia) (bifurcado originalmente de MHSanaei/3x-ui v3.11.0)
- Xray: [XTLS/Xray-core](https://github.com/XTLS/Xray-core)
- Bot de Soporte y Anuncios: [@mikrozia_bot](https://t.me/mikrozia_bot)
- Compilación desde Código Fuente y Contribución: [CONTRIBUTING.md](CONTRIBUTING.md)
- Licencia: [GPL-3.0](LICENSE)
