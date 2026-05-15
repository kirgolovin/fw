package database

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

const (
	gormSpanKey       = "opentelemetry:span"
	gormTracerKey     = "opentelemetry:trace"
	gormOperationKey  = "opentelemetry:operation"
	gormDefaultTracer = "gorm"
)

type Tracer struct {
	tracerName string
}

func NewTracer(tracerName string) *Tracer {
	if tracerName == "" {
		tracerName = gormDefaultTracer
	}
	return &Tracer{tracerName: tracerName}
}

func (t *Tracer) Name() string {
	return "opentelemetry_gorm"
}

func (t *Tracer) Initialize(db *gorm.DB) error {
	// Register callbacks for Create operation
	if err := db.Callback().Create().Before("gorm:create").Register(
		"before:create", t.before("create")); err != nil {
		return err
	}
	if err := db.Callback().Create().After("gorm:create").Register(
		"after:create", t.after()); err != nil {
		return err
	}

	// Register callbacks for Query operation
	if err := db.Callback().Query().Before("gorm:query").Register(
		"before:query", t.before("query")); err != nil {
		return err
	}
	if err := db.Callback().Query().After("gorm:query").Register(
		"after:query", t.after()); err != nil {
		return err
	}

	// Register callbacks for Update operation
	if err := db.Callback().Update().Before("gorm:update").Register(
		"before:update", t.before("update")); err != nil {
		return err
	}
	if err := db.Callback().Update().After("gorm:update").Register(
		"after:update", t.after()); err != nil {
		return err
	}

	// Register callbacks for Delete operation
	if err := db.Callback().Delete().Before("gorm:delete").Register(
		"before:delete", t.before("delete")); err != nil {
		return err
	}
	if err := db.Callback().Delete().After("gorm:delete").Register(
		"after:delete", t.after()); err != nil {
		return err
	}

	return nil
}

func (t *Tracer) before(operation string) func(*gorm.DB) {
	return func(tx *gorm.DB) {
		tracer := otel.Tracer(t.tracerName)
		ctx, span := tracer.Start(
			tx.Statement.Context,
			"gorm."+operation,
			trace.WithSpanKind(trace.SpanKindClient),
		)
		span.SetAttributes(
			attribute.String("db.system", tx.Dialector.Name()),
			attribute.String("db.operation", operation),
			attribute.String("db.table", tx.Statement.Table),
		)
		tx.InstanceSet(gormSpanKey, span)
		tx.InstanceSet(gormTracerKey, tracer)
		tx.InstanceSet(gormOperationKey, operation)
		tx.Statement.Context = ctx
	}
}

func (t *Tracer) after() func(*gorm.DB) {
	return func(tx *gorm.DB) {
		val, ok := tx.InstanceGet(gormSpanKey)
		if !ok {
			return
		}

		span, ok := val.(trace.Span)
		if !ok {
			return
		}
		defer span.End()
		defer func() {
			if r := recover(); r != nil {
				span.RecordError(fmt.Errorf("panic: %v", r))
				span.End()
			}
		}()
		fullSQL := t.getFullSQL(tx)
		if fullSQL != "" {
			span.SetAttributes(
				attribute.String("db.statement.complete", fullSQL),
				attribute.Int64("db.rows_affected", tx.RowsAffected),
			)
		}

		if tx.Error != nil {
			span.RecordError(tx.Error)
			span.SetStatus(codes.Error, tx.Error.Error())
		}
	}
}

func (t *Tracer) getFullSQL(tx *gorm.DB) string {
	// Получаем SQL и параметры
	sql := tx.Statement.SQL.String()
	vars := tx.Statement.Vars

	if sql == "" {
		return "" // Возвращаем пустую строку вместо nil
	}

	// Преобразуем параметры в читаемый формат
	var formattedVars []string
	for _, v := range vars {
		formattedVars = append(formattedVars, t.formatValue(v))
	}

	// Вручную подставляем параметры (упрощенный подход)
	// Внимание: это наивная реализация, не для production!
	result := sql
	for i, v := range formattedVars {
		result = strings.Replace(result, "$"+strconv.Itoa(i+1), v, 1)
	}

	return result
}

func (t *Tracer) formatValue(v interface{}) string {
	switch val := v.(type) {
	case nil:
		return "NULL"
	case string:
		return fmt.Sprintf("'%s'", val)
	case *string:
		if val == nil {
			return "NULL"
		}
		return fmt.Sprintf("'%s'", *val)
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", val)
	case *int, *int8, *int16, *int32, *int64,
		*uint, *uint8, *uint16, *uint32, *uint64:
		if val == nil {
			return "NULL"
		}
		return fmt.Sprintf("%d", reflect.ValueOf(val).Elem())
	case float32, float64:
		return fmt.Sprintf("%f", val)
	case *float32, *float64:
		if val == nil {
			return "NULL"
		}
		return fmt.Sprintf("%f", reflect.ValueOf(val).Elem())
	case bool:
		return fmt.Sprintf("%t", val)
	case *bool:
		if val == nil {
			return "NULL"
		}
		return fmt.Sprintf("%t", *val)
	case fmt.Stringer:
		return fmt.Sprintf("'%s'", val.String())
	default:
		// Для неизвестных типов используем %v, но можно добавить логирование
		return fmt.Sprintf("%v", val)
	}
}
