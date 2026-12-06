package responses

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
)

/**
 * dataEnvelope wraps successful resource payloads under a consistent data key.
 */
type dataEnvelope struct {
	Data any `json:"data"`
}

/**
 * messageEnvelope wraps human-readable status messages for action endpoints.
 */
type messageEnvelope struct {
	Message string `json:"message"`
}

/**
 * errorEnvelope wraps safe client-facing error descriptions.
 */
type errorEnvelope struct {
	Error string `json:"error"`
}

/**
 * OK writes a 200 JSON response wrapped in the standard data envelope.
 */
func OK(fiberContext fiber.Ctx, data any) error {
	return fiberContext.Status(http.StatusOK).JSON(dataEnvelope{Data: data})
}

/**
 * Created writes a 201 JSON response wrapped in the standard data envelope.
 */
func Created(fiberContext fiber.Ctx, data any) error {
	return fiberContext.Status(http.StatusCreated).JSON(dataEnvelope{Data: data})
}

/**
 * Message writes a JSON response containing a human-readable status message.
 */
func Message(fiberContext fiber.Ctx, statusCode int, message string) error {
	return fiberContext.Status(statusCode).JSON(messageEnvelope{Message: message})
}

/**
 * Error writes a safe JSON error response without leaking internal details.
 */
func Error(fiberContext fiber.Ctx, statusCode int, message string) error {
	return fiberContext.Status(statusCode).JSON(errorEnvelope{Error: message})
}
