package database

import (
	"context"
	"errors"
	"reflect"
	"strings"

	"github.com/kirgolovin/fw/utils"
	"gorm.io/gorm"
)

var (
	ErrRecordNotFound = errors.New("запись не найдена")
)

// IRepository базовый интерфейс репозитория с generic-типами
type IRepository[T any, K comparable] interface {
	FindByID(ctx context.Context, id K) (*T, error)
	FindOne(ctx context.Context, filters []Filter) (*T, error)
	FindAll(ctx context.Context, filters []Filter, sorts *[]Sort, limit, offset *int) ([]T, error)
	Count(ctx context.Context, filters []Filter) (int64, error)
	Create(ctx context.Context, entity *T) error
	CreateOrUpdate(ctx context.Context, entity *T) error
	BatchCreate(ctx context.Context, entities []T) error
	Update(ctx context.Context, entity *T) error
	Delete(ctx context.Context, id K) error
}

// BaseRepository базовая реализация репозитория
type BaseRepository[T any, K comparable] struct {
	dbRead   *gorm.DB
	dbWrite  *gorm.DB
	idField  string
	preloads []string
	joins    []string
}

func NewBaseRepository[T any, K comparable](dbRead, dbWrite *gorm.DB, idField string) *BaseRepository[T, K] {
	return &BaseRepository[T, K]{
		dbRead:  dbRead,
		dbWrite: dbWrite,
		idField: strings.ToUpper(idField),
	}
}

// WithPreloads добавляет предзагружаемые отношения к репозиторию
func (r *BaseRepository[T, K]) WithPreloads(preloads ...string) *BaseRepository[T, K] {
	return &BaseRepository[T, K]{
		dbRead:   r.dbRead,
		dbWrite:  r.dbWrite,
		idField:  r.idField,
		preloads: preloads,
		joins:    r.joins,
	}
}

func (r *BaseRepository[T, K]) WithJoins(joins ...string) *BaseRepository[T, K] {
	return &BaseRepository[T, K]{
		dbRead:   r.dbRead,
		dbWrite:  r.dbWrite,
		idField:  r.idField,
		preloads: r.preloads,
		joins:    joins,
	}
}

// FindByID поиск сущности по ID
func (r *BaseRepository[T, K]) FindByID(ctx context.Context, id K) (*T, error) {
	var entity T
	query := r.dbRead.WithContext(ctx).Model(entity).Where(r.idField+" = ?", id)
	query = r.applyPreloads(query)

	err := query.First(&entity).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRecordNotFound
	}

	return &entity, err
}

// FindOne поиск одной сущности по фильтрам
func (r *BaseRepository[T, K]) FindOne(ctx context.Context, filters []Filter) (*T, error) {
	var entity T

	query := r.dbRead.WithContext(ctx).Model(&entity)
	query = r.applyJoins(query)
	query = r.applyPreloads(query)
	query = r.ApplyFilters(query, filters)

	err := query.First(&entity).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRecordNotFound
	}

	return &entity, err
}

// FindAll поиск всех сущностей с фильтрами, сортировкой и пагинацией
func (r *BaseRepository[T, K]) FindAll(ctx context.Context, filters []Filter, sorts *[]Sort, limit, offset *int) ([]T, error) {
	var (
		entity   T
		entities []T
		err      error
	)

	query := r.dbRead.WithContext(ctx).Model(entity)
	query = r.applyJoins(query)
	query = r.applyPreloads(query)
	query = r.ApplyFilters(query, filters)
	query = r.ApplySort(query, sorts)
	query = r.ApplyLimitOffset(query, limit, offset)

	if err = query.Find(&entities).Error; err != nil {
		return nil, err
	}

	return entities, nil
}

// Count подсчет количества сущностей по фильтрам
func (r *BaseRepository[T, K]) Count(ctx context.Context, filters []Filter) (int64, error) {
	var (
		entity T
		count  int64
	)
	query := r.dbRead.WithContext(ctx).Model(entity)
	query = r.applyJoins(query)
	query = r.applyPreloads(query)
	query = r.ApplyFilters(query, filters)

	err := query.Count(&count).Error
	return count, err
}

func (r *BaseRepository[T, K]) Create(ctx context.Context, entity *T) error {
	return r.dbWrite.WithContext(ctx).Create(entity).Error
}

// CreateOrUpdate создает или обновляет сущность
func (r *BaseRepository[T, K]) CreateOrUpdate(ctx context.Context, entity *T) error {
	// Получаем значение ID через рефлексию
	val := reflect.ValueOf(entity).Elem()
	idField := val.FieldByName(r.idField)

	if !idField.IsValid() {
		return errors.New("сущность не имеет поля " + r.idField)
	}

	id := idField.Interface()

	// Проверяем существование записи
	var existing T
	err := r.dbWrite.WithContext(ctx).Where(r.idField+" = ?", id).First(&existing).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Создаем новую запись
		return r.dbWrite.WithContext(ctx).Create(entity).Error
	} else if err != nil {
		return err
	}

	// Обновляем существующую запись
	return r.dbWrite.WithContext(ctx).Model(entity).Where(r.idField+" = ?", id).Updates(entity).Error
}

