package backend

import (
	"errors"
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

func(mr *MemoryRegistry) Get(id string) (*Backend,error){
	if id == ""{
		return nil,ErrorInvalidID
	}
	mr.mu.RLock()
	defer mr.mu.RUnlock()
	backend,exists:= mr.backends[id]
	if exists{
		return &backend,nil
	}

	return nil,errors.New("Can't access backend with given ID")
}