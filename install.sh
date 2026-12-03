#!/usr/bin/env bash
# DRACOS installer: 1) Docker deployment 2) local build and run.
set -euo pipefail
cd "$(cd "$(dirname "$0")" && pwd)"

info(){ printf '\033[36m[*]\033[0m %s\n' "$*"; }
ok(){   printf '\033[32m[+]\033[0m %s\n' "$*"; }
warn(){ printf '\033[33m[!]\033[0m %s\n' "$*"; }
die(){  printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }
ask(){  local p="$1" d="${2:-}" a; read -rp "$p${d:+ [$d]}: " a; echo "${a:-$d}"; }
rand(){ head -c 18 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | head -c 24; }

# ── Check/install Docker ──────────────────────────
ensure_docker(){
  if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    ok "Docker and Docker Compose are available."; return
  fi
  warn "Docker or Docker Compose was not found."
  case "$(uname -s)" in
    Linux)
      if [ "$(ask 'Install Docker automatically? (y/n)' y)" = y ]; then
        curl -fsSL https://get.docker.com | sh
        sudo usermod -aG docker "$USER" || true
        ok "Docker installed. Log out and back in to use Docker without sudo."
      else
        die "Install Docker manually and try again."
      fi ;;
    Darwin) die "Install Docker Desktop on macOS: https://www.docker.com/products/docker-desktop/" ;;
    *)      die "Install Docker manually and try again." ;;
  esac
}

# ── 1) Docker deployment ─────────────────────────
install_docker(){
  ensure_docker
  if [ ! -f .env ]; then
    cp .env.example .env 2>/dev/null || true
    local pw key
    pw="$(ask 'Postgres password (press Enter to generate one)' "$(rand)")"
    key="$(ask 'ANTHROPIC_API_KEY (optional; can be set in the UI later)' '')"
    sed -i.bak "s|^POSTGRES_PASSWORD=.*|POSTGRES_PASSWORD=${pw}|" .env
    sed -i.bak "s|^ANTHROPIC_API_KEY=.*|ANTHROPIC_API_KEY=${key}|" .env
    rm -f .env.bak
    ok "Created .env and set POSTGRES_PASSWORD."
  else
    info "Using the existing .env."
  fi
  info "Building the local DRACOS image and starting the application..."
  docker compose up -d --build dracos
  ok "DRACOS is starting at http://localhost:8787"
  info "Logs: docker compose logs -f dracos"
}

# ── 2) Local build and run ────────────────────────
install_local(){
  echo "Database setup:"
  echo "  1) Connect to an existing PostgreSQL instance"
  echo "  2) Start PostgreSQL with Docker (requires Docker)"
  case "$(ask 'Choose an option' 1)" in
    2)
      ensure_docker
      local pw; pw="$(ask 'Postgres password (press Enter to generate one)' "$(rand)")"
      docker run -d --name dracos-pg -p 5432:5432 \
        -e POSTGRES_USER=dracos -e POSTGRES_PASSWORD="$pw" -e POSTGRES_DB=dracos \
        -v dracos-pg:/var/lib/postgresql/data postgres:16-alpine
      DB_HOST=127.0.0.1 DB_PORT=5432 DB_USER=dracos DB_PASS="$pw" DB_NAME=dracos DB_SSL=disable ;;
    *)
      DB_HOST="$(ask 'Database host' 127.0.0.1)"
      DB_PORT="$(ask 'Port' 5432)"
      DB_USER="$(ask 'Username' dracos)"
      DB_PASS="$(ask 'Password' '')"
      DB_NAME="$(ask 'Database name' dracos)"
      DB_SSL="$(ask 'sslmode (disable/require)' disable)" ;;
  esac

  # Generate config.json.
  cat > config.json <<JSON
{
  "database": {
    "host": "${DB_HOST}",
    "port": ${DB_PORT},
    "user": "${DB_USER}",
    "password": "${DB_PASS}",
    "dbname": "${DB_NAME}",
    "sslmode": "${DB_SSL}"
  }
}
JSON
  ok "Created config.json."

  # Check the Go installation.
  command -v go >/dev/null 2>&1 || die "Go >=1.26 was not found. Install Go first: https://go.dev/dl/"
  ok "Go: $(go version)"

  # Node.js is required to build the embedded frontend.
  if command -v npm >/dev/null 2>&1; then
    info "Building the static frontend..."
    ( cd web && npm ci && npm run build:static )
    rm -rf server/webui/dist && mkdir -p server/webui/dist && cp -r web/out server/webui/dist
    info "Building the standalone binary with embedded frontend..."
    CGO_ENABLED=0 go build -tags embedui -trimpath -o dracos ./cmd/dracos
  else
    warn "npm was not found; building the backend without an embedded frontend (run npm run dev separately for the UI)."
    CGO_ENABLED=0 go build -o dracos ./cmd/dracos
  fi
  ok "Build complete → ./dracos"

  info "Starting DRACOS (press Ctrl-C to stop)..."
  ./dracos
}

echo "=============================="
echo "  DRACOS setup"
echo "  1) Docker deployment"
echo "  2) Local build and run"
echo "=============================="
case "$(ask 'Choose an option' 1)" in
  1) install_docker ;;
  2) install_local ;;
  *) die "Invalid selection." ;;
esac
