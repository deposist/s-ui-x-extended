# Base images pinned by digest (multi-arch manifest list) for reproducibility and
# supply-chain integrity; refresh digests (and any version bump) via Dependabot.
# Only static web assets cross into the target image. Run Vite natively.
FROM --platform=$BUILDPLATFORM node:alpine@sha256:3ad34ca6292aec4a91d8ddeb9229e29d9c2f689efd0dd242860889ac71842eba AS front-builder
WORKDIR /app/frontend
COPY core/capabilities/*.json /app/core/capabilities/
COPY frontend/ ./
# npm ci (not install) so the image is built from the exact, audited
# package-lock.json — matches CI/release and fails closed on lockfile drift.
RUN npm ci && npm run build

# CGO and the musl Cronet archive must match the target architecture.
FROM golang:1.26.12-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS backend-builder
WORKDIR /app
ARG TARGETARCH
ARG TARGETVARIANT
# Link the musl Cronet archive pinned by go.mod and go.sum into the panel.
# Alpine cannot load the glibc-only shared library used by purego.
ENV CGO_ENABLED=1 \
    CGO_CFLAGS="-D_LARGEFILE64_SOURCE" \
    CGO_LDFLAGS="-fuse-ld=lld" \
    CGO_LDFLAGS_ALLOW="-l:libcronet[.]a" \
    GOARCH=$TARGETARCH

RUN apk add --no-cache gcc musl-dev lld git

COPY . .
COPY --from=front-builder /app/frontend/dist/ /app/web/html/

RUN set -eu; \
    case "$TARGETARCH/${TARGETVARIANT:-}" in arm/v6) export GOARM=6 ;; arm/*) export GOARM=7 ;; esac; \
    go build -mod=readonly -ldflags="-w -s -checklinkname=0 -linkmode external -extldflags '-static -Wl,--no-dynamic-linker'" \
    -tags "with_quic,with_grpc,with_utls,with_acme,with_gvisor,badlinkname,tfogo_checklinkname0,with_tailscale,with_dhcp,with_wireguard,with_masque,with_mtproxy,with_openvpn,with_sudoku,with_trusttunnel,with_call,with_oomkiller,with_cloudflared,with_openconnect,with_profiler,with_manager,with_usbip,with_naive_outbound,with_musl" \
    -o sui main.go; \
    ./sui -v

FROM alpine:latest@sha256:a2d49ea686c2adfe3c992e47dc3b5e7fa6e6b5055609400dc2acaeb241c829f4
RUN apk upgrade --no-cache
# Match defaultValueMap["timeLocation"] in service settings.
ENV TZ=Europe/Moscow
WORKDIR /app
RUN set -ex && apk add --no-cache --upgrade bash tzdata ca-certificates nftables musl-utils zlib
COPY --from=backend-builder /app/sui /app/
COPY entrypoint.sh /app/
RUN chmod +x /app/entrypoint.sh

# Create a non-root user and run as that user by default.
# Note: nftables management requires CAP_NET_ADMIN. When running in Docker, pass
# --cap-add=NET_ADMIN (or use the appropriate Kubernetes securityContext).
RUN addgroup -S sui && adduser -S -G sui sui && \
    mkdir -p /app/db /app/cert /app/logs && \
    chown -R sui:sui /app
USER sui

ENTRYPOINT [ "./entrypoint.sh" ]
