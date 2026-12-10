package gateway

type Request struct{
	UserID 	string `json:"userid"`
	Query 	string `json:"query"`
	Model	string `json:"model"`
}