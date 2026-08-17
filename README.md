# bmi-range-reporter

Compute BMI from metric or imperial measurements and print the category. The command uses only the Go standard library and can also emit a JSON report that matches `schemas/bmi-report.schema.json`.

## Quick start

```
go install github.com/vdevar/bmi-range-reporter@latest
bmi --kg 70 --cm 175
```

Output:

```
BMI: 22.9 (normal)
```

JSON mode:

```
bmi --lb 154.3 --in 68.9 --json
```

```json
{
  "bmi": 22.9,
  "category": "normal",
  "system": "imperial",
  "inputs": {
    "lb": 154.3,
    "in": 68.9
  }
}
```

## Flags

| Flag | Type | Description |
| --- | --- | --- |
| `--kg` | float | Weight in kilograms (metric mode) |
| `--cm` | float | Height in centimeters (metric mode) |
| `--lb` | float | Weight in pounds (imperial mode) |
| `--in` | float | Height in inches (imperial mode) |
| `--json` | bool | Emit the report as JSON |

Metric mode requires both `--kg` and `--cm`. Imperial mode requires both `--lb` and `--in`. Do not mix metric and imperial flags in one call.

## Categories

| BMI range | Category |
| --- | --- |
| below 18.5 | `underweight` |
| 18.5 to 24.9 | `normal` |
| 25.0 to 29.9 | `overweight` |
| 30.0 and above | `obese` |

The category is calculated from the unrounded BMI. The displayed BMI is rounded to one decimal place.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Report printed |
| `1` | JSON encoding failed |
| `2` | Invalid flags or input values |

## Tests

```
go test ./...
```
