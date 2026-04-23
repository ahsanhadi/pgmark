package hammerdb

import "time"

// Engine constants
const (
	EngineAuto     = "auto"
	EngineHammerDB = "hammerdb"
	EnginePgbench  = "pgbench"
)

// Config holds all benchmark configuration
type Config struct {
	Benchmark   string
	Scale       int
	Duration    string
	Concurrency int
	// Engine selection: auto, hammerdb, pgbench
	Engine string
	// Where to install HammerDB on the remote server
	InstallDir string
	// PostgreSQL connection
	PGHost     string
	PGPort     int
	PGUser     string
	PGPassword string
	PGDatabase string
	// SSH connection to the server running the benchmark engine
	SSHHost     string
	SSHPort     int
	SSHUser     string
	SSHPassword string
}

// Result holds benchmark results
type Result struct {
	Benchmark       string
	TPSPeak         float64
	TPSSustained    float64
	LatencyP50      string
	LatencyP95      string
	LatencyP99      string
	Duration        time.Duration
	Config          Config
	HammerDBVersion string
	RawOutput       string
}
