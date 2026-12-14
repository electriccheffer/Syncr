package ipc 

import "net"
import "errors"
import "syscall"

type UnixDialer interface {
	DialUnix()(UnixConnection,error)
}

type UnixConnection interface{
	WriteMsgUnix(b []byte ,oob []byte, address *net.UnixAddr)(int,int,error)
	Close() error
}

func NewSocketDialer(path string)*SocketDialer{
	sd := &SocketDialer{path:path}
	return sd
}

type SocketDialer struct{
	path string
}
	
func (sd *SocketDialer) DialUnix()(UnixConnection,error){

	remoteDaemon := &net.UnixAddr{Name:sd.path,Net:"unix"}
	connection,err := net.DialUnix("unix",nil,remoteDaemon)
	if err != nil {
		if errors.Is(err,syscall.ENOENT){
			return nil, &SocketError{
					Code: MissingSocketFile,
					Type: ErrorMissingSocket,
					Message:err.Error() + sd.path,
				    }
		}	
		if errors.Is(err,syscall.ENOTSOCK){
			return nil, &SocketError{
				    	Code: NotSocketFile,
					Type: ErrorNotSocketFile,
					Message: err.Error() + sd.path,
				    }
		}
		if errors.Is(err,syscall.ECONNREFUSED){
			return nil,&SocketError{
					Code:ConnectionRefused,
					Type:ErrorMissingSocket,
					Message:err.Error() + sd.path,
				    }
		}
		if errors.Is(err,syscall.EPERM){
			return nil, &SocketError{
					Code:FilePermission,
					Type:ErrorFilePermission,
					Message:err.Error()+ sd.path,
				    }
		}
		return nil, err
	}
	return connection,nil
}
