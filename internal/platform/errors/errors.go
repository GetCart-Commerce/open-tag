// Package errors provides structured errors for HTTP APIs.
package errors

import (
	"encoding/json"
	"net/http"
)

type AppError struct {
	Code    string
	Message string
	Cause   error
}

func (e AppError) Error() string { return e.Message }
func (e AppError) Unwrap() error { return e.Cause }

type envelope struct {
	Error details  `json:"error"`
	Meta  metadata `json:"meta"`
}

type details struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type metadata struct {
	RequestID string `json:"request_id"`
}

func Write(w http.ResponseWriter, status int, err AppError) {
	w.Header().Set("Cache-Control", "no-store")
	JSON(w, status, envelope{
		Error: details{Code: err.Code, Message: err.Message},
		Meta:  metadata{RequestID: w.Header().Get("X-Request-ID")},
	})
}

func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
