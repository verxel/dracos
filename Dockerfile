# syntax=docker/dockerfile:1
#
# Multi-stage build: static frontend export → single Go binary with embedded
# frontend → runtime image.
# The original Docker Hub image source is unavailable; build from pure source:
#   docker compose build        # or docker build -t dracos:local .
# Buildx injects TARGETARCH (amd64/arm64); Go cross-compilation does not require
# QEMU. The runtime stage installs tools; compilation happens in earlier stages.
# Override dependency mirrors when needed:
#   --build-arg GOPROXY=https://goproxy.cn,direct
#   --build-arg NPM_REGISTRY=https://registry.npmmirror.com

########## Stage 1: static frontend export ##########
FROM node:20-bookworm AS web
ARG NPM_REGISTRY=https://registry.npmmirror.com
WORKDIR /web
# --ignore-scripts skips prepare (Husky), which fails in containers without .git.
# Next.js/Biome platform binaries are optionalDependencies and do not need lifecycle scripts.
COPY web/package.json web/package-lock.json ./
RUN npm config set registry "$NPM_REGISTRY" && npm ci --ignore-scripts
COPY web/ ./
RUN NEXT_EXPORT=1 npm run build:static

########## Stage 2: Go backend (embedded frontend, static build) ##########
FROM golang:1.26-bookworm AS gobuild
ARG TARGETARCH
ARG GOPROXY=https://goproxy.cn,https://proxy.golang.org,direct
WORKDIR /src
# go.mod replaces github.com/verxel/dracos/norma with ./norma, so copy the local
# norma module before go mod download can resolve the replacement.
COPY go.mod go.sum ./
COPY norma/ ./norma/
RUN go mod download
COPY . .
# Copy static frontend output from the web stage (.dockerignore excludes host dist).
COPY --from=web /web/out/ server/webui/dist/
RUN CGO_ENABLED=0 GOARCH="${TARGETARCH}" go build -tags embedui -trimpath -o /out/dracos ./cmd/dracos


