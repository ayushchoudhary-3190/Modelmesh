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

	return nil,ErrorBackendAbsent
}
// GetByModel to be used in routing to check server availability by model name 
func (mr *MemoryRegistry) GetByModel(modelName string) ([]Backend,error){
	var result []Backend
	mr.mu.RLock()
	defer mr.mu.RUnlock()
	for _,b := range mr.backends{
		if b.ModelName == modelName {
			result = append(result,b)
		}
	}
	return result,nil
}

func(mr *MemoryRegistry) List() []Backend{
	result := make([]Backend,0,len(mr.backends))
	mr.mu.RLock()
	defer mr.mu.RUnlock()
	for _,b:= range mr.backends{
		result = append(result,b)
	}
	return result
}

func(mr *MemoryRegistry) Update(backend Backend) error{
	if err:= backend.Validate();err!=nil{
		return err 
	}
	mr.mu.Lock()
	defer mr.mu.Unlock()
	if _, exists := mr.backends[backend.ID]; !exists {
    	return ErrorBackendAbsent
	}
	mr.backends[backend.ID]= backend
	return nil
}

func(mr *MemoryRegistry) Remove(backend Backend) error{
	mr.mu.Lock()
	defer mr.mu.Unlock()
	if _,exists := mr.backends[backend.ID]; !exists{
		return ErrorBackendAbsent
	}
	delete(mr.backends,backend.ID)
	return nil
}