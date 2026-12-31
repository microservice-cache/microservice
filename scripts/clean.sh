#!/usr/bin/env bash
# Stop and remove benchmark containers on this machine.
# Usage:
#   ./scripts/clean.sh social
#   ./scripts/clean.sh
#   ./scripts/clean.sh --all
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

need_cmd docker
docker_cmd info >/dev/null || die "docker is not available"

remove_container() {
  local name="$1"
  if docker_cmd ps -a --format '{{.Names}}' | grep -qx "$name"; then
    info "removing $name"
    docker_cmd rm -f "$name" >/dev/null
  fi
}

clean_app() {
  local app="$1"
  local service name
  while IFS='|' read -r _ service _; do
    name="$(container_name "$app" "$service")"
    remove_container "$name"
  done < <(app_services "$app")
}

if [[ $# -eq 0 ]]; then
  while read -r app; do
    clean_app "$app"
  done < <(all_apps)
elif [[ $# -eq 1 && "$1" == "--all" ]]; then
  while read -r app; do
    clean_app "$app"
  done < <(all_apps)
  remove_container "$REDIS_CONTAINER"
elif [[ $# -eq 1 ]]; then
  clean_app "$1"
else
  die "usage: $0 [app|--all]"
fi

info "clean complete"
