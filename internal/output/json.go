package output

import (
	"encoding/json"
	"time"

	"url-checker/internal/checker"
)

// JSONFormatter implements OutputFormatter for JSON output
type JSONFormatter struct {
	Indent bool
}

// NewJSONFormatter creates a new JSONFormatter
func NewJSONFormatter(indent bool) *JSONFormatter {
	return &JSONFormatter{Indent: indent}
}

// Format implements OutputFormatter interface
func (j *JSONFormatter) Format(results []checker.Result, summary checker.Summary) ([]byte, error) {
	output := &JSONOutput{
		Summary:   summary,
		Results:   results,
		Timestamp: time.Now(),
	}

	var data []byte
	var err error

	if j.Indent {
		data, err = json.MarshalIndent(output, "", "  ")
	} else {
		data, err = json.Marshal(output)
	}

	if err != nil {
		return nil, err
	}

	return data, nil
}

// JSONOutput represents the complete JSON output structure
type JSONOutput struct {
	Timestamp time.Time        `json:"timestamp"`
	Summary   checker.Summary  `json:"summary"`
	Results   []checker.Result `json:"results"`
}
