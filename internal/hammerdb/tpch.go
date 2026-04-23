package hammerdb

import (
	"fmt"
	"regexp"
	"strconv"
)

// tpchScript is the HammerDB TCL script template for TPC-H
var tpchScript = `
dbset db pg
dbset bm TPC-H

diset connection pg_host {{.PGHost}}
diset connection pg_port {{.PGPort}}
diset tpch pg_superuser {{.PGUser}}
diset tpch pg_superuserpass {{.PGPassword}}
diset tpch pg_defaultdbase {{.PGDatabase}}
diset tpch pg_dbase {{.PGDatabase}}

diset tpch pg_scale_fact {{.Scale}}
diset tpch pg_num_tpch_threads {{.Concurrency}}

buildschema
waittocomplete

loadscript
vuset vu {{.Concurrency}}
vucreate
vurun
waittocomplete

puts "PGMARK_RESULTS_START"
puts "TPCH_COMPLETE=1"
puts "PGMARK_RESULTS_END"
`

func runTPCH(cfg Config) (*Result, error) {
	remoteCfg := RemoteConfig{
		Host:       cfg.SSHHost,
		Port:       cfg.SSHPort,
		User:       cfg.SSHUser,
		Password:   cfg.SSHPassword,
		InstallDir: cfg.InstallDir,
	}

	remote, err := NewRemoteClient(remoteCfg)
	if err != nil {
		return nil, fmt.Errorf("cannot connect to server via SSH: %w", err)
	}
	defer remote.Close()

	engine := resolveEngine(cfg.Engine, remote)
	fmt.Printf("  Engine      : %s\n", engine)

	switch engine {
	case EnginePgbench:
		// pgbench does not support TPC-H — inform user
		return nil, fmt.Errorf("pgbench does not support TPC-H\nTPC-H requires HammerDB (x86_64 server) — use --engine hammerdb or run on an x86_64 server")
	case EngineHammerDB:
		return runTPCHHammerDB(cfg, remote)
	default:
		return nil, fmt.Errorf("unsupported engine: %s", engine)
	}
}

func runTPCHHammerDB(cfg Config, remote *RemoteClient) (*Result, error) {
	script, err := renderScript(tpchScript, map[string]interface{}{
		"PGHost":      cfg.PGHost,
		"PGPort":      cfg.PGPort,
		"PGUser":      cfg.PGUser,
		"PGPassword":  cfg.PGPassword,
		"PGDatabase":  cfg.PGDatabase,
		"Scale":       cfg.Scale,
		"Concurrency": cfg.Concurrency,
	})
	if err != nil {
		return nil, err
	}

	if err := EnsureInstalledRemote(remote); err != nil {
		return nil, err
	}

	if _, err := remote.Run(fmt.Sprintf("cat > /tmp/pgmark-tpch.tcl << 'PGMARKEOF'\n%s\nPGMARKEOF", script)); err != nil {
		return nil, fmt.Errorf("failed to write script to remote server: %w", err)
	}

	hammerDir := remote.RemoteBinaryDir()
	output, err := remote.Run(fmt.Sprintf("cd %s && ./hammerdbcli tcl auto /tmp/pgmark-tpch.tcl 2>&1", hammerDir))
	if err != nil {
		return nil, fmt.Errorf("HammerDB TPC-H execution failed: %w", err)
	}

	return parseTPCHResults(output, cfg), nil
}

func parseTPCHResults(output string, cfg Config) *Result {
	result := &Result{
		Benchmark:       "TPC-H",
		Config:          cfg,
		HammerDBVersion: Version,
		RawOutput:       output,
		LatencyP50:      "N/A",
		LatencyP95:      "N/A",
		LatencyP99:      "N/A",
	}

	qphRe := regexp.MustCompile(`QphH@Size=(\d+\.?\d*)`)
	if m := qphRe.FindStringSubmatch(output); len(m) > 1 {
		if qph, err := strconv.ParseFloat(m[1], 64); err == nil {
			result.TPSPeak = qph
			result.TPSSustained = qph
		}
	}

	return result
}

