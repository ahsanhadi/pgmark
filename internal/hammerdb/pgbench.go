package hammerdb

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const pgbenchBin = "/usr/pgsql-16/bin/pgbench"

// RunPgbench runs a TPC-B style benchmark via pgbench on the remote server.
// Used as fallback on ARM64 where HammerDB has no native binary.
func RunPgbench(cfg Config, remote *RemoteClient) (*Result, error) {
	durationSeconds, err := parseDuration(cfg.Duration)
	if err != nil {
		return nil, err
	}

	db := cfg.PGDatabase
	host := cfg.PGHost
	port := cfg.PGPort
	user := cfg.PGUser

	// initialise schema
	fmt.Println("  → Initialising pgbench schema...")
	initCmd := fmt.Sprintf(
		"PGPASSWORD='%s' %s -h %s -p %d -U %s -i -s %d %s 2>&1",
		cfg.PGPassword, pgbenchBin, host, port, user, cfg.Scale, db,
	)
	if out, err := remote.Run(initCmd); err != nil {
		return nil, fmt.Errorf("pgbench init failed: %w\n%s", err, out)
	}
	fmt.Println("  ✓ Schema ready")

	// run benchmark
	fmt.Printf("  → Running pgbench (%d clients, %ds)...\n", cfg.Concurrency, durationSeconds)
	runCmd := fmt.Sprintf(
		"PGPASSWORD='%s' %s -h %s -p %d -U %s -c %d -j %d -T %d -P 10 --no-vacuum %s 2>&1",
		cfg.PGPassword, pgbenchBin, host, port, user,
		cfg.Concurrency, cfg.Concurrency, durationSeconds, db,
	)
	output, err := remote.Run(runCmd)
	if err != nil {
		return nil, fmt.Errorf("pgbench run failed: %w\noutput: %s", err, output)
	}

	fmt.Println(output)
	return parsePgbenchResults(output, cfg), nil
}

// parsePgbenchResults extracts TPS and latency from pgbench output
func parsePgbenchResults(output string, cfg Config) *Result {
	result := &Result{
		Benchmark:       "TPC-B (pgbench)",
		Config:          cfg,
		HammerDBVersion: "pgbench/" + pgbenchVersion(output),
		RawOutput:       output,
		LatencyP50:      "N/A",
		LatencyP95:      "N/A",
		LatencyP99:      "N/A",
	}

	// tps = 1234.56 (without initial connection time)
	tpsRe := regexp.MustCompile(`tps\s*=\s*([\d.]+)\s*\(without`)
	if m := tpsRe.FindStringSubmatch(output); len(m) > 1 {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil {
			result.TPSPeak = v
			result.TPSSustained = v
		}
	}

	// latency average = 12.345 ms
	latRe := regexp.MustCompile(`latency average\s*=\s*([\d.]+)\s*ms`)
	if m := latRe.FindStringSubmatch(output); len(m) > 1 {
		result.LatencyP50 = m[1] + "ms"
	}

	// initial connection time = 12.345 ms — grab all progress TPS for peak
	progressRe := regexp.MustCompile(`progress:.*tps\s*=\s*([\d.]+)`)
	matches := progressRe.FindAllStringSubmatch(output, -1)
	if len(matches) > 0 {
		var max float64
		var sum float64
		for _, m := range matches {
			if v, err := strconv.ParseFloat(m[1], 64); err == nil {
				sum += v
				if v > max {
					max = v
				}
			}
		}
		result.TPSPeak = max
		result.TPSSustained = sum / float64(len(matches))
	}

	return result
}

func pgbenchVersion(output string) string {
	re := regexp.MustCompile(`pgbench \(PostgreSQL\) ([\d.]+)`)
	if m := re.FindStringSubmatch(output); len(m) > 1 {
		return m[1]
	}
	return "unknown"
}

// IsARM64 returns true if the remote server is aarch64
func IsARM64(r *RemoteClient) bool {
	out, err := r.Run("uname -m")
	if err != nil {
		return false
	}
	arch := strings.TrimSpace(out)
	return arch == "aarch64" || arch == "arm64"
}
