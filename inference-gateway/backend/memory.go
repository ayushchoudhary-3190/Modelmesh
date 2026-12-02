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