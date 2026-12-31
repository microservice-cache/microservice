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

## Layout

```text
apps/<app>/<service>/main.go   service implementation
state/                         in-memory HTTP key-value store
pkg/rpc/                       JSON RPC helpers
pkg/store/                     state client
pkg/load/                      shared load-generator engine
bench/<app>/                   populate scripts, datasets, and load generators
scripts/                       setup, build, deploy, bench, clean
config.yaml                    host, network, resource limits, and app services
.run/<app>.ports               host ports assigned at deploy time
```

## Quick start

```bash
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

`config.yaml` is the source of truth for these settings.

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

## Cleanup

```bash
./scripts/clean.sh social
./scripts/clean.sh --all
```

## Notes

- Boutique currently populates the 9 seed catalog products. The product catalog keeps at most 1,000 IDs in its `KEYS` list.
- Hotel populate writes about 98k profiles with 1,000-byte info strings. That working set is why the memory quota is 256 MiB.
- Movie and hotel populate use batched writes so single-core containers are not flooded with one HTTP request per record.
