package row

import "errors"

var ErrInvalid = errors.New("invalid pagecursor value")

func Validate(e PageRow) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority <= 0 { return ErrInvalid }
	return nil
}