// BatchCreate пакетное создание сущностей
func (r *BaseRepository[T, K]) BatchCreate(ctx context.Context, entities []T) error {
	if len(entities) == 0 {
		return nil
	}
	return r.dbWrite.WithContext(ctx).Create(&entities).Error
}

func (r *BaseRepository[T, K]) Update(ctx context.Context, entity *T) error {
	// Получаем значение ID через рефлексию
	val := reflect.ValueOf(entity).Elem()
	idField := val.FieldByName(r.idField)

	if !idField.IsValid() {
		return errors.New("сущность не имеет поля " + r.idField)
	}

	id := idField.Interface()

	result := r.dbWrite.WithContext(ctx).
		Model(entity).
		Where(r.idField+" = ?", id).
		Updates(entity)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrRecordNotFound
	}
	return nil
}

func (r *BaseRepository[T, K]) Delete(ctx context.Context, id K) error {
	var entity T
	result := r.dbWrite.WithContext(ctx).
		Where(r.idField+" = ?", id).
		Delete(&entity)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrRecordNotFound
	}

	return nil
}

func (r *BaseRepository[T, K]) ApplyFilters(query *gorm.DB, filters []Filter) *gorm.DB {
	if len(filters) == 0 {
		return query
	}
	realNameFields := r.GetRealNameFields(query)

	for _, filter := range filters {
		fieldName := filter.Field
		// Если есть маппинг полей, используем его
		if mapped, ok := realNameFields[strings.ToLower(filter.Field)]; ok {
			fieldName = mapped
		}
		switch filter.Operator {
		case OperatorIsNull:
			query = query.Where(fieldName + " IS NULL")
		case OperatorIsNotNull:
			query = query.Where(fieldName + " IS NOT NULL")
		default:
			// Для всех остальных операторов используем прямое подставление
			query = query.Where(fieldName+" "+string(filter.Operator)+" ?", filter.Value)
		}
	}

	return query
}

func (r *BaseRepository[T, K]) ApplySort(query *gorm.DB, sorts *[]Sort) *gorm.DB {
	if sorts == nil {
		return query
	}

	realNameFields := r.GetRealNameFields(query)
	for _, sort := range *sorts {
		fieldName := sort.Field
		if mapped, ok := realNameFields[strings.ToLower(sort.Field)]; ok {
			fieldName = mapped
		}
		if sort.Field != "" && sort.Order != "" {
			query = query.Order(fieldName + " " + strings.ToUpper(string(sort.Order)))
		}
	}

	return query
}

func (r *BaseRepository[T, K]) ApplyLimitOffset(query *gorm.DB, limit, offset *int) *gorm.DB {
	if limit != nil && offset != nil {
		query = query.Offset(*offset).Limit(*limit)
	}

	return query
}

func (r *BaseRepository[T, K]) GetRealNameFields(query *gorm.DB) map[string]string {
	var modelInstance interface{}
	realNameFields := make(map[string]string)
	for association := range query.Statement.Preloads {
		// Получаем тип основной модели
		modelType := reflect.TypeOf(query.Statement.Model)
		if modelType.Kind() == reflect.Ptr {
			modelType = modelType.Elem()
		}

		// Находим поле по имени ассоциации
		field, exists := modelType.FieldByName(association)
		if !exists {
			continue
		}

		// Получаем тип поля
		fieldType := field.Type
		if fieldType.Kind() == reflect.Ptr {
			fieldType = fieldType.Elem()
		}

		// Если это слайс, получаем тип элемента
		if fieldType.Kind() == reflect.Slice || fieldType.Kind() == reflect.Array {
			elemType := fieldType.Elem()
			if elemType.Kind() == reflect.Ptr {
				elemType = elemType.Elem()
			}
			// Создаем экземпляр элемента слайса
			modelInstance = reflect.New(elemType).Interface()

		} else {
			// Если это одиночная структура
			modelInstance = reflect.New(fieldType).Interface()

		}
		tags := utils.GetTags(modelInstance)
		for name, tagsValues := range tags {
			filedName := strings.Split(tagsValues["json"], ",")[0]
			if filedName == "-" {
				filedName = tagsValues["field"]
			}
			typeName := utils.GetTypeName(modelInstance)
			realNameFields[strings.ToLower(typeName+"s."+filedName)] = strings.ToLower(typeName) + "s." + utils.CamelToSnake(name)
		}
	}
	tags := utils.GetTags(query.Statement.Model)
	for name, tagsValues := range tags {
		filedName := strings.Split(tagsValues["json"], ",")[0]
		if filedName == "-" {
			filedName = tagsValues["field"]
		}
		typeName := utils.GetTypeName(query.Statement.Model)
		realNameFields[strings.ToLower(filedName)] = strings.ToLower(utils.CamelToSnake(typeName)) + "s." + utils.CamelToSnake(name)
	}

	return realNameFields
}

// applyPreloads применяет предзагрузку к запросу
func (r *BaseRepository[T, K]) applyPreloads(query *gorm.DB) *gorm.DB {
	if r.preloads != nil {
		for _, preload := range r.preloads {
			query = query.Preload(preload)
		}
	}
	return query
}

func (r *BaseRepository[T, K]) applyJoins(query *gorm.DB) *gorm.DB {
	if r.joins != nil {
		for _, join := range r.joins {
			query = query.InnerJoins(join)
		}
	}

	return query
}
