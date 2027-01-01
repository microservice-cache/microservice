# Microservice Benchmarks

Local DeathStarBench-style microservice applications for single-node experiments:

- Social Network
- Hotel Reservation
- Movie Review
- Online Boutique

Each service is a standalone Go HTTP process. Stateful services talk to a dedicated in-memory state container. Everything runs as plain Docker containers on one machine. Images are built locally and are not pushed to a registry.

## Requirements

- Docker
- Go 1.22+
- Python 3 with PyYAML and requests
- curl
- Git submodules, for the OBI checkout

## Layout

```text
apps/<app>/<service>/main.go   service implementation
sidecar/                       optional reverse-proxy sidecar
state/                         in-memory HTTP key-value store
obi/                           OpenTelemetry eBPF Instrumentation submodule
obi.yaml                       OBI discovery and context-propagation settings
pkg/rpc/                       JSON RPC helpers
pkg/store/                     state client
pkg/load/                      shared load-generator engine
bench/<app>/                   populate scripts, datasets, and load generators
scripts/                       setup, build, deploy, bench, clean, and OBI
config.yaml                    host, network, resource limits, sidecar, and app services
.run/<app>.ports               host ports assigned at deploy time
```

## Quick start

```bash
git submodule update --init --depth 1 obi
./scripts/setup.sh
./scripts/build_images.sh social
./scripts/deploy.sh social
./scripts/bench.sh social
```

The same flow works for `hotel`, `movie`, and `boutique`.

```bash
./scripts/build_images.sh hotel
./scripts/deploy.sh hotel
./scripts/bench.sh hotel -duration 30s -concurrency 8
```

Build every image with `./scripts/build_images.sh`. Build one service with `./scripts/build_images.sh social home_timeline`.

## Runtime model

- All containers join the Docker network `microservice`.
- Every container listens on port `80`.
- Host ports are assigned by Docker (`-p 80`) and recorded in `.run/<app>.ports`.
- Each stateful service gets its own state container, for example `ms-state-social-post-storage`.
- Service-to-service calls use Docker DNS names without underscores, such as `http://poststorage:80`.
- Default resource limits are 1 CPU and 256 MiB memory per container.
- `deploy.sh` also sets `GOMAXPROCS=1` and `GOMEMLIMIT=192MiB`.
- Sidecar mode is off by default. When enabled, each service gets a forwarding sidecar that owns the original DNS name.

`config.yaml` is the source of truth for these settings.

## Sidecar mode

Sidecar mode is disabled in `config.yaml`. Enable it for one deploy with:

```bash
./scripts/build_images.sh sidecar
SIDECAR=1 ./scripts/deploy.sh social
./scripts/bench.sh social
```

Or set `sidecar.enabled: true` in `config.yaml`.

When sidecar mode is on:

- the service container is reachable as `<dns>-app`, for example `poststorage-app`
- the sidecar keeps the original DNS name `poststorage` and forwards every request to the service
- host ports are published on the sidecar, so populate and bench stay unchanged
- state traffic still goes directly to the per-service state container

The first sidecar only forwards HTTP. Later features can be added in `sidecar/` without changing service code.

## Benchmarks

`bench.sh` flushes state, populates data, then runs the Go load generator. Extra flags are forwarded to the load generator.

| App | Populate | Load mix |
| --- | --- | --- |
| social | Reed98 follows and 10 posts per user | 60% home timeline, 30% user timeline, 10% compose post |
| hotel | 100 users and 97,740 hotels | 80% search, 20% reservation |
| movie | 100 users, 10,000 movies, 42,666 cast members | 90% page read, 10% compose review |
| boutique | currencies and catalog products | browse, cart, home, checkout |

Default load settings are 30s duration and 8 concurrent workers.

```bash
./scripts/bench.sh social -duration 30s -concurrency 8
./scripts/bench.sh hotel -duration 30s -concurrency 8
./scripts/bench.sh movie -duration 30s -concurrency 8
./scripts/bench.sh boutique -duration 30s -concurrency 8
```

The load generator prints per-second RPS and latency percentiles, then a final summary.

## OBI traces

OBI is vendored as the `obi/` submodule. `obi.yaml` keeps Go-specific tracing enabled and turns on header context propagation:

- `skip_go_specific_tracers: false` keeps `gotracer`
- `context_propagation: headers` loads `tpinjector`
- `open_ports: 80` selects the service, state, and sidecar containers

```bash
./scripts/obi.sh build
./scripts/obi.sh start
./scripts/bench.sh social
./scripts/obi.sh stop
```

`start` builds OBI if `obi/bin/obi` is missing. The build skips the Java agent and other unused extras. At runtime this config loads `gotracer` and `tpinjector`. OBI needs root to load eBPF programs. Traces are printed to `.run/obi.log`.

## Cleanup

```bash
./scripts/obi.sh stop
./scripts/clean.sh social
./scripts/clean.sh --all
```

## Notes

- Boutique currently populates the 9 seed catalog products. The product catalog keeps at most 1,000 IDs in its `KEYS` list.
- Hotel populate writes about 98k profiles with 1,000-byte info strings. That working set is why the memory quota is 256 MiB.
- Movie and hotel populate use batched writes so single-core containers are not flooded with one HTTP request per record.
