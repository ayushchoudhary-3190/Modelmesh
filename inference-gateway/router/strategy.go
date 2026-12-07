package router

import "github.com/ayushchoudhary-3190/modelmesh/inference-gateway/backend"

type Strategy interface{
	Select(modelName string,backends []backend.Backend) (*backend.Backend,error)
} 