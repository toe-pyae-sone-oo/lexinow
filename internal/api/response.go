package api

type Response struct {
	Message string            `json:"message"`
	Details map[string]string `json:"details"`
}
