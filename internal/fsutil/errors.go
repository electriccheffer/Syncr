package fsutil 

import "errors"

const (

	UnsyncableFile = 22	
)

var (

	ErrorUnsysncableFile = errors.New("unsyncable file: ")
)

type FSUtilError struct{

	Code	int
	Type	error
	Message string 
}

func (fsue *FSUtilError) Error() string{
	return fsue.Message
}

func (fsue *FSUtilError) Unwrap() error{
	return fsue.Type
}
