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

type FileOpener struct{}

func (fo *FileOpener) Open(path string)(FileHandle,error){

	flags := os.O_RDONLY
	mode := os.FileMode(0666)
	return os.OpenFile(path,flags,mode)
}

func SyncableFile(path string)(bool,error){
	
	fileInformation, err := os.Stat(path)		
	if err != nil {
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
