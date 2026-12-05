package views

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type dataEnvelope struct {
	Data    any    `json:"data,omitempty"`
	Message string `json:"message,omitempty"`
}

type errorEnvelope struct {
	Error string `json:"error"`
}

/**
 * OK writes a 200 JSON response wrapped in the standard data envelope.
 */
func OK(ginCtx *gin.Context, data any) {
	ginCtx.JSON(http.StatusOK, dataEnvelope{Data: data})
}

/**
 * Created writes a 201 JSON response wrapped in the standard data envelope.
 */
func Created(ginCtx *gin.Context, data any) {
	ginCtx.JSON(http.StatusCreated, dataEnvelope{Data: data})
}

/**
 * Message writes a JSON response containing a human-readable status message.
 */
func Message(ginCtx *gin.Context, status int, msg string) {
	ginCtx.JSON(status, dataEnvelope{Message: msg})
}

/**
 * Error writes a safe JSON error response without leaking internal details.
 */
func Error(ginCtx *gin.Context, status int, msg string) {
	ginCtx.JSON(status, errorEnvelope{Error: msg})
}
