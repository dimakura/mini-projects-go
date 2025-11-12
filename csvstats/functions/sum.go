package functions

import (
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"
)

func Sum(col int, r *csv.Reader) (float64, error) {
	var sum float64 = 0

	err := Iterate(r, func(row []string) error {
		if len(row) <= col {
			return errors.New("not enough data")
		}

		num, err := strconv.ParseFloat(row[col], 64)
		if err != nil {
			return fmt.Errorf("not a number: %q", row[col])
		}

		sum += num

		return nil
	})

	return sum, err
}
