package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

func toString(x any) string {
	switch v := x.(type) {
	case nil:
		return ""
	case string:
		return v
	case json.Number:
		return v.String()
	case float64:
		return fmt.Sprintf("%g", v)
	case int:
		return fmt.Sprintf("%d", v)
	default:
		return fmt.Sprint(v)
	}
}

type apiError struct {
	Status  int
	Code    string
	Message string
}

func (e apiError) Error() string { return e.Message }

func badRequest(message string) apiError {
	return apiError{Status: http.StatusBadRequest, Code: "bad_request", Message: message}
}

func notFound(message string) apiError {
	return apiError{Status: http.StatusNotFound, Code: "not_found", Message: message}
}

func classifyError(err error) apiError {
	var apiErr apiError
	if errors.As(err, &apiErr) {
		return apiErr
	}
	message := err.Error()
	if message == "unknown character" || strings.Contains(message, "out of range") || strings.Contains(message, "sticker asset not found") || strings.Contains(message, "font ") {
		return notFound(message)
	}
	return badRequest(message)
}

func writeAPIError(w http.ResponseWriter, err error) {
	apiErr := classifyError(err)
	writeError(w, apiErr.Status, apiErr.Code, apiErr.Message)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
