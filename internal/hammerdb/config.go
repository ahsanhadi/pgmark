package hammerdb

import "time"

// Config holds all benchmark configuration
type Config struct {
	Benchmark   string
	Scale       int
	Duration    string
	Concurrency int
	PGHost      string
	PGPort      int
	PGUser      string
	PGPassword  string
	PGDatabase  string
}

// Result holds benchmark results
type Result struct {
	Benchmark    string
	TPSPeak      float64
	TPSSustained float64
	LatencyP50   string
	LatencyP95   string
	LatencyP99   string
	Duration     time.Duration
	Config       Config
	HammerDBVersion string
	RawOutput    string
}
