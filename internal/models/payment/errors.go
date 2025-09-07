// internal/models/payment/errors.go
package payment

// HTTPError representa uma resposta de erro padrão
type HTTPError struct {
    StatusCode int    `json:"statusCode" example:"400"`
    Error      string `json:"error" example:"Bad Request"`
    Message    string `json:"message" example:"Invalid request payload"`
}

// Função auxiliar para criar errors
func NewHTTPError(statusCode int, errorMsg, message string) HTTPError {
    return HTTPError{
        StatusCode: statusCode,
        Error:      errorMsg,
        Message:    message,
    }
}