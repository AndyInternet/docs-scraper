package main

import (
	"testing"
)

func TestToFilePath(t *testing.T) {
	tests := []struct {
		name      string
		rootURL   string
		targetURL string
		expected  string
	}{
		{
			name:      "Basic path",
			rootURL:   "https://www.inngest.com/docs",
			targetURL: "https://www.inngest.com/docs/local-development",
			expected:  "com__inngest__www__local-development.md",
		},
		{
			name:      "Root index",
			rootURL:   "https://www.inngest.com/docs",
			targetURL: "https://www.inngest.com/docs",
			expected:  "com__inngest__www__index.md",
		},
		{
			name:      "Nested path",
			rootURL:   "https://www.inngest.com/docs",
			targetURL: "https://www.inngest.com/docs/features/inngest-functions",
			expected:  "com__inngest__www__features__inngest-functions.md",
		},
		{
			name:      "Simple domain",
			rootURL:   "https://example.com/",
			targetURL: "https://example.com/about",
			expected:  "com__example__about.md",
		},
		{
			name:      "Domain with port",
			rootURL:   "http://localhost:3000/docs",
			targetURL: "http://localhost:3000/docs/guide",
			expected:  "localhost__guide.md",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scope, err := NewURLScope(tt.rootURL, "")
			if err != nil {
				t.Fatalf("Failed to create scope: %v", err)
			}

			result := scope.ToFilePath(tt.targetURL)
			if result != tt.expected {
				t.Errorf("ToFilePath() = %v, expected %v", result, tt.expected)
			}
		})
	}
}
