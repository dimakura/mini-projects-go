package functions

import (
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"
	"time"
)

const dateFormat = "Jan 2"

// TODO: make more robust than that
func parseDate(dateStr string) (time.Time, error) {
	d, err := time.Parse(dateFormat, dateStr)
	d0 := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
	return d0, err
}

func Slope(col, dateColumn int, r *csv.Reader) (float64, error) {
	var sumXY, sumX, sumY, sumX2 float64
	var n int
	var startDate time.Time

	err := Iterate(r, func(row []string) error {
		if len(row) <= col || len(row) <= dateColumn {
			return errors.New("not enough data")
		}

		y, err := strconv.ParseFloat(row[col], 64)
		if err != nil {
			return fmt.Errorf("not a number: %q", row[col])
		}

		var x float64
		d, err := parseDate(row[dateColumn])
		if err != nil {
			return err
		}

		if n == 0 {
			startDate = d
			x = 0
		} else {
			x = d.Sub(startDate).Hours() / 24
			if x < 0 {
				return errors.New("dates should be sorted")
			}
		}

		sumXY += x * y
		sumX += x
		sumY += y
		sumX2 += x * x
		n++

		return nil
	})

	if err != nil {
		return 0, err
	}

	// slope = (n*Σ(xy) - Σx*Σy) / (n*Σ(x²) - (Σx)²)
	slope := (float64(n)*sumXY - sumX*sumY) / (float64(n)*sumX2 - sumX*sumX)

	return slope, err
}
