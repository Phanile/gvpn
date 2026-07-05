package app

import (
	"github.com/Phanile/gvpn/internal/core/transport"
	"net"
	"net/http"
	"net/url"
)

type Client struct {
	serverAddr net.Addr
	transport  transport.UDPTransport
}

func (client *Client) Request(url url.URL) (http.Response, error) {

}
