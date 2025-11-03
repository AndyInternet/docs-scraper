package main

import (
	"net/url"
	"strings"
)

// URLScope manages URL filtering and validation
type URLScope struct {
	rootURL    *url.URL
	rootPath   string
	excludePattern string
}

// NewURLScope creates a new URL scope validator
func NewURLScope(rootURLStr, excludePattern string) (*URLScope, error) {
	rootURL, err := url.Parse(rootURLStr)
	if err != nil {
		return nil, err
	}

	// Ensure scheme is present
	if rootURL.Scheme == "" {
		rootURL.Scheme = "https"
	}

	// Normalize the path
	rootPath := rootURL.Path
	if !strings.HasSuffix(rootPath, "/") {
		rootPath += "/"
	}

	return &URLScope{
		rootURL:    rootURL,
		rootPath:   rootPath,
		excludePattern: excludePattern,
	}, nil
}

// IsInScope checks if a URL is within the crawl scope
func (s *URLScope) IsInScope(targetURL string) bool {
	parsed, err := url.Parse(targetURL)
	if err != nil {
		return false
	}

	// Handle relative URLs
	if parsed.Scheme == "" {
		parsed = s.rootURL.ResolveReference(parsed)
	}

	// Must be same scheme and host
	if parsed.Scheme != s.rootURL.Scheme || parsed.Host != s.rootURL.Host {
		return false
	}

	// Must be within root path
	targetPath := parsed.Path
	// Normalize both paths for comparison (remove trailing slash)
	normalizedTargetPath := strings.TrimSuffix(targetPath, "/")
	normalizedRootPath := strings.TrimSuffix(s.rootPath, "/")

	// Check if target is exactly the root or a subpath
	if normalizedTargetPath != normalizedRootPath && !strings.HasPrefix(targetPath, s.rootPath) {
		return false
	}

	// Check exclude pattern
	if s.excludePattern != "" && strings.Contains(targetPath, s.excludePattern) {
		return false
	}

	return true
}

// Normalize converts a URL to its canonical form
func (s *URLScope) Normalize(targetURL string) (string, error) {
	parsed, err := url.Parse(targetURL)
	if err != nil {
		return "", err
	}

	// Resolve relative URLs
	if parsed.Scheme == "" {
		parsed = s.rootURL.ResolveReference(parsed)
	}

	// Remove fragment
	parsed.Fragment = ""

	// Remove trailing slash for consistency (except root)
	path := parsed.Path
	if path != "/" && strings.HasSuffix(path, "/") {
		parsed.Path = strings.TrimSuffix(path, "/")
	}

	return parsed.String(), nil
}

// ToFilePath converts a URL to a local file path with flat structure
func (s *URLScope) ToFilePath(targetURL string) string {
	parsed, err := url.Parse(targetURL)
	if err != nil {
		return ""
	}

	// Get path relative to root
	relPath := strings.TrimPrefix(parsed.Path, strings.TrimSuffix(s.rootPath, "/"))

	// Clean up the path
	relPath = strings.TrimPrefix(relPath, "/")

	// Handle root/index case
	if relPath == "" {
		return "index.md"
	}

	// Replace path separators with double underscores for flat structure
	flatPath := strings.ReplaceAll(relPath, "/", "__")

	// Add .md extension if not present
	if !strings.HasSuffix(flatPath, ".md") {
		flatPath += ".md"
	}

	return flatPath
}

// GetRootURL returns the root URL
func (s *URLScope) GetRootURL() string {
	return s.rootURL.String()
}
