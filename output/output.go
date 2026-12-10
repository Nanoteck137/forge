package output

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// Error is a CLI error with an optional HTTP status and stable error code.
type Error struct {
	Message string `json:"message"`
	Code    string `json:"code"`
	Status  int    `json:"status,omitempty"`
	Err     error  `json:"-"`
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Err
}

func (e *Error) StatusCode() int {
	return e.Status
}

func New(message, code string, status int) *Error {
	return &Error{Message: message, Code: code, Status: status}
}

func Usagef(format string, args ...any) error {
	return &Error{
		Message: fmt.Sprintf(format, args...),
		Code:    "usage",
		Status:  http.StatusBadRequest,
	}
}

// Wrap adds context to an error while preserving its status code and code.
func Wrap(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}

	message := fmt.Sprintf(format, args...)
	status := statusOf(err)
	return &Error{
		Message: message,
		Code:    codeForStatus(status),
		Status:  status,
		Err:     err,
	}
}

func WriteJSON(w io.Writer, v any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(v)
}

func WriteJSONL[T any](w io.Writer, values []T) error {
	encoder := json.NewEncoder(w)
	for _, value := range values {
		if err := encoder.Encode(value); err != nil {
			return err
		}
	}
	return nil
}

type errorPayload struct {
	Message string `json:"message"`
	Code    string `json:"code"`
	Status  int    `json:"status,omitempty"`
}

type errorEnvelope struct {
	Error errorPayload `json:"error"`
}

func WriteError(w io.Writer, err error, asJSON bool) {
	if err == nil {
		return
	}

	if !asJSON {
		fmt.Fprintln(w, err)
		return
	}

	status := statusOf(err)
	code := codeForStatus(status)
	var outputErr *Error
	if errors.As(err, &outputErr) && outputErr.Code != "" {
		code = outputErr.Code
	}

	_ = json.NewEncoder(w).Encode(errorEnvelope{
		Error: errorPayload{
			Message: err.Error(),
			Code:    code,
			Status:  status,
		},
	})
}

func ExitCode(err error) int {
	if err == nil {
		return 0
	}

	var outputErr *Error
	if errors.As(err, &outputErr) && outputErr.Code == "usage" {
		return 2
	}

	switch statusOf(err) {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return 2
	case http.StatusUnauthorized, http.StatusForbidden:
		return 3
	case http.StatusNotFound:
		return 4
	case http.StatusConflict:
		return 5
	default:
		return 1
	}
}

func statusOf(err error) int {
	var statusCoder interface {
		StatusCode() int
	}
	if errors.As(err, &statusCoder) {
		return statusCoder.StatusCode()
	}
	return 0
}

func codeForStatus(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "bad_request"
	case http.StatusUnauthorized:
		return "unauthorized"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusConflict:
		return "conflict"
	case http.StatusUnprocessableEntity:
		return "validation_failed"
	default:
		return "error"
	}
}
