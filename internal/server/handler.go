package server

import (
	"httpfromtcp/internal/request"
	"io"
)

type HandlerError struct {
	Status  int
	Message string
}
type Handler func(w io.Writer, req *request.Request) *HandlerError
