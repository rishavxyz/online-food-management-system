package utils

import "errors"

func Try[T any](fn any, errmsg string) (T, error) {
	var a T
	switch t := fn.(type) {
	case func() error:
		if err := t(); err != nil {
			return a, errors.New(errmsg)
		}
		return a, nil

	case func() (T, error):
		v, err := t()
		if err != nil {
			return a, errors.New(errmsg)
		}
		return v, nil
	}
	return a, errors.New("invalid function type passed to try")
}
