# ========================================================
# Stage: Frontend (Vite)
# ========================================================
FROM --platform=$BUILDPLATFORM node:26-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
COPY internal/web/translation /src/internal/web/translation
RUN npm run build

# ========================================================
# Stage: Runtime Assets (Xray, MTG, GeoData, ACME — native speed & cached across patch releases)
# ========================================================
FROM --platform=$BUILDPLATFORM alpine:3.23.8@sha256:469c9ea410b9215eaee7976ba6c0639039b444be8e5d638f7abbada189971eb2 AS runtime-assets
WORKDIR /assets
ARG TARGETARCH
ARG TARGETVARIANT
ARG XRAY_VERSION
ARG MTG_VERSION

RUN test -n "${XRAY_VERSION}" && echo "${XRAY_VERSION}" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || { echo "ERROR: XRAY_VERSION build-arg is required (e.g. --build-arg XRAY_VERSION=\$(tr -d '[:space:]' < XRAY_VERSION))" >&2; exit 1; }
RUN test -n "${MTG_VERSION}" && echo "${MTG_VERSION}" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || { echo "ERROR: MTG_VERSION build-arg is required (e.g. --build-arg MTG_VERSION=\$(tr -d '[:space:]' < MTG_VERSION))" >&2; exit 1; }

RUN apk --no-cache add curl unzip tar ca-certificates

COPY DockerInit.sh XRAY_VERSION MTG_VERSION GEO_DATA_SOURCES ACME_SOURCES DNS_ENGINE_SOURCES ./
COPY scripts/build ./scripts/build
RUN ./DockerInit.sh "$TARGETARCH" "$TARGETVARIANT" "$XRAY_VERSION" "$MTG_VERSION"

# ========================================================
# Stage: Cross-compile helpers (QEMU-free multi-arch Go + CGO)
# ========================================================
FROM --platform=$BUILDPLATFORM tonistiigi/xx:1.10.0 AS xx

# ========================================================
# Stage: Builder (Go binary — native $BUILDPLATFORM cross-compilation)
# ========================================================
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder
COPY --from=xx / /
WORKDIR /app
ARG TARGETPLATFORM
ARG MIKROZIA_VERSION

RUN apk --no-cache --update add \
  clang \
  lld \
  build-base
RUN xx-apk --no-cache add \
  gcc \
  musl-dev

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
COPY --from=frontend /src/internal/web/dist ./internal/web/dist
COPY scripts/build/verify-mikrozia-version.sh ./verify-mikrozia-version.sh
RUN sh ./verify-mikrozia-version.sh "${MIKROZIA_VERSION}" > /tmp/mikrozia-version
COPY --from=runtime-assets /assets/acme /app/acme

ENV CGO_ENABLED=1
ENV CGO_CFLAGS="-D_LARGEFILE64_SOURCE"
RUN --mount=type=cache,target=/go/pkg/mod \
  --mount=type=cache,target=/root/.cache/go-build \
  xx-go build -ldflags "-w -s -X 'github.com/echodev7/mikrozia/v3/internal/config.mikroziaVersion=$(cat /tmp/mikrozia-version)'" -o build/x-ui . \
  && xx-verify build/x-ui

# ========================================================
# Stage: Final Image of Mikrozia
# ========================================================
FROM alpine:3.23.8@sha256:469c9ea410b9215eaee7976ba6c0639039b444be8e5d638f7abbada189971eb2
ENV TZ=Asia/Tehran
ENV HOME=/root
WORKDIR /app

RUN apk add --no-cache \
  ca-certificates \
  tzdata \
  bash \
  curl \
  openssl \
  coreutils \
  postgresql18-client=18.7-r0 \
  socat=1.8.1.3-r0

COPY --from=runtime-assets /assets/build/bin /app/bin
COPY --from=builder /app/acme /usr/local/share/acme.sh

ARG MIKROZIA_VERSION
ARG XRAY_VERSION
ARG MTG_VERSION
COPY --from=builder /tmp/mikrozia-version /tmp/mikrozia-version
RUN test "$(cat /tmp/mikrozia-version)" = "${MIKROZIA_VERSION}" || { echo "ERROR: OCI label MIKROZIA_VERSION '${MIKROZIA_VERSION}' does not match linked runtime version '$(cat /tmp/mikrozia-version)'" >&2; exit 1; }
RUN test -n "${XRAY_VERSION}" && echo "${XRAY_VERSION}" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || { echo "ERROR: XRAY_VERSION build-arg is required" >&2; exit 1; }
RUN test -n "${MTG_VERSION}" && echo "${MTG_VERSION}" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || { echo "ERROR: MTG_VERSION build-arg is required" >&2; exit 1; }

LABEL org.opencontainers.image.title="Mikrozia" \
  org.opencontainers.image.description="Mikrozia adapted for MikroTik RouterOS containers" \
  org.opencontainers.image.source="https://github.com/EchoDev7/Mikrozia" \
  org.opencontainers.image.version="${MIKROZIA_VERSION}" \
  io.mikrozia.xray.version="${XRAY_VERSION}" \
  io.mikrozia.mtg.version="${MTG_VERSION}"

COPY --from=builder /app/build/x-ui /app/x-ui
COPY --from=builder /app/DockerEntrypoint.sh /app/
COPY --from=builder /app/x-ui.sh /usr/bin/x-ui
COPY --from=builder /app/internal/web/translation /app/internal/web/translation
# Records which pinned Geo release each bundled database came from.
COPY --from=builder /app/GEO_DATA_SOURCES /app/GEO_DATA_SOURCES
# Records the pinned ACME client and DNS engine the image ships with.
COPY --from=builder /app/ACME_SOURCES /app/ACME_SOURCES
COPY --from=builder /app/DNS_ENGINE_SOURCES /app/DNS_ENGINE_SOURCES


RUN chmod +x \
  /app/DockerEntrypoint.sh \
  /app/x-ui \
  /usr/bin/x-ui \
  && mkdir -p /etc/x-ui /root/cert /var/log/x-ui

ENV XUI_IN_DOCKER="true"
ENV XUI_MAIN_FOLDER="/app"
ENV XUI_DB_TYPE=""
ENV XUI_DB_DSN=""
EXPOSE 2053 2096
VOLUME [ "/etc/x-ui", "/root/cert" ]
CMD [ "./x-ui" ]
ENTRYPOINT [ "/app/DockerEntrypoint.sh" ]
