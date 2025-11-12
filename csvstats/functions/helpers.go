package functions

import (
	"encoding/csv"
	"io"
)

func Iterate(r *csv.Reader, f func([]string) error) error {
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}

		if err != nil {
			return err
		}

		err = f(row)
		if err != nil {
			return err
		}
	}

	return nil
}
