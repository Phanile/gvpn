package core

import (
	"errors"
	"net"
)

type UDPTransport interface {
	Send([]byte, *net.UDPAddr) error
	Receive() ([]byte, *net.UDPAddr, error)
	Close() error
}

func Send(data []byte, addr *net.UDPAddr) error {
	return errors.New("Send method not implemented")
}
