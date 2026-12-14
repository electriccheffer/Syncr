package cli 

import "testing"
import "errors"
import "net"
import "path/filepath"
import "os"
import "syscall"
import "github.com/electriccheffer/Syncr/internal/ipc"
import "github.com/electriccheffer/Syncr/internal/fsutil"

func TestParseArgsSuccessAddFile(t *testing.T){

	args := []string{"add","-f","somefile.txt","-r","123.456.789.123"}
	command, err := ParseArguments(args)
	if err != nil{
		t.Errorf("unexpected error: %s", err.Error())
	}
	switch runCommand := command.(type) {

		case *AddCommand:
			break 
		default: 
			t.Errorf("incorrect type was returned expected: AddCommand got:%T",
				runCommand)
	}
	
}

func TestParseArgsFailureAddFileMissingFile(t *testing.T){
	
	args := []string{"add","-r","123.456.789.123"}
	_,err := ParseArguments(args)
	if err == nil {
		t.Error("expected error none thrown")
	}else{
		var parseError *ParseCommandErrors
		if errors.As(err,&parseError){
			if parseError.Code != ExitUsage{
				t.Errorf("incorrect error code expected:%d got:%d",ExitUsage,
										parseError.Code)
			}
		}else{

			t.Error("error of wrong type")
		}
	}
	
}

func TestParseArgsFailureAddFileMissingRemote(t *testing.T){
	
	args := []string{"add","-f","somefile.txt"}
	_,err := ParseArguments(args)
	if err == nil {
		t.Error("expected error none thrown")
	}else{
		var parseError *ParseCommandErrors
		if errors.As(err,&parseError) {
			if parseError.Code != ExitUsage{
				t.Errorf("incorrect error code expected:%d got:%d",ExitUsage,
										parseError.Code)
			}
		}else{
			t.Error("error of wrong type")
		}
	}
}

func TestParseArgsFailureAddFileMissingAllArguments(t *testing.T){

	args := []string{"add"}
	_,err := ParseArguments(args)
	if err == nil {
		t.Error("expected error none thrown")
	}else{
		var parseError *ParseCommandErrors
		if errors.As(err,&parseError) {
			if parseError.Code != ExitUsage{
				t.Errorf("incorrect error code expected:%d got:%d",ExitUsage,
										parseError.Code)
			}
		}else{
			t.Error("error of wrong type")
		}
	}
}

func TestParseArgsInvalidSecondCommand(t *testing.T){

	args := []string{"green","-r","123.456.789.123"}
	_,err := ParseArguments(args)
	if err == nil {
		t.Error("expected error none thrown")
	}else{
		var parseError *ParseCommandErrors
		if errors.As(err,&parseError){
			if parseError.Code != ExitUsage{
				t.Errorf("incorrect error code expected:%d got:%d",ExitUsage,
										parseError.Code)
			}
		}else{

			t.Error("error of wrong type")
		}
	}
}

type UnixDialerMock struct{
	
	connection ipc.UnixConnection
	err	     error
}

func (udm *UnixDialerMock) DialUnix()(ipc.UnixConnection,error){

	if udm.err != nil{
		if errors.Is(udm.err,syscall.ENOENT){
				return nil,&ipc.SocketError{
					Code:ipc.MissingSocketFile,
					Type:ipc.ErrorMissingSocket,
					Message:"socket file does not exist",
				}
			}
			if errors.Is(udm.err,syscall.ENOTSOCK){
				return nil,&ipc.SocketError{
					Code:ipc.NotSocketFile,
					Type:ipc.ErrorNotSocketFile,
					Message:"not a socket file", 
				}
			}
			if errors.Is(udm.err,syscall.ECONNREFUSED){
				return nil,&ipc.SocketError{
					Code:ipc.ConnectionRefused,
					Type:ipc.ErrorNoListener,
					Message: "no listener at the socket " +
						  "file, check daemon",
				}
			}
			if errors.Is(udm.err,syscall.EPERM){
				return nil,&ipc.SocketError{
					Code:ipc.FilePermission,
					Type:ipc.ErrorFilePermission,
					Message:"no access for the socket file",
				}
			}	
		return nil,udm.err
	}
	return udm.connection,nil

}

