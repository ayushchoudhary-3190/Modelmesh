package router

import (
	"github.com/ayushchoudhary-3190/modelmesh/inference-gateway/backend"
	"github.com/ayushchoudhary-3190/modelmesh/inference-gateway/gateway"
)

type Router struct{
	registry *backend.Registry
}

func(r *Router) Route(strategy string,request *gateway.Request) error{
	//select server instance according to strategy 
  	
}