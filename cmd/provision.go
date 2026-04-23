package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	cloudProvider string
	instanceType  string
	region        string
)

var provisionCmd = &cobra.Command{
	Use:   "provision",
	Short: "Provision cloud infrastructure for benchmarking",
	Example: `  pgmark provision --cloud aws --instance r6g.2xlarge
  pgmark provision --cloud gcp --instance n2-highmem-8`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("\n pgmark — Cloud Provisioning\n")
		fmt.Printf(" ─────────────────────────────────\n")
		fmt.Printf(" Cloud    : %s\n", cloudProvider)
		fmt.Printf(" Instance : %s\n", instanceType)
		fmt.Printf(" Region   : %s\n\n", region)

		// placeholder — cloud provisioning coming in phase 4
		fmt.Println("→ Cloud provisioning coming in v1.1 — stay tuned.")
		fmt.Println("  For now, point pgmark run at any existing PostgreSQL instance.")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(provisionCmd)

	provisionCmd.Flags().StringVar(&cloudProvider, "cloud", "aws", "cloud provider: aws or gcp")
	provisionCmd.Flags().StringVar(&instanceType, "instance", "r6g.2xlarge", "instance type")
	provisionCmd.Flags().StringVar(&region, "region", "us-east-1", "cloud region")
}
