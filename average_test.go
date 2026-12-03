package main

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWeightedAverageUsesPresentWeights(t *testing.T) {
	weights := Weights{"quiz": 1, "final": 2}
	average, missing := WeightedAverage(map[string]float64{"quiz": 80, "final": 90}, weights)
	if len(missing) != 0 {
		t.Fatalf("missing = %v, want none", missing)
	}
	if math.Abs(average-86.66666666666667) > 1e-9 {
		t.Fatalf("average = %v, want 86.667", average)
	}
}

func TestWeightedAverageReportsMissingColumns(t *testing.T) {
	weights := Weights{"quiz": 1, "final": 2}
	average, missing := WeightedAverage(map[string]float64{"quiz": 80}, weights)
	if average != 80 {
		t.Fatalf("average = %v, want 80", average)
	}
	if len(missing) != 1 || missing[0] != "final" {
		t.Fatalf("missing = %v, want [final]", missing)
	}
}

func TestValidateWeights(t *testing.T) {
	if err := ValidateWeights(Weights{"quiz": -1}); err == nil {
		t.Fatal("negative weight should fail validation")
	}
	if err := ValidateWeights(Weights{}); err == nil {
		t.Fatal("empty weights should fail validation")
	}
	if err := ValidateWeights(Weights{"quiz": 1, "final": 2}); err != nil {
		t.Fatalf("valid weights rejected: %v", err)
	}
}

func TestReadGradesSkipsBlankCells(t *testing.T) {
	input := "student,quiz,final\nada,90,\ngrace,70,80\n"
	records, err := ReadGrades(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ReadGrades: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("records = %d, want 2", len(records))
	}
	if _, ok := records[0].Scores["final"]; ok {
		t.Fatal("blank cell should not produce a score")
	}
	if records[1].Scores["final"] != 80 {
		t.Fatalf("final = %v, want 80", records[1].Scores["final"])
	}
}

func TestReadGradesRejectsMissingStudentColumn(t *testing.T) {
	if _, err := ReadGrades(strings.NewReader("quiz,final\n90,80\n")); err == nil {
		t.Fatal("header without student column should fail")
	}
}

func TestRunPlainOutput(t *testing.T) {
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "grades.csv")
	weightsPath := filepath.Join(dir, "weights.json")
	writeFile(t, csvPath, "student,quiz,final\nada,90,80\n")
	writeFile(t, weightsPath, `{"quiz": 1, "final": 1}`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"--weights", weightsPath, csvPath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "85.00") {
		t.Fatalf("stdout = %q, want 85.00", stdout.String())
	}
}

func TestRunJSONOutput(t *testing.T) {
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "grades.csv")
	weightsPath := filepath.Join(dir, "weights.json")
	writeFile(t, csvPath, "student,quiz,final\nada,90,80\n")
	writeFile(t, weightsPath, `{"quiz": 1, "final": 1}`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"--weights", weightsPath, "--json", csvPath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "\"student\": \"ada\"") {
		t.Fatalf("stdout = %q, want student field", stdout.String())
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
