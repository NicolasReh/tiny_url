package test

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCoverageReport(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping coverage test in short mode")
	}

	cmd := exec.Command("go", "test", "-v", "-coverprofile=coverage.out", "./...")
	cmd.Dir = "../.."
	output, err := cmd.CombinedOutput()

	if err != nil {
		t.Logf("Test output: %s", string(output))
		t.Fatalf("Failed to run tests with coverage: %v", err)
	}

	coverageCmd := exec.Command("go", "tool", "cover", "-func=coverage.out")
	coverageCmd.Dir = "../.."
	coverageOutput, err := coverageCmd.CombinedOutput()

	if err != nil {
		t.Fatalf("Failed to get coverage report: %v", err)
	}

	lines := strings.Split(string(coverageOutput), "\n")
	var totalLine string
	for _, line := range lines {
		if strings.Contains(line, "total:") {
			totalLine = line
			break
		}
	}

	if totalLine == "" {
		t.Fatal("Could not find total coverage line")
	}

	parts := strings.Fields(totalLine)
	if len(parts) < 3 {
		t.Fatal("Invalid coverage output format")
	}

	coverageStr := strings.TrimSuffix(parts[2], "%")
	coverage, err := strconv.ParseFloat(coverageStr, 64)
	if err != nil {
		t.Fatalf("Could not parse coverage percentage: %v", err)
	}

	t.Logf("Total test coverage: %.1f%%", coverage)

	minCoverage := 95.0
	if coverage < minCoverage {
		t.Errorf("Coverage %.1f%% is below minimum threshold of %.1f%%", coverage, minCoverage)
	}

	assert.GreaterOrEqual(t, coverage, minCoverage, "Test coverage should be at least %.1f%%", minCoverage)

	os.Remove("../../coverage.out")
}
