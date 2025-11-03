package main

import (
	"fmt"
	"net/url"
	"strings"

	md "github.com/JohannesKaufmann/html-to-markdown"
	"github.com/PuerkitoBio/goquery"
)

// MarkdownConverter handles HTML to Markdown conversion
type MarkdownConverter struct {
	converter *md.Converter
}

// NewMarkdownConverter creates a new markdown converter
func NewMarkdownConverter() *MarkdownConverter {
	converter := md.NewConverter("", true, nil)

	// Add custom rules for better markdown
	converter.AddRules(
		md.Rule{
			Filter: []string{"nav", "header", "footer", "aside"},
			Replacement: func(content string, selec *goquery.Selection, options *md.Options) *string {
				// Remove navigation, headers, footers
				empty := ""
				return &empty
			},
		},
		md.Rule{
			Filter: []string{"script", "style"},
			Replacement: func(content string, selec *goquery.Selection, options *md.Options) *string {
				// Remove scripts and styles
				empty := ""
				return &empty
			},
		},
	)

	return &MarkdownConverter{
		converter: converter,
	}
}

// Convert converts HTML to markdown with link rewriting
func (c *MarkdownConverter) Convert(html, pageURL string, scope *URLScope) (string, error) {
	// Parse HTML to extract main content
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Try to find main content area
	mainContent := c.extractMainContent(doc)

	// Rewrite links before conversion
	c.rewriteLinks(mainContent, pageURL, scope)

	// Convert to markdown
	markdown, err := c.converter.ConvertString(mainContent.Text())
	if err != nil {
		// If conversion fails, try with raw HTML
		htmlContent, _ := mainContent.Html()
		markdown, err = c.converter.ConvertString(htmlContent)
		if err != nil {
			return "", fmt.Errorf("markdown conversion failed: %w", err)
		}
	}

	// Clean up markdown
	markdown = c.cleanMarkdown(markdown)

	return markdown, nil
}

// extractMainContent tries to find the main content area
func (c *MarkdownConverter) extractMainContent(doc *goquery.Document) *goquery.Selection {
	// Try common content selectors in order of preference
	selectors := []string{
		"main",
		"article",
		"[role='main']",
		".content",
		".main-content",
		"#content",
		"#main-content",
		".documentation",
		".docs-content",
	}

	for _, selector := range selectors {
		content := doc.Find(selector).First()
		if content.Length() > 0 {
			return content
		}
	}

	// Fallback to body
	return doc.Find("body")
}

// rewriteLinks rewrites internal links to relative markdown paths
func (c *MarkdownConverter) rewriteLinks(doc *goquery.Selection, pageURL string, scope *URLScope) {
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists {
			return
		}

		// Skip anchors within the same page
		if strings.HasPrefix(href, "#") {
			return
		}

		// Parse the link
		linkURL, err := url.Parse(href)
		if err != nil {
			return
		}

		// Resolve relative URLs
		baseURL, err := url.Parse(pageURL)
		if err != nil {
			return
		}
		resolvedURL := baseURL.ResolveReference(linkURL)

		// Check if it's an internal link
		if scope.IsInScope(resolvedURL.String()) {
			// Convert to relative markdown path
			relPath := c.getRelativePath(pageURL, resolvedURL.String(), scope)

			// Preserve anchor if present
			if linkURL.Fragment != "" {
				relPath += "#" + linkURL.Fragment
			}

			s.SetAttr("href", relPath)
		}
		// External links are left as-is
	})

	// Handle images
	doc.Find("img[src]").Each(func(i int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if !exists {
			return
		}

		// For now, keep absolute URLs for images
		// In a full implementation, we'd download and store them locally
		imgURL, err := url.Parse(src)
		if err != nil {
			return
		}

		// Resolve relative image URLs to absolute
		if !imgURL.IsAbs() {
			baseURL, err := url.Parse(pageURL)
			if err != nil {
				return
			}
			resolvedURL := baseURL.ResolveReference(imgURL)
			s.SetAttr("src", resolvedURL.String())
		}
	})
}

// getRelativePath calculates the relative path between two URLs
// With flat structure, all files are in the same directory
func (c *MarkdownConverter) getRelativePath(fromURL, toURL string, scope *URLScope) string {
	// Get the flat filename for the target
	toPath := scope.ToFilePath(toURL)

	// Since all files are in the same directory, just use the filename
	return "./" + toPath
}

// cleanMarkdown cleans up the generated markdown
func (c *MarkdownConverter) cleanMarkdown(markdown string) string {
	// Remove excessive blank lines
	lines := strings.Split(markdown, "\n")
	cleaned := []string{}
	prevBlank := false

	for _, line := range lines {
		isBlank := strings.TrimSpace(line) == ""
		if isBlank && prevBlank {
			continue
		}
		cleaned = append(cleaned, line)
		prevBlank = isBlank
	}

	markdown = strings.Join(cleaned, "\n")

	// Trim leading/trailing whitespace
	markdown = strings.TrimSpace(markdown)

	return markdown
}
