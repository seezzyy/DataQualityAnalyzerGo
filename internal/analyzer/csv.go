package analyzer

import (
	"encoding/csv"
	"io"
)

func ReadCSV(r io.Reader) ([][]string, error) {
	reader := csv.NewReader(r)

	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	return records, nil
}
