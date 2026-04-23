package hammerdb

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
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

// Run executes a TPC-C benchmark via HammerDB CLI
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
	durationSeconds, err := parseDuration(cfg.Duration)
	if err != nil {
		return nil, fmt.Errorf("invalid duration %q: %w", cfg.Duration, err)
	}

	// generate TCL script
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

	// write script to temp file
	scriptFile, err := os.CreateTemp("", "pgmark-tpcc-*.tcl")
	if err != nil {
		return nil, err
	}
	defer os.Remove(scriptFile.Name())

	if _, err := scriptFile.WriteString(script); err != nil {
		return nil, err
	}
	scriptFile.Close()

	// execute via HammerDB CLI
	output, err := runHammerDB(scriptFile.Name())
	if err != nil {
		return nil, fmt.Errorf("HammerDB execution failed: %w", err)
	}

	result := parseTPCCResults(output, cfg)
	return result, nil
}

// parseTPCCResults extracts TPS metrics from HammerDB output
func parseTPCCResults(output string, cfg Config) *Result {
	result := &Result{
		Benchmark:       "TPC-C",
		Config:          cfg,
		HammerDBVersion: Version,
		RawOutput:       output,
		// defaults if parsing fails
		LatencyP50: "N/A",
		LatencyP95: "N/A",
		LatencyP99: "N/A",
	}

	// extract TPM and convert to TPS
	tpmRe := regexp.MustCompile(`TOTAL_TPM=(\d+\.?\d*)`)
	if m := tpmRe.FindStringSubmatch(output); len(m) > 1 {
		if tpm, err := strconv.ParseFloat(m[1], 64); err == nil {
			result.TPSPeak = tpm / 60
			result.TPSSustained = result.TPSPeak * 0.85 // conservative sustained estimate
		}
	}

	// also try to parse inline NOPM/TPM lines HammerDB prints during run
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

func runHammerDB(scriptPath string) (string, error) {
	binary := BinaryPath()
	cmd := exec.Command(binary, "auto", scriptPath)

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	// stream output to terminal in real time too
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w\nstderr: %s", err, stderr.String())
	}

	return out.String(), nil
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
