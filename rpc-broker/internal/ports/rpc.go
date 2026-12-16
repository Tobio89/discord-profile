package ports

import "net/rpc"

type RPCAdaptor interface {
	Dial() (*rpc.Client, error)
}
