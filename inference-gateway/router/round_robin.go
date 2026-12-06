package router

import (
	"sync"

	"github.com/ayushchoudhary-3190/modelmesh/inference-gateway/backend"
)

type RoundRobin struct{
	mu 			sync.Mutex
	indexes 	map[string]int
}

func(rr *RoundRobin) Select(backends []backend.Backend) (*backend.Backend,error){
	
}