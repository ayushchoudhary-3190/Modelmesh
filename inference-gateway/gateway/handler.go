package gateway

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/ayushchoudhary-3190/modelmesh/inference-gateway/router"
)

type Handler struct{
	router *router.Router
}

var request Request

//parse validate and handle inference requests
func(h *Handler) Handle(w *http.ResponseWriter, r *http.Request) error{
}