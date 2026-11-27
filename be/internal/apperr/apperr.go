// Package apperr định nghĩa lỗi nghiệp vụ, map thẳng sang HTTP status + error code.
package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

const (
	CodeValidation    = "VALIDATION_ERROR"
	CodeNotFound      = "NOT_FOUND"
	CodeOutOfStock    = "OUT_OF_STOCK"
	CodeInvalidStatus = "INVALID_STATUS"
	CodeProductInUse  = "PRODUCT_IN_USE"
	CodeInternal      = "INTERNAL_ERROR"
)

type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func Validation(format string, a ...any) *Error {
	return &Error{http.StatusBadRequest, CodeValidation, fmt.Sprintf(format, a...)}
}

func NotFound(format string, a ...any) *Error {
	return &Error{http.StatusNotFound, CodeNotFound, fmt.Sprintf(format, a...)}
}

func OutOfStock(format string, a ...any) *Error {
	return &Error{http.StatusConflict, CodeOutOfStock, fmt.Sprintf(format, a...)}
}

func InvalidStatus(format string, a ...any) *Error {
	return &Error{http.StatusConflict, CodeInvalidStatus, fmt.Sprintf(format, a...)}
}

func ProductInUse(format string, a ...any) *Error {
	return &Error{http.StatusConflict, CodeProductInUse, fmt.Sprintf(format, a...)}
}

func Internal(msg string) *Error {
	return &Error{http.StatusInternalServerError, CodeInternal, msg}
}

// As trả về *Error nếu err là lỗi nghiệp vụ.
func As(err error) (*Error, bool) {
	var e *Error
	ok := errors.As(err, &e)
	return e, ok
}
