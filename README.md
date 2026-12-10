# gradeavg-cli

Computes weighted grade averages from a CSV grade sheet and a JSON weights file. Blank cells and columns without weights are skipped; weighted columns missing from a row are listed next to the student.

Weights are a flat JSON object, for example `{"quiz": 1, "final": 2}`.

    go run . --weights weights.json testdata/grades.csv

Add `--json` for machine-readable output and `--strict` to exit non-zero when a weighted column is missing.
