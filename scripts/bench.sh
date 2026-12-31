#!/usr/bin/env bash
# Reset state, populate, and run the Go load generator for one application.
# Usage:
#   ./scripts/bench.sh social
#   ./scripts/bench.sh social -duration 30s -concurrency 8
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

[[ $# -ge 1 ]] || die "usage: $0 <social> [load flags]"
APP="$1"
shift

need_cmd python3
need_cmd go
need_cmd curl

case "$APP" in
  social)
    social_graph="$(service_addr social social_graph)"
    compose_post="$(service_addr social compose_post)"
    home_timeline="$(service_addr social home_timeline)"
    user_timeline="$(service_addr social user_timeline)"

    wait_http "http://${social_graph}/heartbeat" 5 \
      || die "social is not running; deploy it first with ./scripts/deploy.sh social"

    step "reset state"
    flush_app_state social
    info "    state flushed"

    step "populate social"
    python3 "$ROOT/bench/social/populate.py" \
      --social-graph "$social_graph" \
      --compose-post "$compose_post" \
      --analysis-file "$ROOT/bench/social/socfb/socfb-analysis.txt"

    step "load social"
    (
      cd "$ROOT"
      go run ./bench/load \
        -app social \
        -analysis-file "$ROOT/bench/social/socfb/socfb-analysis.txt" \
        -compose-post "$compose_post" \
        -home-timeline "$home_timeline" \
        -user-timeline "$user_timeline" \
        "$@"
    )
    ;;
  *)
    die "benchmark is only wired for social right now"
    ;;
esac
