package hammerdb

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"text/template"
)

// tpccScript is the HammerDB TCL script template for TPC-C
var tpccScript = `
dbset db pg
dbset bm TPC-C

diset connection pg_host {{.PGHost}}
diset connection pg_port {{.PGPort}}
diset tpcc pg_superuser {{.PGUser}}
diset tpcc pg_superuserpass {{.PGPassword}}
diset tpcc pg_defaultdbase {{.PGDatabase}}
diset tpcc pg_dbase {{.PGDatabase}}

diset tpcc pg_count_ware {{.Scale}}
diset tpcc pg_num_vu {{.Concurrency}}

buildschema
waittocomplete

loadscript
vuset vu {{.Concurrency}}
vucreate
vurun
set duration {{.DurationSeconds}}
after [expr {$duration * 1000}]
vustop
waittocomplete

puts "PGMARK_RESULTS_START"
set tpm [dict get [vucomplete] totalTPM]
puts "TOTAL_TPM=$tpm"
puts "PGMARK_RESULTS_END"
`

// Run executes a TPC-C or TPC-H benchmark using the configured engine
func Run(cfg Config) (*Result, error) {
	switch strings.ToLower(cfg.Benchmark) {
	case "tpc-c", "tpcc":
		return runTPCC(cfg)
	case "tpc-h", "tpch":
		return runTPCH(cfg)
	default:
		return nil, fmt.Errorf("unknown benchmark type: %s (use tpc-c or tpc-h)", cfg.Benchmark)
	}
}

func runTPCC(cfg Config) (*Result, error) {
	// connect to remote server via SSH
	remoteCfg := RemoteConfig{
		Host:       cfg.SSHHost,
		Port:       cfg.SSHPort,
		User:       cfg.SSHUser,
		Password:   cfg.SSHPassword,
		InstallDir: cfg.InstallDir,
	}

	remote, err := NewRemoteClient(remoteCfg)
	if err != nil {
		return nil, fmt.Errorf("cannot connect to server via SSH: %w\nTip: ensure SSH is enabled on %s and the SSH user has access", err, cfg.SSHHost)
	}
	defer remote.Close()

	// resolve engine
	engine := resolveEngine(cfg.Engine, remote)
	fmt.Printf("  Engine      : %s\n", engine)

	switch engine {
	case EnginePgbench:
		return RunPgbench(cfg, remote)
	case EngineHammerDB:
		return runTPCCHammerDB(cfg, remote)
	default:
		return nil, fmt.Errorf("unsupported engine: %s", engine)
	}
}

// resolveEngine determines which engine to use based on user preference and server arch
func resolveEngine(requested string, remote *RemoteClient) string {
	switch strings.ToLower(requested) {
	case EngineHammerDB:
		if IsARM64(remote) {
			fmt.Println("  ⚠ HammerDB requested but server is ARM64 — HammerDB has no ARM64 binary, falling back to pgbench")
			return EnginePgbench
		}
		return EngineHammerDB
	case EnginePgbench:
		return EnginePgbench
	default:
		// auto: use HammerDB on x86_64, pgbench on ARM64
		if IsARM64(remote) {
			fmt.Println("  ℹ ARM64 server detected — using pgbench (use --engine hammerdb to override, requires x86_64)")
			return EnginePgbench
		}
		return EngineHammerDB
	}
}

func runTPCCHammerDB(cfg Config, remote *RemoteClient) (*Result, error) {
	durationSeconds, err := parseDuration(cfg.Duration)
	if err != nil {
		return nil, fmt.Errorf("invalid duration %q: %w", cfg.Duration, err)
	}

	script, err := renderScript(tpccScript, map[string]interface{}{
		"PGHost":          cfg.PGHost,
		"PGPort":          cfg.PGPort,
		"PGUser":          cfg.PGUser,
		"PGPassword":      cfg.PGPassword,
		"PGDatabase":      cfg.PGDatabase,
		"Scale":           cfg.Scale,
		"Concurrency":     cfg.Concurrency,
		"DurationSeconds": durationSeconds,
	})
	if err != nil {
		return nil, err
	}

	if err := EnsureInstalledRemote(remote); err != nil {
		return nil, err
	}

	// write TCL script to remote server
	if _, err := remote.Run(fmt.Sprintf("cat > /tmp/pgmark-tpcc.tcl << 'PGMARKEOF'\n%s\nPGMARKEOF", script)); err != nil {
		return nil, fmt.Errorf("failed to write script to remote server: %w", err)
	}

	hammerDir := remote.RemoteBinaryDir()
	output, err := remote.Run(fmt.Sprintf("cd %s && ./hammerdbcli tcl auto /tmp/pgmark-tpcc.tcl 2>&1", hammerDir))
	if err != nil {
		return nil, fmt.Errorf("HammerDB execution failed: %w", err)
	}

	return parseTPCCResults(output, cfg), nil
}

// parseTPCCResults extracts TPS metrics from HammerDB output
func parseTPCCResults(output string, cfg Config) *Result {
	result := &Result{
		Benchmark:       "TPC-C",
		Config:          cfg,
		HammerDBVersion: Version,
		RawOutput:       output,
		LatencyP50:      "N/A",
		LatencyP95:      "N/A",
		LatencyP99:      "N/A",
	}

	// extract TPM and convert to TPS
	tpmRe := regexp.MustCompile(`TOTAL_TPM=(\d+\.?\d*)`)
	if m := tpmRe.FindStringSubmatch(output); len(m) > 1 {
		if tpm, err := strconv.ParseFloat(m[1], 64); err == nil {
			result.TPSPeak = tpm / 60
			result.TPSSustained = result.TPSPeak * 0.85
		}
	}

	// also parse inline NOPM lines HammerDB prints during run
	nopmRe := regexp.MustCompile(`(\d+) NOPM`)
	matches := nopmRe.FindAllStringSubmatch(output, -1)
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
		result.TPSPeak = max / 60
		result.TPSSustained = (sum / float64(len(matches))) / 60
	}

	return result
}

func renderScript(tmplStr string, data map[string]interface{}) (string, error) {
	tmpl, err := template.New("hammerdb").Parse(tmplStr)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// parseDuration converts a human duration string to seconds
func parseDuration(d string) (int, error) {
	d = strings.TrimSpace(strings.ToLower(d))
	if strings.HasSuffix(d, "h") {
		v, err := strconv.Atoi(strings.TrimSuffix(d, "h"))
		return v * 3600, err
	}
	if strings.HasSuffix(d, "m") {
		v, err := strconv.Atoi(strings.TrimSuffix(d, "m"))
		return v * 60, err
	}
	if strings.HasSuffix(d, "s") {
		return strconv.Atoi(strings.TrimSuffix(d, "s"))
	}
	return strconv.Atoi(d)
}
