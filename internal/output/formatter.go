package output

import (
	"encoding/json"
	"fmt"

	"cleaner/internal/analysis"
)

func PrintJSON(result *analysis.ScanResult) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func PrintSummaryJSON(summary *analysis.CleanupSummary) error {
	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}
