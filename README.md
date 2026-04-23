# pgmark

> PostgreSQL benchmarking, the right way.

pgmark is a dead simple CLI tool for benchmarking PostgreSQL using industry-standard TPC-C and TPC-H workloads. It runs the benchmark engine directly on the target server via SSH — no manual setup, no stitching together scripts. Point it at a PostgreSQL instance and get results.

## Install

```bash
# build from source
git clone https://github.com/ahsanhadi/pgmark
cd pgmark
go build -o pgmark .
```

Pre-built binaries for Linux, macOS, and Windows coming with the v0.1.0 release.

## Usage

```bash
# run TPC-C with auto engine selection
pgmark run --benchmark tpc-c --scale 100 --duration 30m --concurrency 64 \
  --pg-host mydb.example.com --pg-user postgres --pg-password secret \
  --ssh-user ec2-user --ssh-password secret

# force pgbench engine
pgmark run --benchmark tpc-c --engine pgbench --scale 100 --duration 30m --concurrency 64 \
  --pg-host mydb.example.com --pg-user postgres --pg-password secret

# force HammerDB engine
pgmark run --benchmark tpc-c --engine hammerdb --scale 100 --duration 30m --concurrency 64 \
  --pg-host mydb.example.com --pg-user postgres --pg-password secret

# run TPC-H (HammerDB only)
pgmark run --benchmark tpc-h --scale 100 \
  --pg-host mydb.example.com --pg-user postgres --pg-password secret

# use a config file
pgmark run --config pgmark.yaml

# specify a custom install location for HammerDB on the remote server
pgmark run --benchmark tpc-c --engine hammerdb --install-dir /opt/hammerdb \
  --pg-host mydb.example.com --pg-user postgres --pg-password secret
```

## Benchmark engines

pgmark supports two engines. Use `--engine` to choose, or let it auto-detect:

| Engine | Flag | Best for |
|--------|------|----------|
| **HammerDB** | `--engine hammerdb` | TPC-C and TPC-H on x86_64 servers. Industry standard — most vendors publish performance numbers against it |
| **pgbench** | `--engine pgbench` | TPC-B style OLTP. Ships with PostgreSQL, works on ARM64 |
| **auto** *(default)* | `--engine auto` | Uses HammerDB on x86_64, falls back to pgbench on ARM64 automatically |

> **Note:** HammerDB has no ARM64 binary. pgmark detects this automatically and switches to pgbench. TPC-H requires HammerDB and is only available on x86_64.

## Benchmark types

| Benchmark | Type | Engine |
|-----------|------|--------|
| **TPC-C** | OLTP — order-entry workload, industry standard for transactional throughput | HammerDB or pgbench |
| **TPC-H** | Analytical — decision support queries, reporting workloads | HammerDB only |

Both TPC-C and TPC-H are governed by [tpc.org](https://tpc.org) — the results are defensible and comparable across vendors.

## Config file

```yaml
benchmark:
  type: tpc-c       # tpc-c or tpc-h
  scale: 100        # scale factor — 1 scale ~100MB
  duration: 30m     # 5m, 30m, 1h
  concurrency: 64   # virtual users

postgres:
  host: localhost
  port: 5432
  user: postgres
  password: ""
  database: pgmark
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--benchmark` | `tpc-c` | Benchmark type: `tpc-c` or `tpc-h` |
| `--engine` | `auto` | Engine: `auto`, `hammerdb`, or `pgbench` |
| `--scale` | `10` | Scale factor — 1 scale ≈ 100MB |
| `--duration` | `5m` | Duration e.g. `5m`, `30m`, `1h` |
| `--concurrency` | `16` | Number of virtual users |
| `--install-dir` | `~/.pgmark/hammerdb` | Where to install HammerDB on the remote server |
| `--pg-host` | `localhost` | PostgreSQL host |
| `--pg-port` | `5432` | PostgreSQL port |
| `--pg-user` | `postgres` | PostgreSQL user |
| `--pg-password` | | PostgreSQL password |
| `--pg-database` | `pgmark` | PostgreSQL database |
| `--ssh-host` | *(pg-host)* | SSH host — defaults to pg-host |
| `--ssh-port` | `22` | SSH port |
| `--ssh-user` | *(pg-user)* | SSH user — defaults to pg-user |
| `--ssh-password` | *(pg-password)* | SSH password — defaults to pg-password |

## How it works

pgmark connects to the target server via SSH and runs the benchmark engine there — close to the database, which is where it should be. HammerDB is downloaded and installed automatically on first run if not present. You never have to touch it directly.

- **x86_64 server** → HammerDB (TPC-C or TPC-H)
- **ARM64 server** → pgbench (TPC-B), or explicitly override with `--engine`

Every run produces:
- **Terminal** — live TPS output during the run
- **pgmark-report.json** — full results + config, machine readable
- **pgmark-report.html** — clean shareable report

## Roadmap

- [x] TPC-C via HammerDB
- [x] TPC-H via HammerDB
- [x] pgbench engine (TPC-B, ARM64 support)
- [x] Auto engine detection based on server architecture
- [x] Configurable HammerDB install location
- [x] JSON + HTML reporting
- [ ] AWS provisioning
- [ ] GCP provisioning
- [ ] Homebrew formula
- [ ] Real workload replay from `pg_stat_statements`
- [ ] p95/p99 latency from pgbench

## License

Apache 2.0
