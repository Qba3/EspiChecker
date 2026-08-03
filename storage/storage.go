package storage

import (
	"encoding/json"
	"os"

	"EspiChecker/model"
)

func Load(path string) (map[string]model.ProcessedReport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var reports []model.ProcessedReport

	if err := json.Unmarshal(data, &reports); err != nil {
		return nil, err
	}

	result := make(map[string]model.ProcessedReport, len(reports))

	for _, report := range reports {
		result[report.Key] = report
	}

	return result, nil
}

func Save(path string, reports map[string]model.ProcessedReport) error {
	values := make([]model.ProcessedReport, 0, len(reports))

	for _, report := range reports {
		values = append(values, report)
	}

	data, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func ReportKey(company, id string) string {
	return company + ":" + id
}
