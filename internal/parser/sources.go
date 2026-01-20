package parser

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"strings"
)

// URLSource defines the interface for URL input sources
type URLSource interface {
	GetURLs() ([]string, error)
}

// ArgsSource implements URLSource for command line arguments
type ArgsSource struct {
	URLs []string
}

// NewArgsSource creates a new ArgsSource
func NewArgsSource(urls []string) *ArgsSource {
	return &ArgsSource{URLs: urls}
}

// GetURLs returns the URLs from command line arguments
func (a *ArgsSource) GetURLs() ([]string, error) {
	validURLs := make([]string, 0, len(a.URLs))

	for _, u := range a.URLs {
		if err := validateURL(u); err != nil {
			return nil, fmt.Errorf("invalid URL '%s': %v", u, err)
		}
		validURLs = append(validURLs, u)
	}

	return validURLs, nil
}

// FileSource implements URLSource for reading URLs from a file
type FileSource struct {
	FilePath string
}

// NewFileSource creates a new FileSource
func NewFileSource(filePath string) *FileSource {
	return &FileSource{FilePath: filePath}
}

// GetURLs reads and returns URLs from the specified file
func (f *FileSource) GetURLs() ([]string, error) {
	file, err := os.Open(f.FilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file '%s': %v", f.FilePath, err)
	}
	defer file.Close()

	var urls []string
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if err := validateURL(line); err != nil {
			return nil, fmt.Errorf("invalid URL at line %d in file '%s': %v", lineNum, f.FilePath, err)
		}

		urls = append(urls, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file '%s': %v", f.FilePath, err)
	}

	if len(urls) == 0 {
		return nil, fmt.Errorf("no valid URLs found in file '%s'", f.FilePath)
	}

	return urls, nil
}

// MultiSource combines multiple URL sources
type MultiSource struct {
	sources []URLSource
}

// NewMultiSource creates a new MultiSource
func NewMultiSource(sources ...URLSource) *MultiSource {
	return &MultiSource{sources: sources}
}

// GetURLs returns URLs from all combined sources
func (m *MultiSource) GetURLs() ([]string, error) {
	var allURLs []string

	for i, source := range m.sources {
		urls, err := source.GetURLs()
		if err != nil {
			return nil, fmt.Errorf("error from source %d: %v", i, err)
		}
		allURLs = append(allURLs, urls...)
	}

	if len(allURLs) == 0 {
		return nil, fmt.Errorf("no URLs found from any source")
	}

	return allURLs, nil
}

// validateURL checks if a string is a valid URL
func validateURL(u string) error {
	if u == "" {
		return fmt.Errorf("URL cannot be empty")
	}

	parsedURL, err := url.Parse(u)
	if err != nil {
		return fmt.Errorf("failed to parse URL: %v", err)
	}

	if parsedURL.Scheme == "" {
		return fmt.Errorf("URL scheme is required (e.g., http://, https://)")
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("only http and https schemes are supported")
	}

	if parsedURL.Host == "" {
		return fmt.Errorf("URL host is required")
	}

	return nil
}
