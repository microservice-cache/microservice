#!/usr/bin/env bash
# Build and run OBI against the local microservice containers.
# Usage:
#   ./scripts/obi.sh build
#   ./scripts/obi.sh start
#   ./scripts/obi.sh stop
#   ./scripts/obi.sh status
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

OBI_DIR="${OBI_DIR:-$ROOT/obi}"
OBI_CONFIG="${OBI_CONFIG:-$ROOT/obi.yaml}"
OBI_BIN="${OBI_BIN:-$OBI_DIR/bin/obi}"
OBI_PID_FILE="$RUN_DIR/obi.pid"
OBI_LOG_FILE="$RUN_DIR/obi.log"

usage() {
  cat <<'EOF'
Usage: ./scripts/obi.sh <build|start|stop|status>

Build OBI from the submodule, then start or stop tracing for the local services.
EOF
}

need_obi_checkout() {
  [[ -f "$OBI_DIR/go.mod" ]] || die "missing $OBI_DIR; run git submodule update --init --depth 1 obi"
  [[ -f "$OBI_CONFIG" ]] || die "missing $OBI_CONFIG"
}

obi_pid() {
  if [[ -f "$OBI_PID_FILE" ]]; then
    local pid
    pid="$(cat "$OBI_PID_FILE")"
    if [[ -n "$pid" ]] && sudo kill -0 "$pid" >/dev/null 2>&1; then
      printf '%s\n' "$pid"
      return 0
    fi
  fi
  return 1
}

java_agent_jar() {
  printf '%s\n' "$OBI_DIR/pkg/internal/java/embedded/obi-java-agent.jar"
}

restore_java_agent_placeholder() {
  git -C "$OBI_DIR" checkout -- pkg/internal/java/embedded/obi-java-agent.jar >/dev/null 2>&1 || true
}

stub_java_agent() {
  # The official binary embeds this file. These Go services never load the Java agent.
  printf 'OBI_JAVA_AGENT_STUB\n' >"$(java_agent_jar)"
}

ensure_nvml_helper() {
  local arch helper
  arch="$(go env GOARCH)"
  helper="$OBI_DIR/pkg/internal/nvml/embedded/${arch}/obi-nvml-helper"
  if [[ ! -s "$helper" ]]; then
    make -C "$OBI_DIR" nvml-helper-build
  fi
}

build_obi() {
  need_obi_checkout
  need_cmd make
  need_cmd go
  need_cmd docker
  need_cmd git
  docker_cmd info >/dev/null || die "docker is not available"

  step "building OBI from $OBI_DIR"
  # Generate eBPF objects for this machine only. Skip Java agent and k8s-cache.
  make -C "$OBI_DIR" docker-generate BPF_TARGETS="$(go env GOARCH)"
  stub_java_agent
  ensure_nvml_helper
  mkdir -p "$OBI_DIR/bin"
  (
    cd "$OBI_DIR"
    CGO_ENABLED=0 go build -o bin/obi ./cmd/obi
  )
  restore_java_agent_placeholder
  [[ -x "$OBI_BIN" ]] || die "OBI build did not produce $OBI_BIN"
  info "built $OBI_BIN"
}

start_obi() {
  need_obi_checkout
  mkdir -p "$RUN_DIR"

  if pid="$(obi_pid)"; then
    info "OBI already running pid=$pid"
    return 0
  fi

  if [[ ! -x "$OBI_BIN" ]]; then
    build_obi
  fi

  step "starting OBI"
  # eBPF tracing needs root. Record the OBI pid after exec so stop can find it.
  sudo bash -c 'echo $$ >"$1"; exec "$2" --config="$3"' \
    _ "$OBI_PID_FILE" "$OBI_BIN" "$OBI_CONFIG" \
    >>"$OBI_LOG_FILE" 2>&1 &

  local i
  for ((i = 1; i <= 50; i++)); do
    if pid="$(obi_pid)"; then
      sleep 0.3
      if sudo kill -0 "$pid" >/dev/null 2>&1; then
        info "OBI started pid=$pid"
        info "  config: $OBI_CONFIG"
        info "  log: $OBI_LOG_FILE"
        return 0
      fi
      break
    fi
    sleep 0.1
  done
  die "OBI failed to start; see $OBI_LOG_FILE"
}

stop_obi() {
  if ! pid="$(obi_pid)"; then
    rm -f "$OBI_PID_FILE"
    info "OBI is not running"
    return 0
  fi

  step "stopping OBI pid=$pid"
  sudo kill "$pid" >/dev/null 2>&1 || true
  local i
  for ((i = 1; i <= 50; i++)); do
    if ! sudo kill -0 "$pid" >/dev/null 2>&1; then
      rm -f "$OBI_PID_FILE"
      info "OBI stopped"
      return 0
    fi
    sleep 0.1
  done
  sudo kill -9 "$pid" >/dev/null 2>&1 || true
  rm -f "$OBI_PID_FILE"
  info "OBI stopped"
}

status_obi() {
  if pid="$(obi_pid)"; then
    info "OBI running pid=$pid"
    info "  config: $OBI_CONFIG"
    info "  log: $OBI_LOG_FILE"
  else
    info "OBI is not running"
    return 1
  fi
}

cmd="${1:-}"
case "$cmd" in
  build) build_obi ;;
  start) start_obi ;;
  stop) stop_obi ;;
  status) status_obi ;;
  -h|--help|"") usage ;;
  *) die "unknown command: $cmd" ;;
esac
