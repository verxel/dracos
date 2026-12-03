#!/usr/bin/env bash
# =============================================================================
# DRACOS administrator password reset utility
#
# The login name is DRACOS.
# The bcrypt hash is stored in settings.auth.password_hash. This script connects
# to the database, creates a bcrypt hash with pgcrypto, and writes it to that key,
# compatible with backend verification using golang.org/x/crypto/bcrypt.
#
# Deployment modes:
#   local (default) — connect to PostgreSQL from the host. Connection settings:
#                     command-line arguments > --dsn/DRACOS_PG_DSN > config.json database.*
#   docker          — run psql inside the postgres container through docker compose exec
#                     or docker exec (Compose does not expose port 5432 by default).
#
# Examples:
#   ./reset-password.sh                          # Local; read config/environment and prompt for a new password.
#   ./reset-password.sh -p 'New-Passphrase!'     # Local; provide a password directly (at least 12 characters).
#   ./reset-password.sh --dsn postgres://u:p@h:5432/dracos
#   ./reset-password.sh -H 127.0.0.1 -P 5433 -U autopentest -W pass -d dracos
#   ./reset-password.sh -m docker                # Docker deployment; reads POSTGRES_* from .env.
#   ./reset-password.sh -m docker -c postgres-container --exec docker
#
# Security: pass the new password through an environment variable and psql \getenv
# (not process arguments), and use :'var' for escaping. Pass the database password
# through PGPASSWORD, also avoiding process arguments.
# =============================================================================
set -euo pipefail

PASS_KEY="auth.password_hash"
BCRYPT_COST=10
ENV_DSN="${DRACOS_PG_DSN:-${DRACOS_PG_DSN:-}}"

MODE=""            # local | docker (empty = auto-detect)
DSN=""
HOST="" PORT="" USER="" DBPASS="" DBNAME="" SSLMODE=""
CONFIG=""
CONTAINER=""       # Postgres service/container name in Docker mode (default: postgres)
EXEC_KIND=""       # compose | docker (exec method in Docker mode; empty = auto-detect)
NEWPASS=""
ASSUME_YES=0

die() { echo "Error: $*" >&2; exit 1; }
info() { echo "· $*" >&2; }

usage() { sed -n '2,40p' "$0" | sed 's/^# \{0,1\}//'; exit 0; }

# ---- Parse arguments -------------------------------------------------------
while [[ $# -gt 0 ]]; do
  case "$1" in
    -m|--mode)        MODE="${2:-}"; shift 2 ;;
    --dsn)            DSN="${2:-}"; shift 2 ;;
    -H|--host)        HOST="${2:-}"; shift 2 ;;
    -P|--port)        PORT="${2:-}"; shift 2 ;;
    -U|--user)        USER="${2:-}"; shift 2 ;;
    -W|--db-password) DBPASS="${2:-}"; shift 2 ;;
    -d|--dbname)      DBNAME="${2:-}"; shift 2 ;;
    --sslmode)        SSLMODE="${2:-}"; shift 2 ;;
    --config)         CONFIG="${2:-}"; shift 2 ;;
    -c|--container)   CONTAINER="${2:-}"; shift 2 ;;
    --exec)           EXEC_KIND="${2:-}"; shift 2 ;;
    -p|--new-password) NEWPASS="${2:-}"; shift 2 ;;
    -y|--yes)         ASSUME_YES=1; shift ;;
    -h|--help)        usage ;;
    *) die "Unknown argument: $1 (use -h for help)." ;;
  esac
done

# ---- Read database.* from config.json (local mode, unless connection is explicit) ----
# Prefer Python for robust parsing; fall back to grep when Python is unavailable.
read_config_json() {
  local path="$1"
  [[ -f "$path" ]] || return 1
  if command -v python3 >/dev/null 2>&1; then
    python3 - "$path" <<'PY'
import json, sys
try:
    d = json.load(open(sys.argv[1])).get("database", {})
except Exception:
    sys.exit(1)
# Accept either a DSN or individual fields.
if d.get("dsn"):
    print("DSN\t" + d["dsn"]); sys.exit(0)
for k in ("host","port","user","password","dbname","sslmode"):
    if d.get(k) is not None:
        print(k.upper() + "\t" + str(d[k]))
PY
  else
    # Minimal fallback: grep each key (string or numeric values).
    local k
    for k in host port user password dbname sslmode; do
      local v
      v=$(grep -oE "\"$k\"[[:space:]]*:[[:space:]]*(\"[^\"]*\"|[0-9]+)" "$path" 2>/dev/null \
            | head -1 | sed -E "s/.*:[[:space:]]*//; s/^\"//; s/\"$//") || true
      [[ -n "$v" ]] && echo -e "${k^^}\t$v"
    done
  fi
}

