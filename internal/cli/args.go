package cli 

import "flag"
import "os"

type Command interface {
	Run()error
}

type AddCommand struct{
	FileName string
	Remote string 
}

func (ac *AddCommand) Run()error{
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
