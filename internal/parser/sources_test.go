package parser

import (
	"os"
	"testing"
)

func TestArgsSource_GetURLs(t *testing.T) {
	tests := []struct {
		name    string
		urls    []string
		want    []string
		wantErr bool
	}{
		{
			name:    "valid URLs",
			urls:    []string{"https://example.com", "http://test.com"},
			want:    []string{"https://example.com", "http://test.com"},
			wantErr: false,
		},
		{
			name:    "invalid URL",
			urls:    []string{"invalid-url"},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "empty URLs",
			urls:    []string{},
			want:    []string{},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := NewArgsSource(tt.urls)
			got, err := source.GetURLs()

			if (err != nil) != tt.wantErr {
				t.Errorf("ArgsSource.GetURLs() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if len(got) != len(tt.want) {
					t.Errorf("Expected %d URLs, got %d", len(tt.want), len(got))
				}

				for i, url := range got {
					if i < len(tt.want) && url != tt.want[i] {
						t.Errorf("Expected URL %s at index %d, got %s", tt.want[i], i, url)
					}
				}
			}
		})
	}
}

func TestFileSource_GetURLs(t *testing.T) {
	// Create a temporary file with test URLs
	tmpFile, err := os.CreateTemp("", "test_urls_*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// Write test URLs to file
	content := `https://example.com
# This is a comment
http://test.com

https://another-site.com
`
	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Test reading URLs from file
	source := NewFileSource(tmpFile.Name())
	urls, err := source.GetURLs()

	if err != nil {
		t.Fatalf("FileSource.GetURLs() error = %v", err)
	}

	expected := []string{"https://example.com", "http://test.com", "https://another-site.com"}
	if len(urls) != len(expected) {
		t.Errorf("Expected %d URLs, got %d", len(expected), len(urls))
	}

	for i, url := range urls {
		if url != expected[i] {
			t.Errorf("Expected URL %s at index %d, got %s", expected[i], i, url)
		}
	}
}
