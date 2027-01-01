#!/usr/bin/env bash
# Start one application's containers on this machine.
# Each stateful service gets its own state container.
# Host ports are assigned by Docker.
# Usage:
#   ./scripts/deploy.sh social
#   SIDECAR=1 ./scripts/deploy.sh social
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

SIDECAR_ON=0
if sidecar_enabled; then
  SIDECAR_ON=1
  docker_cmd image inspect "$SIDECAR_IMAGE" >/dev/null 2>&1 \
    || die "missing image $SIDECAR_IMAGE; run ./scripts/build_images.sh sidecar"
fi

remove_if_exists() {
  local name="$1"
  if docker_cmd ps -a --format '{{.Names}}' | grep -qx "$name"; then
    docker_cmd rm -f "$name" >/dev/null
  fi
}

# Drop the old shared state container if it is still around.
remove_if_exists ms-state

mkdir -p "$RUN_DIR"
: >"$(ports_file "$APP")"

info "starting per-service state for $APP"
while IFS='|' read -r app service has_state; do
  [[ "$has_state" == "true" ]] || continue
  name="$(state_container_name "$app" "$service")"
  dns="$(state_dns "$service")"
  remove_if_exists "$name"
  docker_cmd run -d \
    --name "$name" \
    --network "$NETWORK_NAME" \
    --network-alias "$dns" \
    --cpus="$CPU_LIMIT" \
    --memory="$MEMORY_LIMIT" \
    -p "${CONTAINER_PORT}" \
    -e "PORT=${CONTAINER_PORT}" \
    -e "GOMAXPROCS=${CPU_LIMIT}" \
    -e "GOMEMLIMIT=192MiB" \
    "$STATE_IMAGE" >/dev/null
  state_port="$(published_port "$name")"
  write_port "$APP" "${service}.state" "$state_port"
  info "  $name  ${HOST}:${state_port} -> ${CONTAINER_PORT}"
  wait_http "http://${HOST}:${state_port}/health" \
    || die "state for $service did not become ready"
  curl -fsS -X POST "http://${HOST}:${state_port}/flush" >/dev/null \
    || die "failed to flush state for $service"
done < <(app_services "$APP")

# Collect SVC_* assignments once.
mapfile -t SVC_ENV < <(service_env_flags "$APP")
SVC_ARGS=()
for assignment in "${SVC_ENV[@]}"; do
  SVC_ARGS+=(-e "$assignment")
done

info "deploying $APP"
if [[ "$SIDECAR_ON" -eq 1 ]]; then
  info "sidecar mode enabled"
fi
while IFS='|' read -r app service has_state; do
  image="$(image_name "$app" "$service")"
  name="$(container_name "$app" "$service")"
  dns="$(service_dns "$service")"
  sidecar_name="$(sidecar_container_name "$app" "$service")"

  docker_cmd image inspect "$image" >/dev/null 2>&1 \
    || die "missing image $image; run ./scripts/build_images.sh $app"

  remove_if_exists "$name"
  remove_if_exists "$sidecar_name"

  state_args=()
  if [[ "$has_state" == "true" ]]; then
    state_args=(-e "STATE_ADDR=http://$(state_dns "$service"):${CONTAINER_PORT}")
  fi

  service_alias="$dns"
  publish_args=(-p "${CONTAINER_PORT}")
  if [[ "$SIDECAR_ON" -eq 1 ]]; then
    service_alias="$(app_dns "$service")"
    publish_args=()
  fi

  docker_cmd run -d \
    --name "$name" \
    --network "$NETWORK_NAME" \
    --network-alias "$service_alias" \
    --cpus="$CPU_LIMIT" \
    --memory="$MEMORY_LIMIT" \
    "${publish_args[@]}" \
    -e "PORT=${CONTAINER_PORT}" \
    -e "GOMAXPROCS=${CPU_LIMIT}" \
    -e "GOMEMLIMIT=192MiB" \
    -e "APP_NAME=${service}" \
    "${state_args[@]}" \
    "${SVC_ARGS[@]}" \
    "$image" >/dev/null

  if [[ "$SIDECAR_ON" -eq 1 ]]; then
    docker_cmd run -d \
      --name "$sidecar_name" \
      --network "$NETWORK_NAME" \
      --network-alias "$dns" \
      --cpus="$SIDECAR_CPU_LIMIT" \
      --memory="$SIDECAR_MEMORY_LIMIT" \
      -p "${CONTAINER_PORT}" \
      -e "PORT=${CONTAINER_PORT}" \
      -e "GOMAXPROCS=1" \
      -e "GOMEMLIMIT=48MiB" \
      -e "UPSTREAM=http://$(app_dns "$service"):${CONTAINER_PORT}" \
      "$SIDECAR_IMAGE" >/dev/null
    host_port="$(published_port "$sidecar_name")"
    info "  $name  alias=${service_alias}"
    info "  $sidecar_name  ${HOST}:${host_port} -> ${CONTAINER_PORT} -> ${service_alias}"
  else
    host_port="$(published_port "$name")"
    info "  $name  ${HOST}:${host_port} -> ${CONTAINER_PORT}"
  fi
  write_port "$APP" "$service" "$host_port"
done < <(app_services "$APP")

info "waiting for heartbeats"
while IFS='|' read -r _ service _; do
  host_port="$(runtime_port "$APP" "$service")"
  url="http://${HOST}:${host_port}/heartbeat"
  wait_http "$url" || die "service $service did not become ready at $url"
done < <(app_services "$APP")

info "$APP is ready"
info "  resources: cpus=${CPU_LIMIT} memory=${MEMORY_LIMIT}"
if [[ "$SIDECAR_ON" -eq 1 ]]; then
  info "  sidecar: cpus=${SIDECAR_CPU_LIMIT} memory=${SIDECAR_MEMORY_LIMIT}"
fi
info "  ports: $(ports_file "$APP")"
info "client endpoints:"
while IFS='|' read -r _ service has_state; do
  info "  ${service}=http://$(service_addr "$APP" "$service")"
  if [[ "$has_state" == "true" ]]; then
    info "  ${service}.state=http://${HOST}:$(runtime_port "$APP" "${service}.state")"
  fi
done < <(app_services "$APP")
