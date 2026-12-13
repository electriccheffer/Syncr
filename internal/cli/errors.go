package cli 
import "errors"

const (
	ExitOK	  = 0
	ExitUsage = 2
	ExitUnsyncable = 22
	ExitNoPermissions = 13
)

var (
	
	ErrorMissingArguments = errors.New("missing arguments: ")
	ErrorUnsyncableFile = errors.New("unsyncable file: ")
	ErrorFilePermissions = errors.New("no permissions on file:")
)

type ParseCommandErrors struct{
	Code 	int 
	Type 	error
	Message string 
}

func (e *ParseCommandErrors) Error() string {

	return e.Message
}

func (e *ParseCommandErrors) Unwrap() error{
	return e.Type
}
