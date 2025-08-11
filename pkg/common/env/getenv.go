package env

import "os"

func Get(key string, defaultValue ...string) string {
	d := ""
	s := os.Getenv(key)

	if len(defaultValue) > 0 {
		d = defaultValue[0]
	}

	if len(s) == 0 {
		return d
	}

	return s
}
