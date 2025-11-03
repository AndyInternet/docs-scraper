package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

// Storage handles file system operations
type Storage struct {
	outputDir string
	force     bool
}

// NewStorage creates a new storage handler
func NewStorage(outputDir string, force bool) (*Storage, error) {
	// Create output directory if it doesn't exist
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	return &Storage{
		outputDir: outputDir,
		force:     force,
	}, nil
}

// Save saves markdown content to a file with idempotency
// Returns true if the file was updated, false if unchanged
func (s *Storage) Save(pageURL, markdown string, scope *URLScope) (bool, error) {
	// Get the file path (flat structure with __ separator)
	relPath := scope.ToFilePath(pageURL)
	fullPath := filepath.Join(s.outputDir, relPath)

	// Check if file exists and compare content
	if !s.force {
		if existing, err := os.ReadFile(fullPath); err == nil {
			// Compare content hashes
			if s.contentEqual(string(existing), markdown) {
				return false, nil // Unchanged
			}
		}
	}

	// Write the file directly to output directory (flat structure)
	if err := os.WriteFile(fullPath, []byte(markdown), 0644); err != nil {
		return false, fmt.Errorf("failed to write file: %w", err)
	}

	return true, nil
}

// contentEqual compares two strings by hash
func (s *Storage) contentEqual(a, b string) bool {
	hashA := s.hash(a)
	hashB := s.hash(b)
	return hashA == hashB
}

// hash generates a SHA256 hash of content
func (s *Storage) hash(content string) string {
	h := sha256.New()
	h.Write([]byte(content))
	return hex.EncodeToString(h.Sum(nil))
}
