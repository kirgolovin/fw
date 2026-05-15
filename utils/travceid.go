package utils

import "context"

const TraceID = "trace_id"

func GetReqID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}

	if reqID, ok := ctx.Value(TraceID).(string); ok {
		return reqID
	}

	return ""
}
