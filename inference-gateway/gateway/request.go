package gateway

import (
	"encoding/json"
	"net/http"
	"strings"
)



func(h *Handler) HandleRequest(r *http.Request) error{
	err := json.NewDecoder(r.Body).Decode(&request)
	if err!=nil{
		return err
	}
	//validate request fields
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
	return nil
}