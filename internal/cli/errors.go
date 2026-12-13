package cli 
import "errors"

const (
	ExitOK	  = 0
	ExitUsage = 2
	ExitUnsyncable = 22
)

var (
	
	ErrorMissingArguments = errors.New("missing arguments: ")
	ErrorUnsyncableFile = errors.New("unsyncable file: ")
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
