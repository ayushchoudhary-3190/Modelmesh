package gateway

import (
	"net/http"
	"strings"
)

func(req *Request) HandleRequest(r *http.Request) error{
	err := json.NewDecoder(r.Body).Decode(&request)
	if err!=nil{
		return err
	}

	if request.UserID == ""{
		return ErrorInvalidUserID
	}
	if strings.TrimSpace(request.Query) == ""{
		return ErrorInvalidQuery
	}
	if request.Model == ""{
		return ErrorInvalidmodel
	}

	err = h.router.Route(request)
	if err!= nil{
		return err
	}

}