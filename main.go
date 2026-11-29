package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(argv []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gradeavg", flag.ContinueOnError)
	fs.SetOutput(stderr)
	weightsPath := fs.String("weights", "", "JSON file mapping assignment names to weights")
	strict := fs.Bool("strict", false, "exit with status 1 when a weighted column is missing")
	asJSON := fs.Bool("json", false, "print results as a JSON array")
	if err := fs.Parse(argv); err != nil {
		return 2
	}
	if *weightsPath == "" || fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: gradeavg grades.csv --weights w.json [--strict] [--json]")
		return 2
	}
	weights, err := LoadWeights(*weightsPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	file, err := os.Open(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "open grades: %v\n", err)
		return 1
	}
	defer file.Close()
	records, err := ReadGrades(file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	results := ComputeAll(records, weights)
	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(results); err != nil {
			fmt.Fprintf(stderr, "encode results: %v\n", err)
			return 1
		}
		return 0
	}
	missing := false
	for _, result := range results {
		fmt.Fprintf(stdout, "%-12s %6.2f\n", result.Student, result.Average)
		if len(result.Missing) > 0 {
			missing = true
			fmt.Fprintf(stdout, "  missing: %s\n", strings.Join(result.Missing, ", "))
		}
	}
	if missing && *strict {
		return 1
	}
	return 0
}
