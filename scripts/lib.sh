#!/usr/bin/env bash
# Shared helpers for local Docker scripts.

set -euo pipefail

SCRIPTS_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPTS_DIR/.." && pwd)"
CONFIG_FILE="${CONFIG_FILE:-$ROOT/config.yaml}"
DOCKERFILE="${DOCKERFILE:-$ROOT/docker/Dockerfile}"
RUN_DIR="${RUN_DIR:-$ROOT/.run}"

die() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

info() {
  printf '%s\n' "$*"
}

step() {
  printf '\n==> %s\n' "$*"
}

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || die "missing command: $1"
}

# Prefer the current user; fall back to sudo on this machine.
docker_cmd() {
  if docker info >/dev/null 2>&1; then
    docker "$@"
  else
    sudo docker "$@"
  fi
}

cfg_get() {
  python3 - "$CONFIG_FILE" "$@" <<'PY'
import sys, yaml
cfg = yaml.safe_load(open(sys.argv[1])) or {}
cur = cfg
for key in sys.argv[2:]:
    if not isinstance(cur, dict) or key not in cur:
        sys.exit(f"missing config key: {'.'.join(sys.argv[2:])}")
    cur = cur[key]
print(cur)
PY
}

load_config() {
  [[ -f "$CONFIG_FILE" ]] || die "missing $CONFIG_FILE"
  need_cmd python3
  HOST="$(cfg_get host)"
  CONTAINER_PORT="$(cfg_get container_port)"
  NETWORK_NAME="$(cfg_get network)"
  IMAGE_PREFIX="$(cfg_get image_prefix)"
  IMAGE_TAG="$(cfg_get image_tag)"
  STATE_PATH="$(cfg_get state path)"
  STATE_IMAGE="${STATE_IMAGE:-${IMAGE_PREFIX}/state:${IMAGE_TAG}}"
  CPU_LIMIT="$(cfg_get resources cpus)"
  MEMORY_LIMIT="$(cfg_get resources memory)"
  SIDECAR_PATH="$(cfg_get sidecar path)"
  SIDECAR_CPU_LIMIT="$(cfg_get sidecar resources cpus)"
  SIDECAR_MEMORY_LIMIT="$(cfg_get sidecar resources memory)"
  SIDECAR_IMAGE="${SIDECAR_IMAGE:-${IMAGE_PREFIX}/sidecar:${IMAGE_TAG}}"
}

load_config

ports_file() {
  local app="$1"
  printf '%s/%s.ports\n' "$RUN_DIR" "$app"
}

published_port() {
  local container="$1"
  local mapped
  mapped="$(docker_cmd port "$container" "${CONTAINER_PORT}/tcp" | head -n 1)"
  [[ -n "$mapped" ]] || die "no published port for $container"
  printf '%s\n' "${mapped##*:}"
}

write_port() {
  local app="$1"
  local key="$2"
  local port="$3"
  mkdir -p "$RUN_DIR"
  printf '%s=%s\n' "$key" "$port" >>"$(ports_file "$app")"
}

runtime_port() {
  local app="$1"
  local key="$2"
  local file
  file="$(ports_file "$app")"
  [[ -f "$file" ]] || die "missing $file; deploy $app first"
  local port
  port="$(awk -F= -v key="$key" '$1 == key { print $2; exit }' "$file")"
  [[ -n "$port" ]] || die "missing port for $key in $file"
  printf '%s\n' "$port"
}

service_addr() {
  local app="$1"
  local service="$2"
  printf '%s:%s\n' "$HOST" "$(runtime_port "$app" "$service")"
}

state_container_name() {
  local app="$1"
  local service="$2"
  printf 'ms-state-%s-%s\n' "$app" "${service//_/-}"
}

state_dns() {
  local service="$1"
  printf 'state-%s\n' "$(service_dns "$service")"
}

flush_app_state() {
  local app="$1"
  local service has_state state_port
  while IFS='|' read -r _ service has_state; do
    [[ "$has_state" == "true" ]] || continue
    state_port="$(runtime_port "$app" "${service}.state")"
    wait_http "http://${HOST}:${state_port}/health" 10 \
      || die "state for $service is not running"
    curl -fsS -X POST "http://${HOST}:${state_port}/flush" >/dev/null \
      || die "failed to flush state for $service"
  done < <(app_services "$app")
}

image_name() {
  local app="$1"
  local service="$2"
  printf '%s/%s-%s:%s\n' "$IMAGE_PREFIX" "$app" "${service//_/-}" "$IMAGE_TAG"
}

container_name() {
  local app="$1"
  local service="$2"
  printf 'ms-%s-%s\n' "$app" "${service//_/-}"
}

sidecar_container_name() {
  local app="$1"
  local service="$2"
  printf 'ms-sidecar-%s-%s\n' "$app" "${service//_/-}"
}

# Docker DNS name used by service-to-service calls.
service_dns() {
  local service="$1"
  printf '%s\n' "${service//_/}"
}

app_dns() {
  local service="$1"
  printf '%s-app\n' "$(service_dns "$service")"
}

sidecar_enabled() {
  local value
  if [[ -n "${SIDECAR:-}" ]]; then
    value="$SIDECAR"
  else
    value="$(cfg_get sidecar enabled)"
  fi
  case "$value" in
    1|true|True|TRUE|yes|on) return 0 ;;
    *) return 1 ;;
  esac
}

ensure_network() {
  if ! docker_cmd network inspect "$NETWORK_NAME" >/dev/null 2>&1; then
    info "creating docker network: $NETWORK_NAME"
    docker_cmd network create "$NETWORK_NAME" >/dev/null
  fi
}

# app|service|has_state from config.yaml
app_services() {
  local app="$1"
  python3 - "$CONFIG_FILE" "$app" <<'PY'
import sys, yaml
cfg = yaml.safe_load(open(sys.argv[1])) or {}
app = sys.argv[2]
services = (cfg.get("apps") or {}).get(app)
if not services:
    sys.exit(f"unknown app: {app}")
for service, spec in services.items():
    has_state = False
    if isinstance(spec, dict):
        has_state = bool(spec.get("state"))
    print(f"{app}|{service}|{str(has_state).lower()}")
PY
}

all_apps() {
  python3 - "$CONFIG_FILE" <<'PY'
import sys, yaml
cfg = yaml.safe_load(open(sys.argv[1])) or {}
for app in (cfg.get("apps") or {}):
    print(app)
PY
}

# Print SVC_* environment assignments for every service of an app, using Docker DNS.
service_env_flags() {
  local app="$1"
  local line service dns
  while IFS='|' read -r _ service _; do
    dns="$(service_dns "$service")"
    printf 'SVC_%s=http://%s:%s\n' "$(printf '%s' "$dns" | tr '[:lower:]' '[:upper:]')" "$dns" "$CONTAINER_PORT"
  done < <(app_services "$app")
}

wait_http() {
  local url="$1"
  local tries="${2:-50}"
  local i
  for ((i = 1; i <= tries; i++)); do
    if curl -fsS "$url" >/dev/null 2>&1; then
      return 0
    fi
    sleep 0.2
  done
  return 1
}
