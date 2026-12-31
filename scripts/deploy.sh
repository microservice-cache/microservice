#!/usr/bin/env bash
# Start the Go state service and one application's containers on this machine.
# Usage:
#   ./scripts/deploy.sh social
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

[[ $# -eq 1 ]] || die "usage: $0 <social|hotel|movie|boutique>"
APP="$1"

need_cmd curl
need_cmd docker
docker_cmd info >/dev/null || die "docker is not available"

ensure_network

docker_cmd image inspect "$STATE_IMAGE" >/dev/null 2>&1 \
  || die "missing image $STATE_IMAGE; run ./scripts/build_images.sh state"

if docker_cmd ps -a --format '{{.Names}}' | grep -qx "$STATE_CONTAINER"; then
  docker_cmd rm -f "$STATE_CONTAINER" >/dev/null
fi

info "starting state: $STATE_CONTAINER  127.0.0.1:${STATE_HOST_PORT} -> ${CONTAINER_PORT}"
docker_cmd run -d \
  --name "$STATE_CONTAINER" \
  --network "$NETWORK_NAME" \
  --network-alias state \
  -p "${STATE_HOST_PORT}:${CONTAINER_PORT}" \
  -e "PORT=${CONTAINER_PORT}" \
  "$STATE_IMAGE" >/dev/null

wait_http "http://127.0.0.1:${STATE_HOST_PORT}/health" \
  || die "state service did not become ready"
curl -fsS -X POST "http://127.0.0.1:${STATE_HOST_PORT}/flush" >/dev/null \
  || die "failed to flush state"

# Collect SVC_* flags once.
mapfile -t SVC_ENV < <(service_env_flags "$APP")

info "deploying $APP"
while IFS='|' read -r app service host_port; do
  image="$(image_name "$app" "$service")"
  name="$(container_name "$app" "$service")"
  dns="$(service_dns "$service")"

  docker_cmd image inspect "$image" >/dev/null 2>&1 \
    || die "missing image $image; run ./scripts/build_images.sh $app"

  if docker_cmd ps -a --format '{{.Names}}' | grep -qx "$name"; then
    docker_cmd rm -f "$name" >/dev/null
  fi

  info "  $name  127.0.0.1:${host_port} -> ${CONTAINER_PORT}"
  docker_cmd run -d \
    --name "$name" \
    --network "$NETWORK_NAME" \
    --network-alias "$dns" \
    -p "${host_port}:${CONTAINER_PORT}" \
    -e "PORT=${CONTAINER_PORT}" \
    -e "STATE_ADDR=http://state:${CONTAINER_PORT}" \
    -e "APP_NAME=${service}" \
    "${SVC_ENV[@]}" \
    "$image" >/dev/null
done < <(app_services "$APP")

info "waiting for heartbeats"
while IFS='|' read -r _ service host_port; do
  url="http://127.0.0.1:${host_port}/heartbeat"
  wait_http "$url" || die "service $service did not become ready at $url"
done < <(app_services "$APP")

info "$APP is ready"
info "  state=http://127.0.0.1:${STATE_HOST_PORT}"
info "client endpoints:"
while IFS='|' read -r _ service host_port; do
  info "  ${service}=http://127.0.0.1:${host_port}"
done < <(app_services "$APP")
