package ipc

import "errors"

const (
	MissingSocketFile = 2 
	NotSocketFile = 88	
)

var (
	
	ErrorMissingSocket = errors.New("missing socket file: ")
	ErrorNotSocketFile = errors.New("not a socket file")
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

