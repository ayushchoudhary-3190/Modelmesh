package backend

import (
	"net/url"
	"strings"
)

type Backend struct{
	ID			string
	Name 		string
	ModelName 	string
	URL 		string
	Status 		bool
	MaxConnections int
}

func(backend Backend) Validate() error{
	if backend.ID == ""{
		return ErrorInvalidID
	}

	if strings.TrimSpace(backend.Name) == ""{
		return ErrorInvalidName
	}

	if backend.ModelName == ""{
		return ErrorInvalidModelName
	}

	parsedURL,err:= url.ParseRequestURI(backend.URL)
	if err!=nil{
		return ErrorInvalidURL
	}

	if parsedURL.Scheme!="http" && parsedURL.Scheme!="https"{
		return ErrorInvalidURL
	}

	if parsedURL.Hostname()==""{
		return ErrorInvalidURL
	}

	if backend.MaxConnections<=0{
		return ErrorInvalidMaxConnection
	}

	return nil
}