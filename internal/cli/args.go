package cli 

import "flag"
import "os"
import "syscall"
import "errors"
import "github.com/electriccheffer/Syncr/internal/fsutil"
import "github.com/electriccheffer/Syncr/internal/ipc"

type Command interface {
	Run()error
}

type AddCommand struct{
	FileName string
	Remote string
	Dialer ipc.UnixDialer
	Connection ipc.UnixConnection	
	Opener fsutil.Opener
}

func (ac *AddCommand) Run()error{
	
	syncable,err := fsutil.SyncableFile(ac.FileName)
	if err != nil {
		return err
	}
	if syncable {
		file,err := ac.Opener.Open(ac.FileName)
		if err != nil {
			if errors.Is(err,os.ErrPermission){
				err = &ParseCommandErrors{
					Code:ExitNoPermissions,
					Type:ErrorFilePermissions,
					Message:ac.FileName,
					}
				return err
			}	
			return err
		}
		oob := syscall.UnixRights(int(file.Fd()))
		//TODO: Test UnixDialer errors 
		connection, err := ac.Dialer.DialUnix()
		if err != nil {
			if errors.Is(err,syscall.ENOENT){
				return &ipc.SocketError{
					Code:ipc.MissingSocketFile,
					Type:ipc.ErrorMissingSocket,
					Message:"socket file does not exist",
				}
			}
			if errors.Is(err,syscall.ENOTSOCK){
				return &ipc.SocketError{
					Code:ipc.NotSocketFile,
					Type:ipc.ErrorNotSocketFile,
					Message:"not a socket file", 
				}
			}
			if errors.Is(err,syscall.ECONNREFUSED){
				return &ipc.SocketError{
					Code:ipc.ConnectionRefused,
					Type:ipc.ErrorNoListener,
					Message: "no listener at the socket " +
						  "file, check daemon",
				}
			}
			return err 
		}
		//TODO: Test UnixConnection errors
		_,_,_,err = connection.WriteMessageUnix([]byte{0},oob,nil)
		if err != nil {
			return err
		}
		//TODO: Test UnixConnection Close errors
		err = connection.Close()
		if err != nil {
			return err
		}
		return nil
	}else{
		err = &ParseCommandErrors{
			Code:ExitUnsyncable,
			Type: ErrorUnsyncableFile,
			Message:ac.FileName,
		}			
		return err 
	}
	
	return nil
}


func ParseArguments(arguments []string)(Command,error){
	mode := arguments[0]
 	switch mode {
		case "add":
			addFlags := flag.NewFlagSet("add",flag.ContinueOnError)
			addFlags.SetOutput(os.Stderr)
			fileName := addFlags.String("f","","filepath to sync")
			remote := addFlags.String("r","","remote machine ip") 
			err := addFlags.Parse(arguments[1:])
			if  err != nil {
				return nil, err
			}
			if *fileName == "" && *remote == ""{
				err = &ParseCommandErrors{
						Code:ExitUsage,
						Type:ErrorMissingArguments,
						Message:"add requires file and remote",
					}
				return nil,err
			}
			if *fileName == ""{
				err = &ParseCommandErrors{Code:ExitUsage,
							  Type:ErrorMissingArguments,
							  Message:"missing file argument",}
				return nil,err
			}
			if *remote == ""{
				err = &ParseCommandErrors{Code:ExitUsage,
							  Type:ErrorMissingArguments,
							  Message:"missing remote argument"}
				return nil,err
			}
			return &AddCommand{FileName:*fileName,Remote:*remote}, nil
		
		default:
			err :=  &ParseCommandErrors{Code:ExitUsage,
							  Type:ErrorMissingArguments,
							  Message:"invalid command"}
			return nil,err		
	}
}
