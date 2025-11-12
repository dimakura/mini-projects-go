package functions

import (
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"
)

func Avg(col int, r *csv.Reader) (float64, error) {
	var sum float64 = 0
	var count int = 0

	err := Iterate(r, func(row []string) error {
		if len(row) <= col {
			return errors.New("not enough data")
		}

		num, err := strconv.ParseFloat(row[col], 64)
		if err != nil {
			return fmt.Errorf("not a number: %q", row[col])
		}

		sum += num
		count++

		return nil
	})

	if count == 0 {
		return 0, errors.New("no records")
	}

	return sum / float64(count), err
}
