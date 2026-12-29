package gateway

import "net/rpc"

type RPCAdaptor interface {
	Dial() (*rpc.Client, error)
}
