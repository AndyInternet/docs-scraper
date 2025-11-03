package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"
)

type Config struct {
	URL       string
	Output    string
	Delay     time.Duration
	UserAgent string
	Verbose   bool
	DryRun    bool
	Force     bool
	MaxDepth  int
	Exclude   string
}

func main() {
	config := Config{}

	flag.StringVar(&config.URL, "url", "", "Root URL to crawl (required)")
	flag.StringVar(&config.Output, "output", "./output", "Output directory for markdown files")
	flag.DurationVar(&config.Delay, "delay", 500*time.Millisecond, "Delay between requests")
	flag.StringVar(&config.UserAgent, "user-agent", "DocCrawler/1.0", "User agent string")
	flag.BoolVar(&config.Verbose, "verbose", false, "Enable verbose logging")
	flag.BoolVar(&config.DryRun, "dry-run", false, "List URLs without downloading")
	flag.BoolVar(&config.Force, "force", false, "Force overwrite existing files")
	flag.IntVar(&config.MaxDepth, "max-depth", -1, "Maximum crawl depth (-1 for unlimited)")
	flag.StringVar(&config.Exclude, "exclude", "", "Pattern to exclude from crawling")

	flag.Parse()

	if config.URL == "" {
		fmt.Fprintln(os.Stderr, "Error: --url is required")
		flag.Usage()
		os.Exit(1)
	}

	crawler, err := NewCrawler(config)
	if err != nil {
		log.Fatalf("Failed to create crawler: %v", err)
	}

	if err := crawler.Run(); err != nil {
		log.Fatalf("Crawl failed: %v", err)
	}
}