func NewUnixDialerMock(connection ipc.UnixConnection,dialerError error)*UnixDialerMock{
	
	udm := &UnixDialerMock{connection:connection,err:dialerError}
	return udm
}

type UnixConnectionMock struct{
	
	writeError error
	closeError error 
}

func (ucm *UnixConnectionMock) WriteMsgUnix(b []byte, oob []byte,
						address *net.UnixAddr)(int,int,error){

	if ucm.writeError != nil {
		return 0,0,ucm.writeError 
	}
	return 1,1,nil
}

func (ucm *UnixConnectionMock) Close()error{

	if ucm.closeError != nil {
		return ucm.closeError
	}
	return nil
}

type MockOpener struct{
	
	fileError error
}

func (mo *MockOpener) Open(path string)(fsutil.FileHandle,error){
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	file,err := os.OpenFile(path,flags,mode)
	if mo.fileError != nil{
		if errors.Is(mo.fileError,os.ErrPermission){
			err = &fsutil.FSUtilError{
				Code:fsutil.FilePermissions,
				Type:fsutil.ErrorFilePermissions,
				Message:path,
				}
			return nil,err
		}
		if errors.Is(mo.fileError,syscall.ENOENT){
			err = &fsutil.FSUtilError{
				Code: fsutil.FileExistance,
				Type: fsutil.ErrorFileNoExist,
				Message: path,
			}
			
		}
		return nil,mo.fileError
	}
	return file,err
}

func NewMockFileOpener(fileError error)*MockOpener{
	mfo := &MockOpener{
		fileError: fileError,
	}
	return mfo
}

func NewUnixConnectionMock(writeError error, closeError error)*UnixConnectionMock{

	ucm := &UnixConnectionMock{writeError:writeError,closeError:closeError}
	return ucm
}


func NewAddCommand(fileName string, remote string, dialer ipc.UnixDialer,
		   connection ipc.UnixConnection, opener fsutil.Opener)*AddCommand{

	ac := &AddCommand{FileName:fileName,Remote:remote,
			       Dialer:dialer,Connection:connection,
			       Opener:opener}
	return ac
}

func TestAddCommandSuccessCase(t *testing.T){

	directory := t.TempDir()
	path := filepath.Join(directory,"syncFile.txt")
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	file,err := os.OpenFile(path,flags,mode)
	defer file.Close()
	if err != nil {	
		t.Errorf("unexpected error creating file:%s",err.Error())
	}
	remote := "123.456.789.123"
	connection := NewUnixConnectionMock(nil,nil)
	dialer := NewUnixDialerMock(connection,nil)
	opener := NewMockFileOpener(nil)
	addCommand := NewAddCommand(path,remote,dialer,connection,opener) 
	err = addCommand.Run()
	if err != nil {

		t.Errorf("Error thrown: %s",err.Error())
	}
}

func TestAddCommandNonSyncableNoExist(t *testing.T){
	
	directory := t.TempDir()
	path := filepath.Join(directory,"nofile.txt")
	remote := "123.456.789.123"
	connection := NewUnixConnectionMock(nil,nil)
	dialer := NewUnixDialerMock(connection,nil)
	opener := NewMockFileOpener(nil)
	addCommand := NewAddCommand(path,remote,dialer,connection,opener)
	err := addCommand.Run()
	if err == nil {
		t.Error("error was not thrown")
	}else{
		if !errors.Is(err,os.ErrNotExist){
			t.Errorf("incorrect error thrown: %s", err.Error())
		}	
	} 	

}

func TestAddCommandNonSyncableFileNotDirOrFile(t *testing.T){

	unsyncable,err := os.MkdirTemp("/tmp","sock-") 
	if err != nil {
		t.Errorf("unexpected error creating temp directory:%s",err.Error())
	}
	t.Cleanup(func() {_ = os.RemoveAll(unsyncable)})
	unsyncablePath := filepath.Join(unsyncable,"unsyncable")
	sockAddress := &net.UnixAddr{
		Name:unsyncablePath,
		Net: "unix",
	}
	sockFile,err := net.ListenUnix("unix",sockAddress)
	defer sockFile.Close() 
	if err != nil {
		t.Errorf("unexpected errror creating socket file:%s",err.Error())
	}
	remote := "123.456.789.123"
	connection := NewUnixConnectionMock(nil,nil)
	dialer := NewUnixDialerMock(connection,nil)
	opener := NewMockFileOpener(nil)
	addCommand := NewAddCommand(unsyncablePath,remote,dialer,connection,opener)
	err = addCommand.Run()
	if err == nil{
		t.Error("no error thrown")
	}else{
		var fileSystemError *ParseCommandErrors
		if errors.As(err,&fileSystemError){
			if fileSystemError.Code != 22 {
				t.Errorf("unexpected error code expected:%d got:%d",22,
									fileSystemError.Code)
			}
		}else{
			t.Error("error of wrong type")
		}
	}
}


