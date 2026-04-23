package cmd

import (
	"fmt"
	"log"
	"time"

	"github.com/ahsanhadi/pgmark/internal/hammerdb"
	"github.com/ahsanhadi/pgmark/internal/report"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	benchmark   string
	scale       int
	duration    string
	concurrency int
	engine      string
	installDir  string
	pgHost      string
	pgPort      int
	pgUser      string
	pgPassword  string
	pgDatabase  string
	sshHost     string
	sshPort     int
	sshUser     string
	sshPassword string
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run a TPC-C or TPC-H benchmark against PostgreSQL",
	Example: `  pgmark run --benchmark tpc-c --scale 1000 --duration 30m --concurrency 64
  pgmark run --benchmark tpc-h --scale 100
  pgmark run --config pgmark.yaml`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// load from config file if flags not set
		if benchmark == "" {
			benchmark = viper.GetString("benchmark.type")
		}
		if scale == 0 {
			scale = viper.GetInt("benchmark.scale")
		}
		if duration == "" {
			duration = viper.GetString("benchmark.duration")
		}
		if concurrency == 0 {
			concurrency = viper.GetInt("benchmark.concurrency")
		}

		// defaults
		if benchmark == "" {
			benchmark = "tpc-c"
		}
		if scale == 0 {
			scale = 10
		}
		if duration == "" {
			duration = "5m"
		}
		if concurrency == 0 {
			concurrency = 16
		}

		// SSH defaults to same host/user as PostgreSQL if not specified
		if sshHost == "" {
			sshHost = pgHost
		}
		if sshUser == "" {
			sshUser = pgUser
		}
		if sshPassword == "" {
			sshPassword = pgPassword
		}
		if sshPort == 0 {
			sshPort = 22
		}

		cfg := hammerdb.Config{
			Benchmark:   benchmark,
			Scale:       scale,
			Duration:    duration,
			Concurrency: concurrency,
			Engine:      engine,
			InstallDir:  installDir,
			PGHost:      pgHost,
			PGPort:      pgPort,
			PGUser:      pgUser,
			PGPassword:  pgPassword,
			PGDatabase:  pgDatabase,
			SSHHost:     sshHost,
			SSHPort:     sshPort,
			SSHUser:     sshUser,
			SSHPassword: sshPassword,
		}

		fmt.Printf("\n pgmark — PostgreSQL Benchmark\n")
		fmt.Printf(" ─────────────────────────────────\n")
		fmt.Printf(" Benchmark  : %s\n", benchmark)
		fmt.Printf(" Engine     : %s\n", engine)
		fmt.Printf(" Scale      : %d\n", scale)
		fmt.Printf(" Concurrency: %d virtual users\n", concurrency)
		fmt.Printf(" Duration   : %s\n", duration)
		fmt.Printf(" Target     : %s:%d/%s\n\n", pgHost, pgPort, pgDatabase)

		// ensure hammerdb is installed
		fmt.Println("→ Checking HammerDB installation...")
		if err := hammerdb.EnsureInstalled(); err != nil {
			return fmt.Errorf("failed to install HammerDB: %w", err)
		}
		fmt.Println("✓ HammerDB ready")

		// run benchmark
		fmt.Printf("\n→ Running %s benchmark...\n\n", benchmark)
		startTime := time.Now()

		result, err := hammerdb.Run(cfg)
		if err != nil {
			log.Fatalf("Benchmark failed: %v", err)
		}

		result.Duration = time.Since(startTime).Round(time.Second)

		// print summary
		fmt.Printf("\n ─────────────────────────────────\n")
		fmt.Printf(" Results\n")
		fmt.Printf(" ─────────────────────────────────\n")
		fmt.Printf(" TPS (peak)      : %.0f\n", result.TPSPeak)
		fmt.Printf(" TPS (sustained) : %.0f\n", result.TPSSustained)
		fmt.Printf(" Latency p50     : %s\n", result.LatencyP50)
		fmt.Printf(" Latency p95     : %s\n", result.LatencyP95)
		fmt.Printf(" Latency p99     : %s\n", result.LatencyP99)
		fmt.Printf(" Duration        : %s\n\n", result.Duration)

		// generate reports
		fmt.Println("→ Generating reports...")
		if err := report.WriteJSON(result, cfg); err != nil {
			return fmt.Errorf("failed to write JSON report: %w", err)
		}
		if err := report.WriteHTML(result, cfg); err != nil {
			return fmt.Errorf("failed to write HTML report: %w", err)
		}

		fmt.Println("✓ Reports written: pgmark-report.json, pgmark-report.html")
		fmt.Println("\n Done.")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(runCmd)

	runCmd.Flags().StringVarP(&benchmark, "benchmark", "b", "", "benchmark type: tpc-c or tpc-h (default: tpc-c)")
	runCmd.Flags().StringVarP(&engine, "engine", "e", "auto", "benchmark engine: auto, hammerdb, pgbench (default: auto)")
	runCmd.Flags().StringVar(&installDir, "install-dir", "", "directory to install HammerDB on the remote server (default: ~/.pgmark/hammerdb)")
	runCmd.Flags().IntVarP(&scale, "scale", "s", 0, "scale factor — 1 scale = ~100MB (default: 10)")
	runCmd.Flags().StringVarP(&duration, "duration", "d", "", "benchmark duration e.g. 5m, 30m, 1h (default: 5m)")
	runCmd.Flags().IntVarP(&concurrency, "concurrency", "c", 0, "number of virtual users (default: 16)")
	runCmd.Flags().StringVar(&pgHost, "pg-host", "localhost", "PostgreSQL host")
	runCmd.Flags().IntVar(&pgPort, "pg-port", 5432, "PostgreSQL port")
	runCmd.Flags().StringVar(&pgUser, "pg-user", "postgres", "PostgreSQL user")
	runCmd.Flags().StringVar(&pgPassword, "pg-password", "", "PostgreSQL password")
	runCmd.Flags().StringVar(&pgDatabase, "pg-database", "pgmark", "PostgreSQL database")
	runCmd.Flags().StringVar(&sshHost, "ssh-host", "", "SSH host for running HammerDB (defaults to pg-host)")
	runCmd.Flags().IntVar(&sshPort, "ssh-port", 22, "SSH port (default: 22)")
	runCmd.Flags().StringVar(&sshUser, "ssh-user", "", "SSH user (defaults to pg-user)")
	runCmd.Flags().StringVar(&sshPassword, "ssh-password", "", "SSH password (defaults to pg-password)")
}
