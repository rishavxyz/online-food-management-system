package response

import (
	"net/http"
	"pkg/common/logger"
)

func Fail(w http.ResponseWriter, message string, status ...int) {
	code := 400
	if len(status) > 0 {
		code = status[0]
	}
	logger.Warn("%s", message)
	w.WriteHeader(code)
}

func Error(w http.ResponseWriter, message string, status ...int) {
	code := 500
	if len(status) > 0 {
		code = status[0]
	}
	logger.Warn("%s", message)
	w.WriteHeader(code)
	w.Write([]byte(message))
}

func Ok(w http.ResponseWriter, data any, status ...int) {
	code := 200
	if len(status) > 0 {
		code = status[0]
	}
	switch t := data.(type) {
	case string:
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(code)
		w.Write([]byte(t))

	case []byte:
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(code)
		w.Write(t)

	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		w.Write([]byte("unsupported type"))
	}
}