func TestAddCommandNoPermissionsForSyncFile(t *testing.T){
	
	directory := t.TempDir()
	filePath := filepath.Join(directory,"syncfile")
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	file,err := os.OpenFile(filePath,flags,mode)
	defer file.Close()
	if err != nil {
		t.Errorf("unexpected error creating file:%s",err.Error())
	}
	
	remote := "123.456.789.123"
	connection := NewUnixConnectionMock(nil,nil)
	dialer := NewUnixDialerMock(connection,nil)
	opener := NewMockFileOpener(os.ErrPermission)
	addCommand := NewAddCommand(filePath,remote,dialer,connection,opener)
	err = addCommand.Run()
	if err != nil {
		var fileSystemError *ParseCommandErrors
		if errors.As(err,&fileSystemError){
			if fileSystemError.Code != ExitNoPermissions{
				t.Errorf("Incorrect error expected:%d got:%d",
					 ExitNoPermissions,fileSystemError.Code)
			}
		}		
	}
}

func TestAddCommandIntegrationOpener(t *testing.T){
	
	directory := t.TempDir()
	filePath := filepath.Join(directory,"syncfile")
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	file,err := os.OpenFile(filePath,flags,mode)
	defer file.Close()
	if err != nil {

		t.Errorf("unexpected error creating the sync file:%s",err.Error())
	}
	
	remote := "123.456.789.123"
	connection := NewUnixConnectionMock(nil,nil)
	dialer := NewUnixDialerMock(connection,nil)
	opener := &fsutil.FileOpener{}
	addCommand := NewAddCommand(filePath,remote,dialer,connection,opener)
	err = addCommand.Run()
	if err != nil{
		t.Errorf("no error expected: %s",err.Error())
	}
}

func TestAddCommandUnixDialerErrorsMissingSocket(t *testing.T){
	
	directory := t.TempDir()
	filePath := filepath.Join(directory,"syncfile")
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	file,err := os.OpenFile(filePath,flags,mode)
	defer file.Close()
	if err != nil {
		t.Errorf("unexpected error creating sync file:%s",err.Error())
	}
	
	remote := "123.456.789.123"
	connection := NewUnixConnectionMock(nil,nil)
	dialer := NewUnixDialerMock(connection,syscall.ENOENT)
	opener := &fsutil.FileOpener{}
	addCommand := NewAddCommand(filePath,remote,dialer,connection,opener)
	err = addCommand.Run()
	if err == nil{
		t.Error("expected error none thrown")
	}else{
		var socketError *ipc.SocketError
		if errors.As(err,&socketError){
			if socketError.Code != ipc.MissingSocketFile{
				t.Errorf("incorrect error code expected:%d got:%d",
									ipc.MissingSocketFile,
									socketError.Code)
			}  
		}else{
			t.Error("error is of incorrect type")
		}	
	}
		
}

func TestAddcommandUnixDialerErrorsNotSocketFile(t *testing.T){
	
	directory := t.TempDir()
	filePath := filepath.Join(directory,"syncfile")
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	file,err := os.OpenFile(filePath,flags,mode)
	defer file.Close()
	if err != nil {
		t.Errorf("unexpected error creating sync file:%s",err.Error())
	}
	
	remote := "123.456.789.123"
	connection := NewUnixConnectionMock(nil,nil)
	dialer := NewUnixDialerMock(connection,syscall.ENOTSOCK)
	opener := &fsutil.FileOpener{}
	addCommand := NewAddCommand(filePath,remote,dialer,connection,opener)
	err = addCommand.Run()
	if err == nil{
		t.Error("expected error none thrown")
	}else{
		var socketError *ipc.SocketError
		if errors.As(err,&socketError){
			if socketError.Code != ipc.NotSocketFile{
				t.Errorf("incorrect error code expected:%d got:%d",
								ipc.NotSocketFile,
								socketError.Code)
			}  
		}else{
			t.Error("error is of incorrect type")
		}	
	}
}
 
