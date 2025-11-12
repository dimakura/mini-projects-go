# csvstats

A simple command-line tool to calculate statistics on CSV file columns.

## Usage

```bash
csvstats [options] <file.csv>
```

## Options

- `-c, --column <name>` - Column to calculate statistics on (required)
- `-f, --function <name>` - Statistical function (default: sum)
  - `sum` - Sum of all values
  - `avg` - Average value
  - `min` - Minimum value
  - `max` - Maximum value
  - `slope` - Slope of best-fitting line (requires `-d`)
- `-d <name>` - Date column (required for slope function)
- `-p, --precision <n>` - Output precision (default: 2)

## Examples

```bash
# Sum of a column
csvstats -c Mass data.csv

# Average with custom precision
csvstats -c Mass -f avg -p 3 data.csv

# Calculate slope (kg/day trend)
csvstats -c Mass -d Date -f slope health.csv
```

## Build

```bash
go build
```