apply_config_fields() {
  local key val
  while IFS=$'\t' read -r key val; do
    [[ -z "$key" ]] && continue
    case "$key" in
      DSN)      [[ -z "$DSN" ]] && DSN="$val" ;;
      HOST)     [[ -z "$HOST" ]] && HOST="$val" ;;
      PORT)     [[ -z "$PORT" ]] && PORT="$val" ;;
      USER)     [[ -z "$USER" ]] && USER="$val" ;;
      PASSWORD) [[ -z "$DBPASS" ]] && DBPASS="$val" ;;
      DBNAME)   [[ -z "$DBNAME" ]] && DBNAME="$val" ;;
      SSLMODE)  [[ -z "$SSLMODE" ]] && SSLMODE="$val" ;;
    esac
  done
}

# ---- Detect deployment mode -----------------------------------------------
if [[ -z "$MODE" ]]; then
  if [[ -n "$DSN$HOST$USER$DBNAME" || -n "$ENV_DSN" || -f "${CONFIG:-config.json}" ]]; then
    MODE="local"
  elif command -v docker >/dev/null 2>&1 && [[ -f docker-compose.yml ]]; then
    MODE="docker"
  else
    MODE="local"
  fi
fi
info "Deployment mode: $MODE"

# ---- Read the new password -------------------------------------------------
if [[ -z "$NEWPASS" ]]; then
  read -r -s -p "Enter new password (login name: DRACOS): " NEWPASS; echo >&2
  [[ -n "$NEWPASS" ]] || die "Password is required."
  read -r -s -p "Enter it again to confirm: " NEWPASS2; echo >&2
  [[ "$NEWPASS" == "$NEWPASS2" ]] || die "Passwords do not match."
fi
[[ -n "$NEWPASS" ]] || die "Password is required."
# Same minimum as the server (minPasswordRunes in server/auth.go), counted in
# characters like the server: UTF-8 bytes minus continuation bytes, whatever the locale.
NEWPASS_CHARS=$(printf '%s' "$NEWPASS" | LC_ALL=C tr -d '\200-\277' | wc -c)
(( NEWPASS_CHARS >= 12 )) || die "Password must contain at least 12 characters."

# Pass the password to psql through an environment variable (\getenv reads it,
# so it does not appear in argv/process listings).
export DRACOS_RESET_NEWPASS="$NEWPASS"

# Generate bcrypt in the database and upsert the hash. :'newpw' is escaped
# automatically. CREATE EXTENSION is idempotent; the database role needs
# permission to create extensions.
SQL=$(cat <<SQL
\\set ON_ERROR_STOP on
\\getenv newpw DRACOS_RESET_NEWPASS
CREATE EXTENSION IF NOT EXISTS pgcrypto;
INSERT INTO settings(key, value)
VALUES ('$PASS_KEY', crypt(:'newpw', gen_salt('bf', $BCRYPT_COST)))
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now();
SQL
)

