package views

import (
	"encoding/json"
	"net/http"
)

type dataEnvelope struct {
	Data    any    `json:"data,omitempty"`
	Message string `json:"message,omitempty"`
}

type errorEnvelope struct {
	Error string `json:"error"`
}

// OK writes a 200 JSON response with a data payload.
func OK(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, dataEnvelope{Data: data})
}

// Created writes a 201 JSON response with a data payload.
func Created(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusCreated, dataEnvelope{Data: data})
}

// Message writes a JSON response with a human-readable message.
func Message(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, dataEnvelope{Message: msg})
}

// Error writes a safe JSON error response without leaking internal details.
func Error(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorEnvelope{Error: msg})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
