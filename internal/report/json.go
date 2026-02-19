package report

import (
	"encoding/json"
	"fmt"
	"io"
)

// WriteJSON writes a SuiteResult as indented JSON.
func WriteJSON(w io.Writer, result *SuiteResult) error {
	return writeIndentedJSON(w, result)
}

// WriteComparisonJSON writes a ComparisonResult as indented JSON.
func WriteComparisonJSON(w io.Writer, result *ComparisonResult) error {
	return writeIndentedJSON(w, result)
}

func writeIndentedJSON(w io.Writer, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("json marshal: %w", err)
	}
	_, err = w.Write(data)
	if err != nil {
		return fmt.Errorf("json write: %w", err)
	}
	_, err = fmt.Fprintln(w)
	return err
}
