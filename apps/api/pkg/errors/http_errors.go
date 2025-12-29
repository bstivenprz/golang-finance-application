package errors

import (
	"errors"
	"fmt"
	"net/http"
)

const (
	BadRequest     = "Bad Request"
	NotFound       = "Not Found"
	InternalServer = "Internal Server Error"
)

var (
	BadRequestError     = errors.New(BadRequest)
	NotFoundError       = errors.New(NotFound)
	InternalServerError = errors.New(InternalServer)
)

type IRestError interface {
	Status() int
	Error() string
	Causes() interface{}
}

type RestError struct {
	StatusCode   int         `json:"status"`
	ErrorMessage string      `json:"error"`
	CausesTrace  interface{} `json:"--"`
}

func (e RestError) Status() int {
	return e.StatusCode
}

func (e RestError) Error() string {
	return fmt.Sprintf("status: %d - %s: %v", e.StatusCode, e.ErrorMessage, e.CausesTrace)
}

func (e RestError) Causes() interface{} {
	return e.CausesTrace
}

func NewRestError(statusCode int, err string, causes interface{}) IRestError {
	return RestError{
		StatusCode:   statusCode,
		ErrorMessage: err,
		CausesTrace:  causes,
	}
}

func NewBadRequestError(causes interface{}) IRestError {
	return NewRestError(http.StatusBadRequest, BadRequest, causes)
}

func NewNotFoundError(causes interface{}) IRestError {
	return NewRestError(http.StatusNotFound, NotFound, causes)
}

func NewInternalServerError(causes interface{}) IRestError {
	return NewRestError(http.StatusInternalServerError, InternalServer, causes)
}
