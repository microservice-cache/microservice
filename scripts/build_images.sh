#!/usr/bin/env bash
# Build service images locally. Does not push to a registry.
# Usage:
#   ./scripts/build_images.sh
#   ./scripts/build_images.sh state
#   ./scripts/build_images.sh sidecar
#   ./scripts/build_images.sh social
#   ./scripts/build_images.sh social home_timeline
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

need_cmd docker
docker_cmd info >/dev/null || die "docker is not available"

[[ -f "$DOCKERFILE" ]] || die "missing $DOCKERFILE (add the shared image build later)"

build_path() {
  local service_path="$1"
  local image="$2"

  [[ -d "$ROOT/$service_path" ]] || die "missing service directory: $service_path"

  info "building $image"
  docker_cmd build \
    -f "$DOCKERFILE" \
    --build-arg "SERVICE_PATH=${service_path}" \
    -t "$image" \
    "$ROOT"
}

build_state() {
  build_path "$STATE_PATH" "$STATE_IMAGE"
}

build_sidecar() {
  build_path "$SIDECAR_PATH" "$SIDECAR_IMAGE"
}

build_one() {
  local app="$1"
  local service="$2"
  build_path "apps/${app}/${service}" "$(image_name "$app" "$service")"
}

build_app() {
  local app="$1"
  local line service
  while IFS='|' read -r _ service _; do
    build_one "$app" "$service"
  done < <(app_services "$app")
}

if [[ $# -eq 0 ]]; then
  build_state
  build_sidecar
  while read -r app; do
    build_app "$app"
  done < <(all_apps)
elif [[ $# -eq 1 && "$1" == "state" ]]; then
  build_state
elif [[ $# -eq 1 && "$1" == "sidecar" ]]; then
  build_sidecar
elif [[ $# -eq 1 ]]; then
  build_state
  build_sidecar
  build_app "$1"
elif [[ $# -eq 2 ]]; then
  app_services "$1" | awk -F'|' -v svc="$2" '$2 == svc { found=1 } END { exit found ? 0 : 1 }' \
    || die "unknown service $2 for app $1"
  build_one "$1" "$2"
else
  die "usage: $0 [app] [service]"
fi

info "build complete"
