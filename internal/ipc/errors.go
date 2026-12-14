package ipc

import "errors"

const (
	MissingSocketFile = 2 
	NotSocketFile = 88	
	ConnectionRefused = 111
	FilePermission = 13
)

var (
	
	ErrorMissingSocket = errors.New("missing socket file: ")
	ErrorNotSocketFile = errors.New("not a socket file")
	ErrorNoListener = errors.New("no listening daemon")
	ErrorFilePermission = errors.New("no permissions on socket file")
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

