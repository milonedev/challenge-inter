package models

// ErrorResponse representa una respuesta de error generica de la API.
type ErrorResponse struct {
	Error string `json:"error"`
}
