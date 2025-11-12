package functions

import (
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"
)

func Min(col int, r *csv.Reader) (float64, error) {
	var min float64 = 0
	var initialized bool

	err := Iterate(r, func(row []string) error {
		if len(row) <= col {
			return errors.New("not enough data")
		}

		num, err := strconv.ParseFloat(row[col], 64)
		if err != nil {
			return fmt.Errorf("not a number: %q", row[col])
		}

		if !initialized {
			min = num
			initialized = true
		} else if min > num {
			min = num
		}

		return nil
	})

	if !initialized {
		return 0, errors.New("no records")
	}

	return min, err
}
