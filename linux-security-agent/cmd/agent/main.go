package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/udayjit065/linux-security-agent/internal/collector"
	"github.com/udayjit065/linux-security-agent/internal/sender"
)

type AgentConfig struct {
	APIEndpoint string
	APIKey      string
	Hostname    string
	Interval    int // seconds
	DryRun      bool
}

func main() {
	var (
		endpoint = flag.String("endpoint", "", "AWS API Gateway endpoint URL")
		apiKey   = flag.String("key", "", "API key for authentication")
		interval = flag.Int("interval", 300, "Collection interval in seconds (default 5 minutes)")
		dryRun   = flag.Bool("dry-run", false, "Print data without sending to AWS")
	)
	flag.Parse()

	hostname, err := os.Hostname()
	if err != nil {
		log.Fatalf("Failed to get hostname: %v", err)
	}

	config := AgentConfig{
		APIEndpoint: *endpoint,
		APIKey:      *apiKey,
		Hostname:    hostname,
		Interval:    *interval,
		DryRun:      *dryRun,
	}

	if !config.DryRun && config.APIEndpoint == "" {
		log.Fatalf("API endpoint required (use --dry-run to test locally)")
	}

	log.Printf("Starting Linux Security Agent on %s", hostname)

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)

	// Initial run
	runCollection(config)

	// Periodic collection
	ticker := time.NewTicker(time.Duration(config.Interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			runCollection(config)
		case <-sigChan:
			log.Println("Shutting down agent")
			os.Exit(0)
		}
	}
}

func runCollection(config AgentConfig) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Collect system information
	sysInfo, err := collector.GetSystemInfo(ctx)
	if err != nil {
		log.Printf("Error collecting system info: %v", err)
		return
	}

	// Collect installed packages
	packages, err := collector.GetInstalledPackages(ctx)
	if err != nil {
		log.Printf("Error collecting packages: %v", err)
		return
	}

	// Run CIS security checks
	cisChecks, err := collector.RunCISChecks(ctx)
	if err != nil {
		log.Printf("Error running CIS checks: %v", err)
		return
	}

	// Build the report
	report := map[string]interface{}{
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"hostname":   config.Hostname,
		"system":     sysInfo,
		"packages":   packages,
		"cis_checks": cisChecks,
	}

	if config.DryRun {
		// Print to stdout for debugging
		data, _ := json.MarshalIndent(report, "", "  ")
		fmt.Println(string(data))
		return
	}

	// Send to AWS
	if err := sender.SendReport(ctx, config.APIEndpoint, config.APIKey, report); err != nil {
		log.Printf("Error sending report: %v", err)
	} else {
		log.Printf("Successfully sent report with %d packages and %d CIS checks",
			len(packages), len(cisChecks))
	}
}
