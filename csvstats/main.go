package main

import (
	"csvstats/functions"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	defaultFunction = "sum"
	functionUsage   = "stat function (sum, min, max, avg, slope)"
	columnUsage     = "column for the function"
	dateColumnUsage = "date column to calculate slope (best fitting)"
	precisionUsage  = "output precision"
)

const (
	slopeFunctionName = "slope"
)

type input struct {
	filePath   string
	function   string
	column     string
	dateColumn string // for slope function
	precision  int
}

func stringNormalizer(str string) string {
	return strings.ToLower(strings.TrimSpace(str))
}

func parseInputFromArgs(args []string, output io.Writer) (*input, error) {
	fs := flag.NewFlagSet("csvstats", flag.ExitOnError)
	fs.SetOutput(output)

	in := &input{}
	fs.StringVar(&in.function, "function", defaultFunction, functionUsage)
	fs.StringVar(&in.function, "f", defaultFunction, functionUsage)
	fs.StringVar(&in.column, "column", "", columnUsage)
	fs.StringVar(&in.column, "c", "", columnUsage)
	fs.StringVar(&in.dateColumn, "d", "", dateColumnUsage)
	fs.IntVar(&in.precision, "precision", 2, precisionUsage)
	fs.IntVar(&in.precision, "p", 2, precisionUsage)

	err := fs.Parse(args)
	if err != nil {
		return nil, err
	}

	positionalArgs := fs.Args()
	if len(positionalArgs) > 0 {
		in.filePath = positionalArgs[0]
	}

	if in.filePath == "" {
		return nil, errors.New("file path not provided")
	}

	if in.column == "" {
		return nil, errors.New("missing --column option")
	}

	if isSlopeFunctionName(in.function) && in.dateColumn == "" {
		return nil, errors.New("missing --date option (for slope function)")
	}

	return in, nil
}

func isSlopeFunctionName(name string) bool {
	return stringNormalizer(name) == slopeFunctionName
}

func parseHeader(r *csv.Reader) ([]string, error) {
	header, err := r.Read()

	if err == io.EOF {
		return nil, errors.New("empty file")
	}

	if err != nil {
		return nil, err
	}

	return header, nil
}

func outputResult(in *input, res float64) {
	formatStr := fmt.Sprintf("%%s(%%q) = %%.%df\n", in.precision)
	fmt.Printf(formatStr, in.function, in.column, res)
}

func perform(in *input, f io.Reader) error {
	r := csv.NewReader(f)
	header, err := parseHeader(r)
	if err != nil {
		return err
	}

	col := -1
	dateColumn := -1
	for i, column := range header {
		if stringNormalizer(in.column) == stringNormalizer(column) {
			col = i
		}
		if stringNormalizer(in.dateColumn) == stringNormalizer(column) {
			dateColumn = i
		}
	}
	if col == -1 {
		return fmt.Errorf("column not found: %q", in.column)
	}
	if dateColumn == -1 && isSlopeFunctionName(in.function) {
		return fmt.Errorf("date column not found: %q", in.dateColumn)
	}

	var res float64
	switch stringNormalizer(in.function) {
	case "sum":
		res, err = functions.Sum(col, r)
	case "avg", "average":
		res, err = functions.Avg(col, r)
	case "min", "minimum":
		res, err = functions.Min(col, r)
	case "max", "maximum":
		res, err = functions.Max(col, r)
	case slopeFunctionName:
		res, err = functions.Slope(col, dateColumn, r)
	default:
		return fmt.Errorf("unknown function: %q", in.function)
	}
	if err != nil {
		return err
	}

	outputResult(in, res)

	return nil
}

func main() {
	in, err := parseInputFromArgs(os.Args[1:], os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	f, err := os.Open(in.filePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	defer f.Close()

	err = perform(in, f)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
