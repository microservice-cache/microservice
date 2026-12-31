#!/usr/bin/env bash
# Shared helpers for local Docker scripts.

set -euo pipefail

SCRIPTS_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPTS_DIR/.." && pwd)"

NETWORK_NAME="${NETWORK_NAME:-microservice}"
STATE_CONTAINER="${STATE_CONTAINER:-ms-state}"
STATE_IMAGE="${STATE_IMAGE:-microservice/state:dev}"
STATE_HOST_PORT="${STATE_HOST_PORT:-3000}"
STATE_PATH="${STATE_PATH:-state}"
IMAGE_PREFIX="${IMAGE_PREFIX:-microservice}"
IMAGE_TAG="${IMAGE_TAG:-dev}"
CONTAINER_PORT="${CONTAINER_PORT:-3000}"
DOCKERFILE="${DOCKERFILE:-$ROOT/docker/Dockerfile}"

die() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

info() {
  printf '%s\n' "$*"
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

ensure_network() {
  if ! docker_cmd network inspect "$NETWORK_NAME" >/dev/null 2>&1; then
    info "creating docker network: $NETWORK_NAME"
    docker_cmd network create "$NETWORK_NAME" >/dev/null
  fi
}

# app|service|host_port
# Host ports are unique so more than one app can run at the same time.
app_services() {
  local app="$1"
  case "$app" in
    social)
      cat <<'EOF'
social|post_storage|3100
social|home_timeline|3101
social|user_timeline|3102
social|social_graph|3103
social|compose_post|3104
EOF
      ;;
    hotel)
      cat <<'EOF'
hotel|frontend|3200
hotel|profile|3201
hotel|rate|3202
hotel|reservation|3203
hotel|search|3204
hotel|user|3205
EOF
      ;;
    movie)
      cat <<'EOF'
movie|cast_info|3300
movie|compose_review|3301
movie|frontend|3302
movie|movie_id|3303
movie|movie_info|3304
movie|movie_reviews|3305
movie|page|3306
movie|plot|3307
movie|review_storage|3308
movie|unique_id|3309
movie|user|3310
movie|user_reviews|3311
EOF
      ;;
    boutique)
      cat <<'EOF'
boutique|cart|3400
boutique|checkout|3401
boutique|currency|3402
boutique|email|3403
boutique|frontend|3404
boutique|payment|3405
boutique|product_catalog|3406
boutique|recommendations|3407
boutique|shipping|3408
EOF
      ;;
    *)
      die "unknown app: $app (expected social|hotel|movie|boutique)"
      ;;
  esac
}

all_apps() {
  printf '%s\n' social hotel movie boutique
}

# Print SVC_* env flags for every service of an app, using Docker DNS.
service_env_flags() {
  local app="$1"
  local line service dns
  while IFS='|' read -r _ service _; do
    dns="$(service_dns "$service")"
    printf -- '-e SVC_%s=http://%s:%s\n' "$(printf '%s' "$dns" | tr '[:lower:]' '[:upper:]')" "$dns" "$CONTAINER_PORT"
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
