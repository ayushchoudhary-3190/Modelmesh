package router

import (
	"github.com/ayushchoudhary-3190/modelmesh/inference-gateway/backend"
	"github.com/ayushchoudhary-3190/modelmesh/inference-gateway/gateway"
)

type Router struct{
	registry backend.Registry
	strategy Strategy
}

func NewRouter(registry backend.Registry,strategy Strategy) *Router{
	return &Router{
		registry : registry,
		strategy : strategy,
	}
}

func(r *Router) Route(request gateway.Request) error{
	//get all instances of model
	backends,err := r.registry.GetByModel(request.Model)
	if err!=nil{
		return err
	}
	//select server instance according to strategy 
  	backend,err := r.strategy.Select(request.Model,backends)
    if err!=nil{
    	return err
    }

    err := proxy.Forward(backend,request.Query)
    if err!=nil{
    	return err
    }
    return nil
}