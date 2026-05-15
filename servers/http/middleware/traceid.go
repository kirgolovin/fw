package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kirgolovin/fw/trace"
)

// TraceIDMiddleware — middleware для генерации и внедрения trace_id в каждый HTTP-запрос.
// Если trace_id не передан в заголовке, генерирует новый (uuid).
// Сохраняет trace_id в gin.Context для дальнейшего использования в логах, трейсах и бизнес-логике.
func TraceIDMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		requestID := ctx.Request.Header.Get(trace.HeaderTraceID)
		if requestID == "" {
			requestID = uuid.NewString()
		}

		ctx.Set(trace.HeaderTraceID, requestID)
	}
}