func TestAddCommandUnixDialerErrorsNoSocketListener(t *testing.T){
	
	directory := t.TempDir()
	filePath := filepath.Join(directory,"syncfile")
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	file,err := os.OpenFile(filePath,flags,mode)
	defer file.Close()
	if err != nil {
		t.Errorf("unexpected error creating sync file:%s",err.Error())
	}
	
	remote := "123.456.789.123"
	connection := NewUnixConnectionMock(nil,nil)
	dialer := NewUnixDialerMock(connection,syscall.ECONNREFUSED)
	opener := &fsutil.FileOpener{}
	addCommand := NewAddCommand(filePath,remote,dialer,connection,opener)
	err = addCommand.Run()
	if err == nil{
		t.Error("expected error none thrown")
	}else{
		var socketError *ipc.SocketError
		if errors.As(err,&socketError){
			if socketError.Code != ipc.ConnectionRefused{
				t.Errorf("incorrect error code expected:%d got:%d",
								ipc.ConnectionRefused,
								socketError.Code)
			}  
		}else{
			t.Error("error is of incorrect type")
		}	
	}


}

func TestAddCommandUnixDialerErrorNoPermissions(t *testing.T){
	
	directory := t.TempDir()
	filePath := filepath.Join(directory,"syncfile")
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	file,err := os.OpenFile(filePath,flags,mode)
	defer file.Close()
	if err != nil {
		t.Errorf("unexpected error creating sync file:%s",err.Error())
	}
	
	remote := "123.456.789.123"
	connection := NewUnixConnectionMock(nil,nil)
	dialer := NewUnixDialerMock(connection,syscall.EPERM)
	opener := &fsutil.FileOpener{}
	addCommand := NewAddCommand(filePath,remote,dialer,connection,opener)
	err = addCommand.Run()
	if err == nil{
		t.Error("expected error none thrown")
	}else{
		var socketError *ipc.SocketError
		if errors.As(err,&socketError){
			if socketError.Code != ipc.FilePermission{
				t.Errorf("incorrect error code expected:%d got:%d",
								ipc.FilePermission,
								socketError.Code)
			}  
		}else{
			t.Error("error is of incorrect type")
		}	
	}



}

//TODO: Integration test with real UnixDialer
func TestAddCommandUnixDialerIntegration(t *testing.T){
	
	socketDir,err := os.MkdirTemp("/tmp","sock-") 
	if err != nil {
		t.Errorf("unexpected error creating temp directory:%s",err.Error())
	}
	t.Cleanup(func() {_ = os.RemoveAll(socketDir)})
	socketPath := filepath.Join(socketDir,"s.sock")
	listener, err := net.ListenUnix("unix",&net.UnixAddr{Name:socketPath,Net:"unix"})
	if err != nil {
		t.Errorf("unexpected error:%s ",err.Error())
	}
	t.Cleanup(func() {_ = listener.Close()})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn,err := listener.AcceptUnix()
			if err != nil{
				return
			}
			_ = conn.Close()
		}
	}() 
	directory := t.TempDir()
	syncFilePath := filepath.Join(directory,"syncfile")
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	file,err := os.OpenFile(syncFilePath,flags,mode)
	defer file.Close()	
	if err != nil{
		t.Errorf("unexpected error creating sync file:%s",err.Error())
	}
	remote := "123.456.789.123"
	dialer := ipc.NewSocketDialer(socketPath) 
	opener := &fsutil.FileOpener{}
	addCommand := NewAddCommand(syncFilePath,remote,dialer,nil,opener)
	err = addCommand.Run()
	if err != nil {
		t.Errorf("unexpected error thrown: %s",err.Error())
	}
}

//TODO: Test UnixConnection errors
//TODO: Test UnixConnection Close errors
//TODO: Integration test with real UnixConnection
//TODO: Integration test with ParseArguments
