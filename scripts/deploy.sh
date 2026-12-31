#!/usr/bin/env bash
# Start Redis and one application's containers on this machine.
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

if docker_cmd ps -a --format '{{.Names}}' | grep -qx "$REDIS_CONTAINER"; then
  info "starting existing redis container: $REDIS_CONTAINER"
  docker_cmd start "$REDIS_CONTAINER" >/dev/null
else
  info "starting redis: $REDIS_CONTAINER"
  docker_cmd run -d \
    --name "$REDIS_CONTAINER" \
    --network "$NETWORK_NAME" \
    --network-alias redis \
    -p "${REDIS_HOST_PORT}:6379" \
    "$REDIS_IMAGE" >/dev/null
fi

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
    -e "REDIS_ADDR=redis:6379" \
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
info "client endpoints:"
while IFS='|' read -r _ service host_port; do
  info "  ${service}=http://127.0.0.1:${host_port}"
done < <(app_services "$APP")
