package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "pgmark",
	Short: "PostgreSQL benchmarking, the right way",
	Long: `
pgmark — dead simple PostgreSQL benchmarking.

Runs industry-standard TPC-C and TPC-H benchmarks against PostgreSQL
using HammerDB under the hood. Provisions cloud infrastructure, runs
the benchmark, and produces a clean shareable report.

  pgmark run --benchmark tpc-c --scale 1000 --duration 30m --concurrency 64
  pgmark run --config pgmark.yaml
  pgmark provision --cloud aws --instance r6g.2xlarge
`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: pgmark.yaml)")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName("pgmark")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
		viper.AddConfigPath("$HOME/.pgmark")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Println("Using config file:", viper.ConfigFileUsed())
	}
}
