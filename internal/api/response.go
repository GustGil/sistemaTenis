package api

import "github.com/gin-gonic/gin"

// ErrorDetail representa o formato padronizado de erro da API.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ErrorEnvelope encapsula respostas de erro da API.
type ErrorEnvelope struct {
	Error ErrorDetail `json:"error"`
}

// SuccessEnvelope encapsula respostas de sucesso com metadados opcionais.
type SuccessEnvelope struct {
	Data any `json:"data"`
	Meta any `json:"meta,omitempty"`
}

// RespondSuccess escreve uma resposta JSON padronizada de sucesso.
func RespondSuccess(c *gin.Context, status int, data any) {
	c.JSON(status, SuccessEnvelope{Data: data})
}

// RespondSuccessWithMeta escreve uma resposta JSON padronizada com metadados de paginação.
func RespondSuccessWithMeta(c *gin.Context, status int, data any, meta any) {
	c.JSON(status, SuccessEnvelope{Data: data, Meta: meta})
}

// RespondError escreve uma resposta JSON padronizada de erro e aborta a cadeia de middlewares.
func RespondError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, ErrorEnvelope{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}
