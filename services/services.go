package services

import (
	"context"
	"fmt"

	"github.com/kirgolovin/fw/database"
)

type InputModel[Entity any, ID comparable] interface {
	Validate() error
	SetID(ID)
	ToModel() *Entity
}

// IService Определяет стандартные CRUD-операции для любой сущности
type IService[Req InputModel[Entity, ID], Entity any, ID comparable] interface {
	Get(ctx context.Context, id ID) (*Entity, error)
	Create(ctx context.Context, input Req) (*Entity, error)
	Update(ctx context.Context, input Req) (*Entity, error)
	Delete(ctx context.Context, id ID) error
	List(ctx context.Context, queryParam database.QueryParam) ([]Entity, int64, error)
}

// toString Конвертирует ID в строку для целей логирования/телеметрии
func toString(id any) string {
	switch v := id.(type) {
	case string:
		return v
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", v)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", v)
	default:
		return fmt.Sprintf("%v", v)
	}
}
