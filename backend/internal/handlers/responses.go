package handlers

// ErrorResponse is the JSON body returned for failed requests.
type ErrorResponse struct {
	Error string `json:"error"`
}

type RegistrationResponse struct {
	Message string `json:"message" example:"user created successfully"`
}
