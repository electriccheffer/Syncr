package fsutil 

import "errors"

const (

	UnsyncableFile = 22
	FilePermissions = 1
	FileExistance = 2
			
)

var (

	ErrorUnsysncableFile = errors.New("unsyncable file: ")
	ErrorFilePermissions = errors.New("file permissions error:")
	ErrorFileNoExist = errors.New("file does not exist: ")	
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
