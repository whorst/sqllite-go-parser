package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codecrafters-io/sqlite-starter-go/app/infrastrcture"
)

// TestSelectNameFromApplesWhereNameHoneycrisp tests the specific query scenario
// This test can be run in debug mode by setting breakpoints in your IDE
func TestSelectNameFromApplesWhereNameHoneycrisp(t *testing.T) {
	// Get the path to sample.db relative to the test file location
	// Test runs from app/commands, so we need to go up two levels to repo root
	sampleDBPath := filepath.Join("..", "..", "sample.db")

	// Get absolute path to handle any working directory issues
	absPath, err := filepath.Abs(sampleDBPath)
	if err == nil {
		sampleDBPath = absPath
	}

	// Check if sample.db exists
	if _, err := os.Stat(sampleDBPath); os.IsNotExist(err) {
		t.Fatalf("sample.db not found at %s. Please ensure sample.db exists in the repo root", sampleDBPath)
	}

	// Read database
	databaseInfo := infrastrcture.ReadDatabase(sampleDBPath)

	query := "SELECT name,color FROM apples where name='Honeycrisp'"

	// Execute the query
	// Set breakpoint HERE to debug - step into HandleColumnQuery to avoid Delve crash
	HandleColumnQuery(databaseInfo, sampleDBPath, query)
}

// TestSelectNameFromApplesWhereNameHoneycrispWithOutput captures and verifies output
func TestSelectNameFromApplesWhereNameHoneycrispWithOutput(t *testing.T) {
	// Get the path to sample.db relative to the test file location
	sampleDBPath := filepath.Join("..", "..", "sample.db")

	// Get absolute path to handle any working directory issues
	absPath, err := filepath.Abs(sampleDBPath)
	if err == nil {
		sampleDBPath = absPath
	}

	if _, err := os.Stat(sampleDBPath); os.IsNotExist(err) {
		t.Fatalf("sample.db not found at %s", sampleDBPath)
	}

	databaseInfo := infrastrcture.ReadDatabase(sampleDBPath)
	query := "SELECT name FROM apples where name='Honeycrisp'"

	// This will print to stdout - you can verify the output manually
	// or capture it if needed
	HandleColumnQuery(databaseInfo, sampleDBPath, query)

	// Add assertions here if you want to verify specific behavior
	// For example, you could check that the table record was found:
	tableRecord := infrastrcture.FindTableRecord(&databaseInfo, sampleDBPath, "apples")
	if tableRecord == nil {
		t.Fatal("Table record for 'apples' not found")
	}
}

func TestSelectSuperheroes(t *testing.T) {
	// Get the path to sample.db relative to the test file location
	// Test runs from app/commands, so we need to go up two levels to repo root
	sampleDBPath := filepath.Join("..", "..", "superheroes.db")

	// Get absolute path to handle any working directory issues
	absPath, err := filepath.Abs(sampleDBPath)
	if err == nil {
		sampleDBPath = absPath
	}

	// Check if sample.db exists
	if _, err := os.Stat(sampleDBPath); os.IsNotExist(err) {
		t.Fatalf("sample.db not found at %s. Please ensure sample.db exists in the repo root", sampleDBPath)
	}

	// Read database
	databaseInfo := infrastrcture.ReadDatabase(sampleDBPath)

	query := "SELECT id, name FROM superheroes"

	// Execute the query
	// Set breakpoint HERE to debug - step into HandleColumnQuery to avoid Delve crash
	HandleColumnQuery(databaseInfo, sampleDBPath, query)
}

func TestSelectCompaniesIndex(t *testing.T) {
	// Get the path to sample.db relative to the test file location
	// Test runs from app/commands, so we need to go up two levels to repo root
	sampleDBPath := filepath.Join("..", "..", "companies.db")

	// Get absolute path to handle any working directory issues
	absPath, err := filepath.Abs(sampleDBPath)
	if err == nil {
		sampleDBPath = absPath
	}

	// Check if sample.db exists
	if _, err := os.Stat(sampleDBPath); os.IsNotExist(err) {
		t.Fatalf("sample.db not found at %s. Please ensure sample.db exists in the repo root", sampleDBPath)
	}

	// Read database
	databaseInfo := infrastrcture.ReadDatabase(sampleDBPath)

	query := "SELECT id, name FROM companies WHERE country = 'eritrea'"

	// Execute the query
	// Set breakpoint HERE to debug - step into HandleColumnQuery to avoid Delve crash
	HandleColumnQuery(databaseInfo, sampleDBPath, query)
}

func TestSelectCompaniesEritreaWithOutput(t *testing.T) {
	// Get the path to companies.db relative to the test file location
	companiesDBPath := filepath.Join("..", "..", "companies.db")

	// Get absolute path to handle any working directory issues
	absPath, err := filepath.Abs(companiesDBPath)
	if err == nil {
		companiesDBPath = absPath
	}

	// Check if companies.db exists
	if _, err := os.Stat(companiesDBPath); os.IsNotExist(err) {
		t.Fatalf("companies.db not found at %s. Please ensure companies.db exists in the repo root", companiesDBPath)
	}

	// Read database
	databaseInfo := infrastrcture.ReadDatabase(companiesDBPath)

	query := "SELECT id, name FROM companies WHERE country = 'eritrea'"

	// Capture stdout
	var buf bytes.Buffer
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Execute the query
	HandleColumnQuery(databaseInfo, companiesDBPath, query)

	// Close write pipe and restore stdout
	w.Close()
	os.Stdout = oldStdout

	// Read captured output
	buf.ReadFrom(r)
	output := buf.String()

	// Expected results (sorted by id)
	expectedResults := []string{
		"121311|unilink s.c.",
		"2102438|orange asmara it solutions",
		"5729848|zara mining share company",
		"6634629|asmara rental",
	}

	// Split output into lines and filter out empty lines and debug output
	lines := strings.Split(output, "\n")
	var resultLines []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip empty lines and debug output
		if line != "" && !strings.Contains(line, ">>>>>>>") && !strings.Contains(line, "Index") && !strings.Contains(line, "Column Name:") {
			resultLines = append(resultLines, line)
		}
	}

	// Verify we have the expected number of results
	if len(resultLines) != len(expectedResults) {
		t.Errorf("Expected %d results, got %d. Output:\n%s", len(expectedResults), len(resultLines), output)
	}

	// Verify each expected result is present
	for _, expected := range expectedResults {
		found := false
		for _, line := range resultLines {
			if line == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected result not found: %s. Output:\n%s", expected, output)
		}
	}
}
