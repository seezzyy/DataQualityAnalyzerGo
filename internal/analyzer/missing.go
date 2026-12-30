package analyzer

import "strings"

func CountMissing(records [][]string) map[string]int {
	table := make(map[string]int)

	if len(records) == 0 {
		return table
	}

	headers := records[0]

	for _, header := range headers {
		table[header] = 0
	}

	for _, row := range records[1:] {
		for i, cell := range row {
			if strings.TrimSpace(cell) == "" {
				table[headers[i]]++
			}
		}
	}

	return table
}
