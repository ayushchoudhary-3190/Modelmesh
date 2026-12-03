package backend

import (
	"sync"

)

type MemoryRegistry struct{
	mu 		sync.RWMutex
	backends map[string]Backend
}
func NewMemoryRegistry(backends map[string]Backend) *MemoryRegistry{
	return &MemoryRegistry{
		backends: backends,
	}
}

func (mr *MemoryRegistry) Register(backend Backend) error{
	err:= backend.Validate()
	if err!=nil{
		return err
	}
	
	mr.mu.Lock()
	defer mr.mu.Unlock()
	//check if backend present in map
	for _,exists := mr.backends[backend.ID] {
		if exists{
				return ErrorBackendExists
		}
	}
	mr.backends[backend.ID] = backend

	return nil
}