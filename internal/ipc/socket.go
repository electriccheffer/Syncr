package ipc 

import "net"

type UnixDialer interface {
	DialUnix(address string)(UnixConnection,error)
}

type UnixConnection interface{
	WriteMessageUnix(b []byte ,oob []byte, address *net.UnixAddr)(int,int,int,error)
	Close() error
}
