package analyzer

import (
	"testing"
)

func TestCountMissing(t *testing.T) {
	records := [][]string{
		{"name", "age"},
		{"Alex", "25"},
		{"Max", ""},
	}

	result := CountMissing(records)

	expected := 1
	actual := result["age"]

	if actual != expected {
		t.Errorf("expected %d, got %d", expected, actual)
	}
}
