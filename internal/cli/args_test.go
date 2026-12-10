package cli 

import "testing"
import "errors"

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
