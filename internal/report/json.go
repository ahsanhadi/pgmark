package report

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/ahsanhadi/pgmark/internal/hammerdb"
)

type JSONReport struct {
	GeneratedAt     string             `json:"generated_at"`
	PGMarkVersion   string             `json:"pgmark_version"`
	HammerDBVersion string             `json:"hammerdb_version"`
	Benchmark       string             `json:"benchmark"`
	Config          hammerdb.Config    `json:"config"`
	Results         JSONResults        `json:"results"`
}

type JSONResults struct {
	TPSPeak      float64 `json:"tps_peak"`
	TPSSustained float64 `json:"tps_sustained"`
	LatencyP50   string  `json:"latency_p50"`
	LatencyP95   string  `json:"latency_p95"`
	LatencyP99   string  `json:"latency_p99"`
	DurationSecs float64 `json:"duration_seconds"`
}

// WriteJSON writes benchmark results to a JSON report file
func WriteJSON(result *hammerdb.Result, cfg hammerdb.Config) error {
	report := JSONReport{
		GeneratedAt:     time.Now().UTC().Format(time.RFC3339),
		PGMarkVersion:   "0.1.0",
		HammerDBVersion: result.HammerDBVersion,
		Benchmark:       result.Benchmark,
		Config:          cfg,
		Results: JSONResults{
			TPSPeak:      result.TPSPeak,
			TPSSustained: result.TPSSustained,
			LatencyP50:   result.LatencyP50,
			LatencyP95:   result.LatencyP95,
			LatencyP99:   result.LatencyP99,
		},
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile("pgmark-report.json", data, 0644); err != nil {
		return err
	}

	fmt.Println("  → pgmark-report.json")
	return nil
}
