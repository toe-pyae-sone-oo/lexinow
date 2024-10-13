package api

type Response struct {
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields"`
}
