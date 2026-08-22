package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/minisource/go-common/http/helper"
)

// SuccessResponse returns a success response with i18n message
func SuccessResponse(c *fiber.Ctx, data interface{}) error {
	return c.JSON(helper.GenerateI18nResponse(c, data, true, helper.Success, "messages.success"))
}

// SuccessWithKeyResponse returns a success response with custom i18n message key
func SuccessWithKeyResponse(c *fiber.Ctx, data interface{}, messageKey string) error {
	return c.JSON(helper.GenerateI18nResponse(c, data, true, helper.Success, messageKey))
}

// SuccessMessageResponse returns a success response with a custom message
func SuccessMessageResponse(c *fiber.Ctx, message string, data interface{}) error {
	return c.JSON(&helper.BaseHttpResponse{
		Result:     data,
		Success:    true,
		ResultCode: helper.Success,
		Message:    message,
	})
}

// CreatedResponse returns a created response with i18n
func CreatedResponse(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(helper.GenerateI18nResponse(c, data, true, helper.Success, "messages.created"))
}

// NoContentResponse returns a no content response
func NoContentResponse(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// ErrorResponse returns an error response with i18n
func ErrorResponse(c *fiber.Ctx, status int, messageKey string) error {
	var resultCode helper.ResultCode
	switch status {
	case fiber.StatusBadRequest:
		resultCode = helper.ValidationError
	case fiber.StatusUnauthorized:
		resultCode = helper.AuthError
	case fiber.StatusForbidden:
		resultCode = helper.ForbiddenError
	case fiber.StatusNotFound:
		resultCode = helper.NotFoundError
	case fiber.StatusTooManyRequests:
		resultCode = helper.LimiterError
	default:
		resultCode = helper.InternalError
	}
	return c.Status(status).JSON(helper.GenerateI18nResponse(c, nil, false, resultCode, messageKey))
}

// ErrorWithMessageResponse returns an error response with a custom message (non-i18n)
func ErrorWithMessageResponse(c *fiber.Ctx, status int, message string) error {
	var resultCode helper.ResultCode
	switch status {
	case fiber.StatusBadRequest:
		resultCode = helper.ValidationError
	case fiber.StatusUnauthorized:
		resultCode = helper.AuthError
	case fiber.StatusForbidden:
		resultCode = helper.ForbiddenError
	case fiber.StatusNotFound:
		resultCode = helper.NotFoundError
	case fiber.StatusTooManyRequests:
		resultCode = helper.LimiterError
	default:
		resultCode = helper.InternalError
	}
	return c.Status(status).JSON(&helper.BaseHttpResponse{
		Result:     nil,
		Success:    false,
		ResultCode: resultCode,
		Error:      message,
	})
}

// BadRequestResponse returns a bad request response
func BadRequestResponse(c *fiber.Ctx, message string) error {
	return ErrorWithMessageResponse(c, fiber.StatusBadRequest, message)
}

// UnauthorizedResponse returns an unauthorized response
func UnauthorizedResponse(c *fiber.Ctx, message string) error {
	if message == "" {
		return ErrorResponse(c, fiber.StatusUnauthorized, "errors.unauthorized")
	}
	return ErrorWithMessageResponse(c, fiber.StatusUnauthorized, message)
}

// ForbiddenResponse returns a forbidden response
func ForbiddenResponse(c *fiber.Ctx, message string) error {
	if message == "" {
		return ErrorResponse(c, fiber.StatusForbidden, "errors.forbidden")
	}
	return ErrorWithMessageResponse(c, fiber.StatusForbidden, message)
}

// NotFoundResponse returns a not found response
func NotFoundResponse(c *fiber.Ctx, message string) error {
	if message == "" {
		return ErrorResponse(c, fiber.StatusNotFound, "errors.not_found")
	}
	return ErrorWithMessageResponse(c, fiber.StatusNotFound, message)
}

// InternalServerErrorResponse returns an internal server error response
func InternalServerErrorResponse(c *fiber.Ctx, message string) error {
	if message == "" {
		return ErrorResponse(c, fiber.StatusInternalServerError, "errors.internal_error")
	}
	return ErrorWithMessageResponse(c, fiber.StatusInternalServerError, message)
}

// ConflictResponse returns a conflict response
func ConflictResponse(c *fiber.Ctx, message string) error {
	return ErrorWithMessageResponse(c, fiber.StatusConflict, message)
}

// PayloadTooLargeResponse returns a payload too large response
func PayloadTooLargeResponse(c *fiber.Ctx, message string) error {
	if message == "" {
		return ErrorResponse(c, fiber.StatusRequestEntityTooLarge, "errors.payload_too_large")
	}
	return ErrorWithMessageResponse(c, fiber.StatusRequestEntityTooLarge, message)
}

// UnsupportedMediaTypeResponse returns an unsupported media type response
func UnsupportedMediaTypeResponse(c *fiber.Ctx, message string) error {
	if message == "" {
		return ErrorResponse(c, fiber.StatusUnsupportedMediaType, "errors.unsupported_media_type")
	}
	return ErrorWithMessageResponse(c, fiber.StatusUnsupportedMediaType, message)
}

// ValidationErrorResponse returns a validation error response
func ValidationErrorResponse(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusBadRequest).JSON(helper.GenerateBaseResponseWithValidationError(nil, false, helper.ValidationError, err))
}

// Response represents a standardized API response for swagger docs
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
	TraceID string      `json:"traceId,omitempty"`
}

// ErrorInfo contains error details for swagger docs
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}
