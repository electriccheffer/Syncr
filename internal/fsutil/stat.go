package fsutil

import "os"
import "io"

type FileHandle interface {
	
	io.ReadWriteCloser
	Fd() uintptr
}

type  Opener interface{

	Open(path string)(FileHandle,error)
}

func SyncableFile(path string)(bool,error){
	
	fileInformation, err := os.Stat(path)		
	if err != nil {
		//TODO: fsutil error class needed
		return false,err
	}
	
	isRegular := fileInformation.Mode().IsRegular()
	if isRegular {
		return isRegular,nil	
	}
	isDirectory := fileInformation.Mode().IsDir()
	if isDirectory{
		return isDirectory,nil
	}
			
	return false,nil
}
