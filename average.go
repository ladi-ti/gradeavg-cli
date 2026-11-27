package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Weights maps a grade column name to its relative weight.
type Weights map[string]float64

// Record is one student row parsed from the grade sheet.
type Record struct {
	Student string
	Scores  map[string]float64
}

// Result is the weighted average for a single student.
type Result struct {
	Student string   `json:"student"`
	Average float64  `json:"average"`
	Missing []string `json:"missing,omitempty"`
}

// LoadWeights reads a JSON object of column to weight pairs from disk.
func LoadWeights(path string) (Weights, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read weights: %w", err)
	}
	var weights Weights
	if err := json.Unmarshal(data, &weights); err != nil {
		return nil, fmt.Errorf("parse weights: %w", err)
	}
	if err := ValidateWeights(weights); err != nil {
		return nil, err
	}
	return weights, nil
}

// ValidateWeights rejects empty maps, negative values and zero totals.
func ValidateWeights(weights Weights) error {
	if len(weights) == 0 {
		return fmt.Errorf("weights file is empty")
	}
	total := 0.0
	for name, weight := range weights {
		if weight < 0 {
			return fmt.Errorf("weight for %q is negative", name)
		}
		total += weight
	}
	if total <= 0 {
		return fmt.Errorf("weights must sum to a positive value")
	}
	return nil
}

// ReadGrades parses a CSV with a student column plus one column per assignment.
func ReadGrades(r io.Reader) ([]Record, error) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	studentCol := -1
	for i, name := range header {
		if strings.EqualFold(strings.TrimSpace(name), "student") {
			studentCol = i
			break
		}
	}
	if studentCol < 0 {
		return nil, fmt.Errorf("header is missing a student column")
	}
	var records []Record
	for line := 2; ; line++ {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if len(row) != len(header) {
			return nil, fmt.Errorf("line %d: got %d fields, want %d", line, len(row), len(header))
		}
		record := Record{Student: strings.TrimSpace(row[studentCol]), Scores: map[string]float64{}}
		if record.Student == "" {
			return nil, fmt.Errorf("line %d: empty student name", line)
		}
		for i, field := range row {
			if i == studentCol || strings.TrimSpace(field) == "" {
				continue
			}
			score, err := strconv.ParseFloat(strings.TrimSpace(field), 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: column %q: %w", line, header[i], err)
			}
			record.Scores[strings.TrimSpace(header[i])] = score
		}
		records = append(records, record)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("no grade rows found")
	}
	return records, nil
}

// WeightedAverage normalises by the weights of the columns present in the row.
func WeightedAverage(scores map[string]float64, weights Weights) (float64, []string) {
	names := make([]string, 0, len(weights))
	for name := range weights {
		names = append(names, name)
	}
	sort.Strings(names)
	total, weightSum := 0.0, 0.0
	var missing []string
	for _, name := range names {
		score, ok := scores[name]
		if !ok {
			missing = append(missing, name)
			continue
		}
		total += score * weights[name]
		weightSum += weights[name]
	}
	if weightSum == 0 {
		return 0, missing
	}
	return total / weightSum, missing
}

// ComputeAll scores every record and keeps the original CSV order.
func ComputeAll(records []Record, weights Weights) []Result {
	results := make([]Result, 0, len(records))
	for _, record := range records {
		average, missing := WeightedAverage(record.Scores, weights)
		results = append(results, Result{Student: record.Student, Average: average, Missing: missing})
	}
	return results
}
