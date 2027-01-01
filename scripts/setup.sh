#!/usr/bin/env bash
# Prepare the local machine for Docker-based microservice benchmarks.
# Usage:
#   ./scripts/setup.sh
#   ./scripts/setup.sh --build
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

BUILD_IMAGES=0
for arg in "$@"; do
  case "$arg" in
    --build) BUILD_IMAGES=1 ;;
    -h|--help)
      cat <<'EOF'
Usage: ./scripts/setup.sh [--build]

Check local Docker and create the benchmark network.
Pass --build to compile service images after setup.
EOF
      exit 0
      ;;
    *)
      die "unknown argument: $arg"
      ;;
  esac
done

need_cmd curl
need_cmd docker
need_cmd python3
need_cmd git
python3 -c 'import yaml' >/dev/null 2>&1 || die "python3 pyyaml is required to read config.yaml"

info "checking docker"
docker_cmd info >/dev/null || die "docker is not available"

if [[ ! -f "$ROOT/obi/go.mod" ]]; then
  info "initializing OBI submodule"
  git -C "$ROOT" submodule update --init --depth 1 obi
fi

info "creating network $NETWORK_NAME"
ensure_network

info "setup complete"
info "  network: $NETWORK_NAME"
info "  state image: $STATE_IMAGE"
info "next:"
info "  ./scripts/build_images.sh"
info "  ./scripts/deploy.sh social"

if [[ "$BUILD_IMAGES" -eq 1 ]]; then
  "$SCRIPT_DIR/build_images.sh"
fi
