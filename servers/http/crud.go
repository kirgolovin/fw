package http

import (
	"fmt"
	"net/http"
	"reflect"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/kirgolovin/fw/database"
	"github.com/kirgolovin/fw/services"
)

// GenericCRUDController — универсальный контроллер для CRUD операций
type GenericCRUDController[Req services.InputModel[Entity, ID], Entity any, ID comparable] struct {
	Service  services.IService[Req, Entity, ID]
	BasePath string
}

func NewGenericCRUDController[Req services.InputModel[Entity, ID], Entity any, ID comparable](
	service services.IService[Req, Entity, ID],
	basePath string,
) *GenericCRUDController[Req, Entity, ID] {
	return &GenericCRUDController[Req, Entity, ID]{
		Service:  service,
		BasePath: basePath,
	}
}

// parseJSONBodyIntoReq binds JSON into Req. If Req is a pointer type (e.g. *DTO), a non-nil value is allocated first.
func parseJSONBodyIntoReq[Req services.InputModel[Entity, ID], Entity any, ID comparable](c *gin.Context) (req Req, ok bool) {
	var zero Req
	rt := reflect.TypeFor[Req]()
	if rt.Kind() == reflect.Ptr {
		if rt.Elem().Kind() != reflect.Struct {
			SendValidationErrorResponse(c, invalidBodyMessage, "request type must be struct or pointer to struct")
			return zero, false
		}
		v := reflect.New(rt.Elem())
		if err := c.ShouldBindJSON(v.Interface()); err != nil {
			SendValidationErrorResponse(c, invalidBodyMessage, err.Error())
			return zero, false
		}
		return v.Interface().(Req), true
	}
	var buf Req
	if !ValidateJSONBody(c, &buf) {
		return zero, false
	}
	return buf, true
}

// Get Обработчик получения одного элемента
func (ctrl *GenericCRUDController[Req, Entity, ID]) Get(c *gin.Context) {
	var id ID
	if err := bindAndParseID(c, &id); err != nil {
		return
	}
	Project, err := ctrl.Service.Get(c.Request.Context(), id)
	if Project == nil {
		SendNotFoundResponse(c, "Проект не найден", "")

		return
	}

	if err != nil {
		SendDataBaseErrorResponse(c, "Ошибка при получении проекта", err.Error())

		return
	}

	SendSuccess(c, http.StatusOK, Project)
}

// Create Обработчик создания
func (ctrl *GenericCRUDController[Req, Entity, ID]) Create(c *gin.Context) {
	req, ok := parseJSONBodyIntoReq[Req, Entity, ID](c)
	if !ok {
		return
	}

	project, err := ctrl.Service.Create(c.Request.Context(), req)
	if err != nil {
		SendDataBaseErrorResponse(c, "Ошибка при создании изменения", err.Error())

		return
	}

	SendSuccess(c, http.StatusCreated, project)
}

// Update Обработчик обновления
func (ctrl *GenericCRUDController[Req, Entity, ID]) Update(c *gin.Context) {
	var id ID
	if err := bindAndParseID(c, &id); err != nil {
		return
	}
	req, ok := parseJSONBodyIntoReq[Req, Entity, ID](c)
	if !ok {
		return
	}
	req.SetID(id)
	// / TODO проверить ID
	model, err := ctrl.Service.Update(c.Request.Context(), req)
	if err != nil {
		SendDataBaseErrorResponse(c, "Ошибка при обновлении изменения", err.Error())

		return
	}

	SendSuccess(c, http.StatusOK, model)
}

// Delete Обработчик удаления
func (ctrl *GenericCRUDController[Req, Entity, ID]) Delete(c *gin.Context) {
	var id ID
	if err := bindAndParseID(c, &id); err != nil {
		return
	}
	if err := ctrl.Service.Delete(c.Request.Context(), id); err != nil {
		SendDataBaseErrorResponse(c, "Ошибка при удалении изменения", err.Error())

		return
	}
}

// List Обработка списка
func (ctrl *GenericCRUDController[Req, Entity, ID]) List(c *gin.Context) {
	var queryParam database.QueryParam
	if !ValidateJSONBody(c, &queryParam) {
		return
	}

	models, count, err := ctrl.Service.List(c.Request.Context(), queryParam)
	if err != nil {
		SendDataBaseErrorResponse(c, "Ошибка при получении списка изменений", err.Error())
		return
	}

	SendListSuccess(c, http.StatusOK, models, count, queryParam.Size, queryParam.Page)
}

// GetList Обработка списка
func (ctrl *GenericCRUDController[Req, Entity, ID]) GetList(c *gin.Context) {
	queryParam := GetQueryParamFromQueryString(c)

	models, count, err := ctrl.Service.List(c.Request.Context(), queryParam)
	if err != nil {
		SendDataBaseErrorResponse(c, "Ошибка при получении списка изменений", err.Error())
		return
	}

	SendListSuccess(c, http.StatusOK, models, count, queryParam.Size, queryParam.Page)
}

// Вспомогательная функция для парсинга ID из URL
func bindAndParseID[ID comparable](c *gin.Context, id *ID) error {
	param := c.Param("id")
	// Если тип ID — строка, просто присваиваем
	if strID, ok := any(id).(*string); ok {
		*strID = param
		return nil
	}
	// Для других типов нужно их парсить, например, из строки в int
	switch any(id).(type) {
	case *int:
		parsedInt, err := strconv.Atoi(param)
		if err != nil {
			return err
		}
		*any(id).(*int) = parsedInt
		return nil
	case *int64:
		parsedInt64, err := strconv.ParseInt(param, 10, 64)
		if err != nil {
			return err
		}
		*any(id).(*int64) = parsedInt64
		return nil
	case *uint64:
		parsedUint64, err := strconv.ParseUint(param, 10, 64)
		if err != nil {
			return err
		}
		*any(id).(*uint64) = parsedUint64
		return nil
	case *uint:
		parsedUint64, err := strconv.ParseUint(param, 10, 64)
		if err != nil {
			return err
		}
		*any(id).(*uint) = uint(parsedUint64)
		return nil
	default:
		// если тип не обрабатывается, возвращаем ошибку
		return fmt.Errorf("unsupported ID type")
	}
}
