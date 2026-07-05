package transport

import (
	"net"
)

type UDPTransport interface {
	Send(payload []byte, to *net.UDPAddr) error
	Receive() (payload []byte, from *net.UDPAddr, e error)
}
