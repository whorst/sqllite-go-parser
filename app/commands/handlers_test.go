package commands

import (
	"os"
	"path/filepath"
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

	query := "SELECT id, name FROM superheroes WHERE eye_color = 'Pink Eyes'"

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
