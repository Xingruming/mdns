package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"mdns-scanner/pkg/scanner"
	"mdns-scanner/pkg/utils"

	"github.com/spf13/cobra"
)

var (
	ipRange   string
	portRange string
	threads   int
	timeout   int
)

var rootCmd = &cobra.Command{
	Use:   "mdns-scanner",
	Short: "A fast mDNS asset discovery scanner",
	Long:  `mDNS-Scanner is a CLI tool to discover assets on a network via mDNS protocols.`,
	Run: func(cmd *cobra.Command, args []string) {
		if ipRange == "" || portRange == "" {
			fmt.Println("Error: IP range and Port range must be provided.")
			cmd.Usage()
			os.Exit(1)
		}

		ips, err := utils.ParseIPRange(ipRange)
		if err != nil {
			fmt.Printf("Error parsing IP range: %v\n", err)
			os.Exit(1)
		}

		ports, err := utils.ParsePortRange(portRange)
		if err != nil {
			fmt.Printf("Error parsing Port range: %v\n", err)
			os.Exit(1)
		}

		s := scanner.NewScanner(ips, ports, threads, time.Duration(timeout)*time.Millisecond)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		s.Run(ctx)

		// Print results
		for _, asset := range s.Results {
			fmt.Print(asset.PrintFormat())
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVarP(&ipRange, "ip", "i", "", "Target IP range (e.g., 192.168.1.1, 192.168.1.0/24)")
	rootCmd.Flags().StringVarP(&portRange, "port", "p", "5353", "Target port range (e.g., 5353, 5000-6000)")
	rootCmd.Flags().IntVarP(&threads, "threads", "t", 100, "Number of concurrent threads")
	rootCmd.Flags().IntVar(&timeout, "timeout", 1000, "Timeout for each probe in milliseconds")
}
