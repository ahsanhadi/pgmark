# pgmark

> PostgreSQL benchmarking, the right way.

pgmark is a dead simple CLI tool for benchmarking PostgreSQL using industry-standard TPC-C and TPC-H workloads. It uses HammerDB under the hood — no manual setup, no stitching together scripts — just point it at a PostgreSQL instance and get results.

## Install

```bash
# coming soon — homebrew
brew install pgmark

# or build from source
git clone https://github.com/ahsanhadi/pgmark
cd pgmark
go build -o pgmark .
```

## Usage

```bash
# run TPC-C benchmark
pgmark run --benchmark tpc-c --scale 100 --duration 30m --concurrency 64

# run TPC-H benchmark
pgmark run --benchmark tpc-h --scale 100

# use a config file
pgmark run --config pgmark.yaml

# point at a specific PostgreSQL instance
pgmark run --benchmark tpc-c --pg-host mydb.example.com --pg-user postgres --pg-password secret
```

## Config file

```yaml
benchmark:
  type: tpc-c
  scale: 100
  duration: 30m
  concurrency: 64

postgres:
  host: localhost
  port: 5432
  user: postgres
  password: ""
  database: pgmark
```

## Benchmark types

| Benchmark | Type | Use case |
|-----------|------|----------|
| TPC-C | OLTP | Order-entry workload, industry standard for transactional throughput |
| TPC-H | Analytical | Decision support queries, reporting workloads |

Both are governed by [tpc.org](https://tpc.org) — the results are defensible and comparable across vendors.

## Output

Every run produces:
- **Terminal** — live TPS output during the run
- **pgmark-report.json** — full results + config, machine readable
- **pgmark-report.html** — clean shareable report

## How it works

pgmark wraps [HammerDB](https://hammerdb.com) for benchmark execution. HammerDB is downloaded and installed automatically on first run — you never have to touch it. pgmark handles provisioning, configuration, execution, and reporting.

## Roadmap

- [x] TPC-C via HammerDB
- [x] TPC-H via HammerDB
- [x] JSON + HTML reporting
- [ ] AWS provisioning
- [ ] GCP provisioning
- [ ] Homebrew formula
- [ ] Real workload replay from pg_stat_statements

## License

Apache 2.0