# ---- Execute ---------------------------------------------------------------
if [[ "$MODE" == "local" ]]; then
  # Connection priority: command-line arguments > DRACOS_PG_DSN > config.json.
  if [[ -z "$DSN" && -z "$HOST$USER$DBNAME" ]]; then
    [[ -n "$ENV_DSN" ]] && DSN="$ENV_DSN"
  fi
  if [[ -z "$DSN" && -z "$HOST$USER$DBNAME" ]]; then
    cfg="${CONFIG:-config.json}"
    if [[ -f "$cfg" ]]; then
      info "Reading database configuration from $cfg."
      apply_config_fields < <(read_config_json "$cfg")
    fi
  fi

  command -v psql >/dev/null 2>&1 || die "psql was not found; install postgresql-client or use -m docker."

  declare -a PSQL_ARGS=()
  if [[ -n "$DSN" ]]; then
    PSQL_ARGS=("$DSN")
    target="$DSN"
  else
    [[ -n "$USER"   ]] || die "Database user is missing; provide -U or a valid config.json/DSN."
    [[ -n "$DBNAME" ]] || die "Database name is missing; provide -d or a valid config.json/DSN."
    HOST="${HOST:-127.0.0.1}"; PORT="${PORT:-5432}"; SSLMODE="${SSLMODE:-disable}"
    PSQL_ARGS=(-h "$HOST" -p "$PORT" -U "$USER" -d "$DBNAME")
    [[ -n "$SSLMODE" ]] && export PGSSLMODE="$SSLMODE"
    [[ -n "$DBPASS" ]] && export PGPASSWORD="$DBPASS"
    target="$USER@$HOST:$PORT/$DBNAME"
  fi

  info "Target database: $target"
  if [[ "$ASSUME_YES" -ne 1 ]]; then
    read -r -p "Reset the DRACOS admin password in this database? [y/N] " ans
    [[ "$ans" == "y" || "$ans" == "Y" ]] || die "Cancelled."
  fi

  if ! printf '%s\n' "$SQL" | psql "${PSQL_ARGS[@]}" -v ON_ERROR_STOP=1 -q >/dev/null; then
    die "Write failed. If pgcrypto is missing or permission was denied, use a role allowed to create extensions or run CREATE EXTENSION pgcrypto first."
  fi

else
  # ---- docker ----
  command -v docker >/dev/null 2>&1 || die "Docker was not found."
  CONTAINER="${CONTAINER:-postgres}"

  # Prefer docker compose exec (service name), otherwise use docker exec (container name).
  if [[ -z "$EXEC_KIND" ]]; then
    if docker compose version >/dev/null 2>&1 && [[ -f docker-compose.yml ]]; then
      EXEC_KIND="compose"
    else
      EXEC_KIND="docker"
    fi
  fi

  # Container psql credentials: command-line values, then .env POSTGRES_* values,
  # then the Compose default (dracos).
  if [[ -f .env ]]; then
    # shellcheck disable=SC1091
    set -a; . ./.env; set +a
  fi
  DUSER="${USER:-${POSTGRES_USER:-dracos}}"
  DNAME="${DBNAME:-${POSTGRES_DB:-dracos}}"
  [[ -n "$DBPASS" ]] && export PGPASSWORD="$DBPASS"
  [[ -z "${PGPASSWORD:-}" && -n "${POSTGRES_PASSWORD:-}" ]] && export PGPASSWORD="$POSTGRES_PASSWORD"

  info "Target: psql -U $DUSER -d $DNAME inside container $CONTAINER (exec=$EXEC_KIND)."
  if [[ "$ASSUME_YES" -ne 1 ]]; then
    read -r -p "Reset the DRACOS admin password in this container database? [y/N] " ans
    [[ "$ans" == "y" || "$ans" == "Y" ]] || die "Cancelled."
  fi

  # Passing -e with only the variable name inherits it from this environment,
  # keeping the password out of the docker command arguments.
  declare -a EXEC_CMD
  if [[ "$EXEC_KIND" == "compose" ]]; then
    EXEC_CMD=(docker compose exec -T -e DRACOS_RESET_NEWPASS -e PGPASSWORD "$CONTAINER"
              psql -U "$DUSER" -d "$DNAME" -v ON_ERROR_STOP=1 -q)
  else
    EXEC_CMD=(docker exec -i -e DRACOS_RESET_NEWPASS -e PGPASSWORD "$CONTAINER"
              psql -U "$DUSER" -d "$DNAME" -v ON_ERROR_STOP=1 -q)
  fi

  if ! printf '%s\n' "$SQL" | "${EXEC_CMD[@]}" >/dev/null; then
    die "Write failed. Check the container name (-c), database account (.env POSTGRES_*), and pgcrypto permissions."
  fi
fi

unset DRACOS_RESET_NEWPASS
echo "✓ DRACOS admin password reset. Sign in with DRACOS and the new password; no restart is needed."
