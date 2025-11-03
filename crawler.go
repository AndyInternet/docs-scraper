package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// Page represents a discovered page
type Page struct {
	URL   string
	Depth int
}

// Crawler manages the crawling process
type Crawler struct {
	config     Config
	scope      *URLScope
	client     *http.Client
	browser    *Browser
	discovered map[string]bool
	toProcess  []Page
	stats      CrawlStats
	converter  *MarkdownConverter
	storage    *Storage
}

// CrawlStats tracks crawl statistics
type CrawlStats struct {
	Discovered int
	Processed  int
	Succeeded  int
	Failed     int
	Updated    int
	Unchanged  int
	Errors     []string
}

// NewCrawler creates a new crawler instance
func NewCrawler(config Config) (*Crawler, error) {
	scope, err := NewURLScope(config.URL, config.Exclude)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// Allow redirects but validate they're in scope
			if !scope.IsInScope(req.URL.String()) {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}

	converter := NewMarkdownConverter()
	storage, err := NewStorage(config.Output, config.Force)
	if err != nil {
		return nil, fmt.Errorf("failed to create storage: %w", err)
	}

	// Initialize headless browser
	browser, err := NewBrowser(config.Verbose)
	if err != nil {
		return nil, fmt.Errorf("failed to create browser: %w", err)
	}

	return &Crawler{
		config:     config,
		scope:      scope,
		client:     client,
		browser:    browser,
		discovered: make(map[string]bool),
		toProcess:  []Page{},
		stats:      CrawlStats{Errors: []string{}},
		converter:  converter,
		storage:    storage,
	}, nil
}

// Run executes the crawl
func (c *Crawler) Run() error {
	fmt.Printf("Starting crawl of %s\n", c.config.URL)

	// Ensure browser cleanup
	defer c.browser.Close()

	// Start with root URL
	rootURL := c.scope.GetRootURL()
	c.addPage(rootURL, 0)

	if c.config.Verbose {
		fmt.Println("Discovering pages...")
	}

	// Process all pages
	for len(c.toProcess) > 0 {
		page := c.toProcess[0]
		c.toProcess = c.toProcess[1:]

		if err := c.processPage(page); err != nil {
			c.stats.Failed++
			errMsg := fmt.Sprintf("%s: %v", page.URL, err)
			c.stats.Errors = append(c.stats.Errors, errMsg)
			if c.config.Verbose {
				log.Printf("Error: %s", errMsg)
			}
		} else {
			c.stats.Succeeded++
		}

		c.stats.Processed++

		// Progress indicator
		fmt.Printf("\rProcessing [%d/%d]: %s", c.stats.Processed, c.stats.Discovered, page.URL)

		// Delay between requests
		if len(c.toProcess) > 0 {
			time.Sleep(c.config.Delay)
		}
	}

	fmt.Println() // New line after progress

	// Print summary
	c.printSummary()

	return nil
}

// addPage adds a page to the processing queue
func (c *Crawler) addPage(pageURL string, depth int) {
	// Normalize URL
	normalized, err := c.scope.Normalize(pageURL)
	if err != nil {
		if c.config.Verbose {
			log.Printf("Failed to normalize URL %s: %v", pageURL, err)
		}
		return
	}

	// Check if already discovered
	if c.discovered[normalized] {
		return
	}

	// Check if in scope
	if !c.scope.IsInScope(normalized) {
		if c.config.Verbose {
			log.Printf("URL out of scope: %s", normalized)
		}
		return
	}

	// Check max depth
	if c.config.MaxDepth >= 0 && depth > c.config.MaxDepth {
		return
	}

	if c.config.Verbose {
		log.Printf("Added to queue: %s", normalized)
	}

	c.discovered[normalized] = true
	c.toProcess = append(c.toProcess, Page{URL: normalized, Depth: depth})
	c.stats.Discovered++
}

// processPage downloads and processes a single page
func (c *Crawler) processPage(page Page) error {
	if c.config.DryRun {
		fmt.Printf("\n[Dry run] Would process: %s\n", page.URL)
		return nil
	}

	// Fetch the page
	html, err := c.fetchPage(page.URL)
	if err != nil {
		return err
	}

	// Debug: Save HTML if verbose
	if c.config.Verbose {
		log.Printf("Fetched HTML length: %d bytes", len(html))
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Extract links and add to queue
	c.extractLinks(doc, page)

	// Convert to markdown
	markdown, err := c.converter.Convert(html, page.URL, c.scope)
	if err != nil {
		return fmt.Errorf("failed to convert to markdown: %w", err)
	}

	// Save to file
	changed, err := c.storage.Save(page.URL, markdown, c.scope)
	if err != nil {
		return fmt.Errorf("failed to save file: %w", err)
	}

	if changed {
		c.stats.Updated++
	} else {
		c.stats.Unchanged++
	}

	return nil
}

// fetchPage fetches a page via headless browser
func (c *Crawler) fetchPage(pageURL string) (string, error) {
	// Use headless browser to render JavaScript
	html, err := c.browser.FetchPage(pageURL, c.config.UserAgent)
	if err != nil {
		return "", err
	}

	return html, nil
}

// extractLinks finds and queues all links on the page
func (c *Crawler) extractLinks(doc *goquery.Document, page Page) {
	linkCount := 0
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists {
			return
		}

		linkCount++

		// Skip anchors and javascript links
		if strings.HasPrefix(href, "#") || strings.HasPrefix(href, "javascript:") {
			return
		}

		// Parse and resolve relative URLs
		parsed, err := url.Parse(href)
		if err != nil {
			return
		}

		base, err := url.Parse(page.URL)
		if err != nil {
			return
		}

		resolved := base.ResolveReference(parsed)
		c.addPage(resolved.String(), page.Depth+1)
	})

	if c.config.Verbose {
		log.Printf("Found %d links on %s", linkCount, page.URL)
	}
}

// printSummary prints crawl statistics
func (c *Crawler) printSummary() {
	fmt.Println("\nCrawl complete:")
	fmt.Printf("- %d pages discovered\n", c.stats.Discovered)
	fmt.Printf("- %d pages successfully processed\n", c.stats.Succeeded)
	fmt.Printf("- %d pages failed\n", c.stats.Failed)
	fmt.Printf("- %d pages updated, %d unchanged\n", c.stats.Updated, c.stats.Unchanged)

	if len(c.stats.Errors) > 0 {
		fmt.Printf("\nErrors encountered:\n")
		for _, err := range c.stats.Errors {
			fmt.Printf("  - %s\n", err)
		}
	}
}
