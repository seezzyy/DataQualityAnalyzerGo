package analyzer

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

func ExtractNumericColumn(records [][]string, columnIndex int) []float64 {
	result := make([]float64, 0, len(records))

	if len(records) == 0 || columnIndex < 0 || columnIndex >= len(records[0]) {
		return result
	}

	for _, row := range records[1:] {
		cell := strings.TrimSpace(row[columnIndex])

		digit, err := strconv.ParseFloat(cell, 64)

		if err == nil && !math.IsNaN(digit) && !math.IsInf(digit, 0) {
			result = append(result, digit)
		}
	}

	return result
}

func Quantile(values []float64, q float64) float64 {
	if len(values) == 0 || q < 0 || q > 1 || math.IsNaN(q) {
		return math.NaN()
	}

	cValues := make([]float64, len(values))

	copy(cValues, values)

	sort.Float64s(cValues)

	pos := float64(len(cValues)-1) * q

	lower := int(math.Floor(pos))
	upper := int(math.Ceil(pos))

	fraction := pos - float64(lower)

	a := cValues[lower]
	b := cValues[upper]

	result := a + fraction*(b-a)

	return result
}

func CountOutliers(values []float64) int {
	if len(values) == 0 {
		return 0
	}

	q1 := Quantile(values, 0.25)
	q3 := Quantile(values, 0.75)

	iqr := q3 - q1

	lower := q1 - 1.5*iqr
	upper := q3 + 1.5*iqr

	count := 0

	for _, value := range values {
		if value < lower || value > upper {
			count++
		}
	}

	return count
}

func IsNumericColumn(records [][]string, columnIndex int) bool {
	if len(records) == 0 || columnIndex < 0 || columnIndex >= len(records[0]) {
		return false
	}

	hasNumber := false

	for _, row := range records[1:] {
		cell := strings.TrimSpace(row[columnIndex])

		if cell == "" {
			continue
		}

		digit, err := strconv.ParseFloat(cell, 64)

		if err != nil || math.IsNaN(digit) || math.IsInf(digit, 0) {
			return false
		}

		hasNumber = true
	}

	return hasNumber
}