########## Stage 2.5: Web-recon toolbox (pinned versions + SHA256 verification) ##########
# drost-community take 1 (upstream #100/#188): each tool is downloaded from its GitHub release,
# and its sha256 is verified with the checksums file in the same release (detects corrupted downloads, swapped packages, or moved
# tags; a compromised publisher requires a separate trust mechanism). sqlmap has no release binary: shallow-clone the pinned
# tag and verify the expected commit. Tools are downloaded in the build stage and copied straight into PATH in the runtime stage.
FROM debian:bookworm-slim AS tools
ARG TARGETARCH
ARG NUCLEI_VERSION=v3.11.1
ARG HTTPX_VERSION=v1.12.0
ARG SUBFINDER_VERSION=v2.17.0
ARG KATANA_VERSION=v1.8.0
ARG FFUF_VERSION=v2.3.0
ARG DALFOX_VERSION=v3.2.4
ARG SQLMAP_VERSION=1.9.9
ARG SQLMAP_COMMIT=cceda39208b5aad478de2c3f731df4239d9881f6
# subdive (konanguyen/subdive, repo-owned): deep passive subdomain enumeration
# as a PyInstaller onefile release binary — no venv, no pip at runtime. The
# SecLists wordlist is pre-baked so the binary never downloads it at run time.
ARG SUBDIVE_VERSION=v1.0.0
ARG SUBDIVE_WORDLIST_SHA256=685fad386d19c3b7ecbcd18645606bc5c47a3b2339fa3d79f44c46bd9e79c1ef
RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates curl git unzip \
    && rm -rf /var/lib/apt/lists/*
RUN set -eux; \
    case "${TARGETARCH:-amd64}" in \
      amd64) PD_ARCH=amd64; FFUF_ARCH=amd64; DALFOX_ARCH=x86_64 ;; \
      arm64) PD_ARCH=arm64; FFUF_ARCH=arm64; DALFOX_ARCH=aarch64 ;; \
      *) echo "unsupported architecture: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    mkdir -p /out; \
    fetch() { base="$1"; asset="$2"; sums="$3"; name="$4"; \
      rm -rf /tmp/t; mkdir -p /tmp/t/x; \
      curl -fsSL "$base/$asset" -o "/tmp/t/$asset"; \
      curl -fsSL "$base/$sums" -o /tmp/t/sums.txt; \
      want="$(awk -v a="$asset" '$2 == a || $2 == "*" a { print $1 }' /tmp/t/sums.txt)"; \
      if [ -z "$want" ]; then echo "no checksum entry for $asset" >&2; exit 1; fi; \
      got="$(sha256sum "/tmp/t/$asset" | cut -d' ' -f1)"; \
      if [ "$want" != "$got" ]; then echo "checksum mismatch for $asset: want $want got $got" >&2; exit 1; fi; \
      case "$asset" in *.zip) unzip -q "/tmp/t/$asset" -d /tmp/t/x ;; *) tar -xzf "/tmp/t/$asset" -C /tmp/t/x ;; esac; \
      find /tmp/t/x -type f -name "$name" -exec install -m 0755 {} /out/ \; ; \
      [ -x "/out/$name" ] || { echo "$name not found in $asset" >&2; exit 1; }; \
      rm -rf /tmp/t; }; \
    gh="https://github.com"; \
    fetch "$gh/projectdiscovery/nuclei/releases/download/$NUCLEI_VERSION" \
      "nuclei_${NUCLEI_VERSION#v}_linux_${PD_ARCH}.zip" "nuclei_${NUCLEI_VERSION#v}_checksums.txt" nuclei; \
    fetch "$gh/projectdiscovery/httpx/releases/download/$HTTPX_VERSION" \
      "httpx_${HTTPX_VERSION#v}_linux_${PD_ARCH}.zip" "httpx_${HTTPX_VERSION#v}_checksums.txt" httpx; \
    fetch "$gh/projectdiscovery/subfinder/releases/download/$SUBFINDER_VERSION" \
      "subfinder_${SUBFINDER_VERSION#v}_linux_${PD_ARCH}.zip" "subfinder_${SUBFINDER_VERSION#v}_checksums.txt" subfinder; \
    fetch "$gh/projectdiscovery/katana/releases/download/$KATANA_VERSION" \
      "katana_${KATANA_VERSION#v}_linux_${PD_ARCH}.zip" "katana-${KATANA_VERSION#v}-checksums.txt" katana; \
    fetch "$gh/ffuf/ffuf/releases/download/$FFUF_VERSION" \
      "ffuf_${FFUF_VERSION#v}_linux_${FFUF_ARCH}.tar.gz" "ffuf_${FFUF_VERSION#v}_checksums.txt" ffuf; \
    fetch "$gh/hahwul/dalfox/releases/download/$DALFOX_VERSION" \
      "dalfox-${DALFOX_VERSION}-linux-${DALFOX_ARCH}-musl.tar.gz" "dalfox-${DALFOX_VERSION}-linux-${DALFOX_ARCH}-musl.tar.gz.sha256" dalfox; \
    fetch_bin() { base="$1"; asset="$2"; sums="$3"; name="$4"; \
      curl -fsSL "$base/$asset" -o "/tmp/$asset"; \
      curl -fsSL "$base/$sums" -o /tmp/sums.txt; \
      want="$(awk -v a="$asset" '$2 == a || $2 == "*" a { print $1 }' /tmp/sums.txt)"; \
      if [ -z "$want" ]; then echo "no checksum entry for $asset" >&2; exit 1; fi; \
      got="$(sha256sum "/tmp/$asset" | cut -d' ' -f1)"; \
      if [ "$want" != "$got" ]; then echo "checksum mismatch for $asset: want $want got $got" >&2; exit 1; fi; \
      install -m 0755 "/tmp/$asset" "/out/$name"; \
      rm -f "/tmp/$asset" /tmp/sums.txt; }; \
    case "${TARGETARCH:-amd64}" in \
      amd64) SUBDIVE_ARCH=x86_64 ;; \
      arm64) SUBDIVE_ARCH=aarch64 ;; \
    esac; \
    fetch_bin "$gh/konanguyen/subdive/releases/download/$SUBDIVE_VERSION" \
      "subdive-linux-${SUBDIVE_ARCH}" "SHA256SUMS" subdive; \
    mkdir -p /opt/subdive/wordlists; \
    curl -fsSL "https://raw.githubusercontent.com/danielmiessler/SecLists/master/Discovery/DNS/subdomains-top1million-20000.txt" \
      -o /opt/subdive/wordlists/subdomains-top1million-20000.txt; \
    wgot="$(sha256sum /opt/subdive/wordlists/subdomains-top1million-20000.txt | cut -d' ' -f1)"; \
    if [ "$wgot" != "$SUBDIVE_WORDLIST_SHA256" ]; then echo "wordlist checksum mismatch: want $SUBDIVE_WORDLIST_SHA256 got $wgot" >&2; exit 1; fi; \
    git clone --quiet --depth 1 --branch "$SQLMAP_VERSION" https://github.com/sqlmapproject/sqlmap /opt/sqlmap; \
    commit="$(git -C /opt/sqlmap rev-parse HEAD)"; \
    if [ "$commit" != "$SQLMAP_COMMIT" ]; then echo "sqlmap commit mismatch: want $SQLMAP_COMMIT got $commit" >&2; exit 1; fi; \
    rm -rf /opt/sqlmap/.git

########## Stage 3: runtime image (tools and Playwright preinstalled) ##########
FROM python:3.12-slim-bookworm
ARG NPM_REGISTRY=https://registry.npmmirror.com
# Global npm packages and Chromium downloads in the runtime stage use the configured registry.
ENV npm_config_registry=$NPM_REGISTRY \
    PLAYWRIGHT_DOWNLOAD_HOST=https://cdn.npmmirror.com/binaries/playwright
# Common tools: ripgrep / curl / vim, plus a set of recon staples (add or remove as needed).
# Install Node 20.x from NodeSource: bookworm's apt nodejs is 18, while Playwright requires >=20.
RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates ripgrep curl wget vim git jq unzip xz-utils \
      dnsutils iputils-ping netcat-openbsd inetutils-telnet whois nmap \
    && curl -fsSL https://deb.nodesource.com/setup_20.x | bash - \
    && apt-get install -y --no-install-recommends nodejs \
    && rm -rf /var/lib/apt/lists/*
# Pinned and verified recon tool binaries + the sqlmap source checkout ledger come from the tools stage;
# Run a version command for each tool to confirm it is executable.
COPY --from=tools /out/ /usr/local/bin/
COPY --from=tools /opt/sqlmap /opt/sqlmap
COPY --from=tools /opt/subdive /opt/subdive
RUN set -eux; \
    ln -s /opt/sqlmap/sqlmap.py /usr/local/bin/sqlmap; \
    nuclei -version >/dev/null; httpx -version; subfinder -version; katana -version; \
    ffuf -V >/dev/null; dalfox --version >/dev/null; sqlmap --version >/dev/null; \
    subdive --version >/dev/null

# bbot recursive recon orchestrator (upstream #117): blacklanternsecurity/bbot, AGPL-3.0
# (same license as this repo; a standalone CLI dependency, not linked with this code). Pinned version, isolated in a separate venv
# from the image's bundled python. The ingest_bbot tool (which reads bbot JSONL output) depends on it being available.
ARG BBOT_VERSION=3.0.2
RUN set -eux; \
    python -m venv /opt/bbot; \
    /opt/bbot/bin/pip install --no-cache-dir "bbot==${BBOT_VERSION}"; \
    ln -s /opt/bbot/bin/bbot /usr/local/bin/bbot; \
    bbot --version >/dev/null

# Preinstall Playwright MCP and CLI globally at pinned versions; no npx network downloads at runtime.
# @playwright/mcp: browser MCP runs `npx @playwright/mcp` directly (installed globally; no -y/@latest needed).
# @playwright/cli: provides playwright-cli; verify executability with --help after installation.
# Then install playwright (for browser management) and preinstall chromium plus its system dependencies with --with-deps,
# so MCP/CLI work on first launch inside the container without downloading a browser over the network.
ARG PLAYWRIGHT_MCP_VERSION=0.0.83
ARG PLAYWRIGHT_CLI_VERSION=0.1.22
ARG PLAYWRIGHT_VERSION=1.64.1
RUN npm install -g "@playwright/mcp@${PLAYWRIGHT_MCP_VERSION}" "@playwright/cli@${PLAYWRIGHT_CLI_VERSION}" "playwright@${PLAYWRIGHT_VERSION}" \
    && playwright-cli --help \
    && playwright install --with-deps chromium \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
# Single binary produced by the build stage (frontend embedded).
COPY --from=gobuild /out/dracos /app/dracos
# Supervisor script: restarts after unexpected exits and forwards SIGTERM to
# dracos. Docker stop signals PID 1 (this script); forwarding allows graceful
# shutdown before Docker's timeout.
COPY start.sh /app/start.sh
RUN chmod +x /app/dracos /app/start.sh && mkdir -p /app/keys
COPY skills/ /app/skills/
# persistence points: data/ (task files) and keys/ (jwt.key, secret.key via DRACOS_JWT_KEY_DIR)
VOLUME ["/app/data", "/app/keys"]
EXPOSE 8787 8788
ENTRYPOINT ["/app/start.sh"]
CMD ["-addr", ":8787", "-proxy", ":8788"]
