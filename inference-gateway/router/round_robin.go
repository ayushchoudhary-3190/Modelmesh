package router

import (
	"sync"

	"github.com/ayushchoudhary-3190/modelmesh/inference-gateway/backend"
)

type RoundRobin struct{
	mu 			sync.Mutex
	indexes 	map[string]int
}

func NewRoundRobin(indexes map[string]int) *RoundRobin{
	return &RoundRobin{
		indexes : indexes,
	}
}

func(rr *RoundRobin) Select(modelName string,backends []backend.Backend) (*backend.Backend,error){
	if len(backends)==0{
		return nil,ErrorBackendNotFound
	}
	rr.mu.Lock()
	defer rr.mu.Unlock()
	//Select backend instance according to index 
	last,exists := rr.indexes[modelName]
	if !exists{
		last = -1
	}
	if last >= len(backends){
		last = -1
	}
	current := last+1
	rr.indexes[modelName] = current
	return &backends[current],nil
}