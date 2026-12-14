package ipc

import "errors"

const (
	MissingSocketFile = 2 
)

var (
	
	ErrorMissingSocket = errors.New("missing socket file: ")
)

type SocketError struct {

	Code	int 
	Type	error
	Message	string
}

func (e *SocketError) Error()string{

	return e.Message 
}

func (e *SocketError) Unwrap() error{
	return e.Type
}

