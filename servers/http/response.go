package http

import (
	"io"
	"mime/multipart"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	ModuleTypeValidation = "VALIDATION"
	ModuleTypeService    = "SERVICE"
	ModuleTypeDatabase   = "DATABASE"

	invalidUUIDMessage  = "Неверный формат UUID"
	invalidIDMessage    = "Неверный формат ID"
	invalidBodyMessage  = "Неверный формат тела запроса"
	invalidMultipartMsg = "Неверный формат Multipart"
)

// ErrorDetails represents standardized error response structure
type ErrorDetails struct {
	Code       int    `json:"code"`
	ModuleType string `json:"moduleType"`
	Message    string `json:"message"`
	Details    string `json:"details,omitempty"`
} // @name ErrorResponse

// ListResponse represents paginated list response structure
type ListResponse[T any] struct {
	Data  []T   `json:"data"`
	Total int64 `json:"total"`
	Size  *int  `json:"size"`
	Page  *int  `json:"page"`
} // @name ListResponse

// NewErrorDetails creates new ErrorDetails instance
func NewErrorDetails(code int, moduleType, message, details string) ErrorDetails {
	return ErrorDetails{
		Code:       code,
		ModuleType: moduleType,
		Message:    message,
		Details:    details,
	}
}

// SendErrorResponse sends error response with custom parameters
func SendErrorResponse(ctx *gin.Context, code int, moduleType, message, details string) {
	ctx.AbortWithStatusJSON(code, NewErrorDetails(code, moduleType, message, details))
}

// SendNotFoundResponse sends error response with custom parameters
func SendNotFoundResponse(ctx *gin.Context, message, details string) {
	SendErrorResponse(
		ctx,
		http.StatusNotFound,
		ModuleTypeDatabase,
		message,
		details,
	)
}

// SendDataBaseErrorResponse sends standardized database error response
func SendDataBaseErrorResponse(ctx *gin.Context, message, details string) {
	SendErrorResponse(
		ctx,
		http.StatusInternalServerError,
		ModuleTypeDatabase,
		message,
		details,
	)
}

// SendValidationErrorResponse sends standardized validation error response
func SendValidationErrorResponse(ctx *gin.Context, message, details string) {
	SendErrorResponse(
		ctx,
		http.StatusBadRequest,
		ModuleTypeValidation,
		message,
		details,
	)
}

// SendSuccessWithoutData  send successful response without data
func SendSuccessWithoutData(ctx *gin.Context, status int) {
	ctx.AbortWithStatus(status)
} // @name SendSuccessWithoutData

// SendSuccess sends successful response with data
func SendSuccess(ctx *gin.Context, status int, data interface{}) {
	ctx.JSON(status, data)
} // @name SendSuccess

// SendListSuccess sends successful paginated list response
func SendListSuccess[T any](ctx *gin.Context, status int, data []T, total int64, size, page *int) {
	ctx.JSON(status, ListResponse[T]{
		Data:  data,
		Total: total,
		Size:  size,
		Page:  page,
	})
}

// ValidateJSONBody validates JSON request body and binds it to the provided struct
func ValidateJSONBody[T any](ctx *gin.Context, req *T) bool {
	if err := ctx.ShouldBindJSON(req); err != nil {
		SendValidationErrorResponse(
			ctx,
			invalidBodyMessage,
			err.Error(),
		)

		return false
	}

	return true
}

// GetUUID validates UUID string format
func GetUUID(ctx *gin.Context) (*string, bool) {
	uuidStr := ctx.Param("uuid")
	if _, err := uuid.Parse(uuidStr); err != nil {
		SendValidationErrorResponse(
			ctx,
			invalidUUIDMessage,
			err.Error(),
		)

		return nil, false
	}

	return &uuidStr, true
}

func GetID(ctx *gin.Context) (*uint64, bool) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		SendValidationErrorResponse(
			ctx,
			invalidIDMessage,
			err.Error(),
		)

		return nil, false
	}

	return &id, true
}

// ValidateMultipartFile validates multipart form data and returns the form if valid
func ValidateMultipartFile(ctx *gin.Context) (*multipart.Form, bool) {
	form, err := ctx.MultipartForm()
	if err != nil {
		SendValidationErrorResponse(
			ctx,
			invalidMultipartMsg,
			err.Error(),
		)

		return nil, false
	}

	return form, true
}

func ConvertFormFileToBytes(ctx *gin.Context) (map[string][]byte, error) {
	filesMap := make(map[string][]byte)
	form, err := ctx.MultipartForm()
	if err != nil {
		SendValidationErrorResponse(
			ctx,
			invalidMultipartMsg,
			err.Error(),
		)
		return nil, err
	}
	files := form.File["files"]
	for _, file := range files {
		src, err := file.Open()
		if err != nil {
			SendErrorResponse(
				ctx,
				http.StatusInternalServerError,
				ModuleTypeValidation,
				"Ошибка открытия файла",
				err.Error(),
			)
			return nil, err
		}
		defer src.Close()

		fileBytes, err := io.ReadAll(src)
		if err != nil {
			SendErrorResponse(
				ctx,
				http.StatusInternalServerError,
				ModuleTypeValidation,
				"Ошибка чтения файла",
				err.Error(),
			)
			return nil, err

		}
		filesMap[file.Filename] = fileBytes
	}

	return filesMap, nil
}
