#!/usr/bin/env bash
# Shared helpers for local Docker scripts.

set -euo pipefail

SCRIPTS_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPTS_DIR/.." && pwd)"
CONFIG_FILE="${CONFIG_FILE:-$ROOT/config.yaml}"
DOCKERFILE="${DOCKERFILE:-$ROOT/docker/Dockerfile}"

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
  STATE_HOST_PORT="$(cfg_get state host_port)"
  STATE_PATH="$(cfg_get state path)"
  STATE_CONTAINER="${STATE_CONTAINER:-ms-state}"
  STATE_IMAGE="${STATE_IMAGE:-${IMAGE_PREFIX}/state:${IMAGE_TAG}}"
}

load_config

flush_state() {
  wait_http "http://${HOST}:${STATE_HOST_PORT}/health" 10 \
    || die "state service is not running"
  curl -fsS -X POST "http://${HOST}:${STATE_HOST_PORT}/flush" >/dev/null \
    || die "failed to flush state"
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

# Docker DNS name used by service-to-service calls.
service_dns() {
  local service="$1"
  printf '%s\n' "${service//_/}"
}

service_host_port() {
  local app="$1"
  local service="$2"
  cfg_get apps "$app" "$service"
}

service_addr() {
  local app="$1"
  local service="$2"
  printf '%s:%s\n' "$HOST" "$(service_host_port "$app" "$service")"
}

ensure_network() {
  if ! docker_cmd network inspect "$NETWORK_NAME" >/dev/null 2>&1; then
    info "creating docker network: $NETWORK_NAME"
    docker_cmd network create "$NETWORK_NAME" >/dev/null
  fi
}

# app|service|host_port from config.yaml
app_services() {
  local app="$1"
  python3 - "$CONFIG_FILE" "$app" <<'PY'
import sys, yaml
cfg = yaml.safe_load(open(sys.argv[1])) or {}
app = sys.argv[2]
services = (cfg.get("apps") or {}).get(app)
if not services:
    sys.exit(f"unknown app: {app}")
for service, port in services.items():
    print(f"{app}|{service}|{port}")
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
