package service

import "net/http"

type StatusError struct {
	Status  int
	Message string
}

func (e *StatusError) Error() string {
	return e.Message
}

func (e *StatusError) StatusCode() int {
	return e.Status
}

func NewConflictError(message string) error {
	return &StatusError{Status: http.StatusConflict, Message: message}
}
