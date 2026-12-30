package analyzer

import "sync"

type AnalysisResult struct {
	Rows       int
	Columns    int
	Missing    map[string]int
	Duplicates int
	Outliers   map[string]int
}

func Analyze(records [][]string) AnalysisResult {
	result := AnalysisResult{
		Missing:  make(map[string]int),
		Outliers: make(map[string]int),
	}

	if len(records) == 0 {
		return result
	}

	result.Rows = len(records) - 1
	result.Columns = len(records[0])

	var wg sync.WaitGroup

	wg.Add(3)

	// Поиск пропусков
	go func() {
		defer wg.Done()

		result.Missing = CountMissing(records)
	}()

	// Поиск дубликатов
	go func() {
		defer wg.Done()

		result.Duplicates = CountDuplicates(records)
	}()

	// Поиск выбросов
	go func() {
		defer wg.Done()

		for i, header := range records[0] {
			if !IsNumericColumn(records, i) {
				continue
			}

			values := ExtractNumericColumn(records, i)
			count := CountOutliers(values)

			result.Outliers[header] = count
		}
	}()

	wg.Wait()

	return result
}
