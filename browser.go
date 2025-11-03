package main

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
)

// Browser manages the headless browser instance
type Browser struct {
	ctx    context.Context
	cancel context.CancelFunc
}

// NewBrowser creates a new headless browser instance
func NewBrowser(verbose bool) (*Browser, error) {
	// Set up browser options
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-web-security", true),
		chromedp.Flag("disable-features", "IsolateOrigins,site-per-process"),
	)

	allocCtx, _ := chromedp.NewExecAllocator(context.Background(), opts...)

	// Create browser context with error suppression
	var ctx context.Context
	if verbose {
		ctx, _ = chromedp.NewContext(allocCtx, chromedp.WithLogf(func(format string, args ...interface{}) {
			fmt.Printf(format, args...)
		}))
	} else {
		// Suppress all chromedp logs including errors
		ctx, _ = chromedp.NewContext(allocCtx, chromedp.WithLogf(func(format string, args ...interface{}) {
			// Do nothing - suppress all logs
		}))
	}

	// Test browser initialization
	if err := chromedp.Run(ctx); err != nil {
		return nil, fmt.Errorf("failed to initialize browser: %w", err)
	}

	return &Browser{
		ctx:    ctx,
		cancel: func() { chromedp.Cancel(ctx) },
	}, nil
}

// FetchPage fetches a page using the headless browser and waits for JS to render
func (b *Browser) FetchPage(url string, userAgent string) (string, error) {
	var html string

	// Create a timeout context for this specific page fetch
	ctx, cancel := context.WithTimeout(b.ctx, 30*time.Second)
	defer cancel()

	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		// Wait for body to be present
		chromedp.WaitReady("body", chromedp.ByQuery),
		// Give React/JS additional time to hydrate and render
		chromedp.Sleep(3*time.Second),
		chromedp.OuterHTML("html", &html),
	)

	if err != nil {
		return "", fmt.Errorf("failed to fetch page: %w", err)
	}

	return html, nil
}

// Close closes the browser instance
func (b *Browser) Close() {
	if b.cancel != nil {
		b.cancel()
	}
}
