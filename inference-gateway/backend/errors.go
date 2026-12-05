package backend

import "errors"

var (
	ErrorBackendAbsent = errors.New("Backend not found in go memory")
	ErrorBackendExists = errors.New("Backend already exists,failed to insert")
	ErrorInvalidID	   = errors.New("Invalid ID in backend")
)