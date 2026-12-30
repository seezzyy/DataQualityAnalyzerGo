package analyzer

import "encoding/json"

func CountDuplicates(records [][]string) int {
	dupl := make(map[string]bool)
	count := 0

	if len(records) == 0 {
		return 0
	}

	for _, row := range records[1:] {
		encoded, _ := json.Marshal(row)
		key := string(encoded)

		if _, ok := dupl[key]; ok {
			count++
		} else {
			dupl[key] = true
		}
	}

	return count
}
