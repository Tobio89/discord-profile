package rpcProvider

import "net/rpc"

type RPCAdaptor interface {
	Dial() (*rpc.Client, error)
}

type RPCProvider struct {
	Address string
}

func (p *RPCProvider) Dial() (*rpc.Client, error) {
	client, err := rpc.Dial("tcp", p.Address)
	if err != nil {
		return nil, err
	}

	return client, nil
}

func NewRPCProvider(address string) *RPCProvider {
	return &RPCProvider{
		Address: address,
	}
}
