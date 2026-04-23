package hammerdb

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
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

	scriptFile, err := os.CreateTemp("", "pgmark-tpch-*.tcl")
	if err != nil {
		return nil, err
	}
	defer os.Remove(scriptFile.Name())

	if _, err := scriptFile.WriteString(script); err != nil {
		return nil, err
	}
	scriptFile.Close()

	output, err := runHammerDBTPCH(scriptFile.Name())
	if err != nil {
		return nil, fmt.Errorf("HammerDB TPC-H execution failed: %w", err)
	}

	result := parseTPCHResults(output, cfg)
	return result, nil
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

	// extract query execution time if present
	qphRe := regexp.MustCompile(`QphH@Size=(\d+\.?\d*)`)
	if m := qphRe.FindStringSubmatch(output); len(m) > 1 {
		if qph, err := strconv.ParseFloat(m[1], 64); err == nil {
			result.TPSPeak = qph
			result.TPSSustained = qph
		}
	}

	return result
}

func runHammerDBTPCH(scriptPath string) (string, error) {
	binary := BinaryPath()
	cmd := exec.Command(binary, "auto", scriptPath)

	var out bytes.Buffer
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", err
	}

	return out.String(), nil
}

