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

Check local Docker, create the benchmark network, and pull Redis.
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

info "checking docker"
docker_cmd info >/dev/null || die "docker is not available"

info "creating network $NETWORK_NAME"
ensure_network

info "pulling $REDIS_IMAGE"
docker_cmd pull "$REDIS_IMAGE" >/dev/null

info "setup complete"
info "  network: $NETWORK_NAME"
info "  redis image: $REDIS_IMAGE"
info "next:"
info "  ./scripts/build_images.sh"
info "  ./scripts/deploy.sh social"

if [[ "$BUILD_IMAGES" -eq 1 ]]; then
  "$SCRIPT_DIR/build_images.sh"
fi
