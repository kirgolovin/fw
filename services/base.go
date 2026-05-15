package services

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/kirgolovin/fw/database"
	"github.com/kirgolovin/fw/logger"
	"github.com/kirgolovin/fw/utils"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

// BaseService Реализует общие CRUD-операции (Create, Read(Get), Update, Delete)
type BaseService[Req InputModel[Entity, ID], Entity any, ID comparable] struct {
	repo database.IRepository[Entity, ID]
	name string
	log  *slog.Logger
}

func NewBaseService[Req InputModel[Entity, ID], Entity any, ID comparable](
	repo database.IRepository[Entity, ID],
	name string,
	logger *slog.Logger,
) *BaseService[Req, Entity, ID] {
	return &BaseService[Req, Entity, ID]{
		repo: repo,
		name: name,
		log:  logger,
	}
}

func (svc *BaseService[Req, Entity, ID]) Get(ctx context.Context, id ID) (*Entity, error) {
	var op = svc.name + ".Get"
	tracer := otel.Tracer(svc.name)
	ctx, span := tracer.Start(ctx, op)
	span.SetAttributes(
		attribute.String("entity.id", toString(id)),
		attribute.String("trace_id", utils.GetReqID(ctx)),
	)
	defer span.End()

	log := logger.WithTrace(ctx, svc.log).With(
		slog.String("op", op),
		slog.Any("id", id),
	)
	log.Info("get entity")

	return svc.repo.FindByID(ctx, id)
}

func (svc *BaseService[Req, Entity, ID]) Create(ctx context.Context, input Req) (*Entity, error) {
	var op = svc.name + ".Create"
	tracer := otel.Tracer(svc.name)
	ctx, span := tracer.Start(ctx, op)
	defer span.End()

	log := logger.WithTrace(ctx, svc.log).With(
		slog.String("op", op),
	)

	if err := input.Validate(); err != nil {
		log.Error("validate error", err)

		return nil, err
	}

	model := input.ToModel()

	if err := svc.repo.Create(ctx, model); err != nil {
		log.Error("create error", err)
		return nil, err
	}

	return model, nil
}

func (svc *BaseService[Req, Entity, ID]) Update(ctx context.Context, input Req) (*Entity, error) {
	var op = svc.name + ".Update"
	tracer := otel.Tracer(svc.name)
	ctx, span := tracer.Start(ctx, op)
	defer span.End()

	log := logger.WithTrace(ctx, svc.log).With(
		slog.String("op", op),
	)

	if err := input.Validate(); err != nil {
		log.Error("validate error", err)

		return nil, err
	}

	log.Info("update entity")

	model := input.ToModel()

	if err := svc.repo.Update(ctx, model); err != nil {
		log.Error("update error", err)
		return nil, err
	}

	return model, nil
}

func (svc *BaseService[Req, Entity, ID]) Delete(ctx context.Context, id ID) error {
	var op = svc.name + ".Delete"
	tracer := otel.Tracer(svc.name)
	ctx, span := tracer.Start(ctx, op)
	span.SetAttributes(
		attribute.String("entity.id", toString(id)),
		attribute.String("trace_id", utils.GetReqID(ctx)),
	)
	defer span.End()

	log := logger.WithTrace(ctx, svc.log).With(
		slog.String("op", op),
		slog.Any("id", id),
	)
	log.Info("delete entity")

	return svc.repo.Delete(ctx, id)
}

func (svc *BaseService[Req, Entity, ID]) List(ctx context.Context, queryParam database.QueryParam) ([]Entity, int64, error) {
	var op = svc.name + ".List"
	tracer := otel.Tracer(svc.name)
	ctx, span := tracer.Start(ctx, op)
	span.SetAttributes(
		attribute.String("page", fmt.Sprintf("%v", queryParam.Page)),
		attribute.String("page_size", fmt.Sprintf("%v", queryParam.Size)),
		attribute.String("trace_id", utils.GetReqID(ctx)),
	)
	defer span.End()

	log := logger.WithTrace(ctx, svc.log).With(
		slog.String("op", op),
	)
	log.Info("list entities")
	var offset int
	if queryParam.Page != nil && queryParam.Size != nil && *queryParam.Page > 0 && *queryParam.Size > 0 {
		offset = (*queryParam.Page - 1) * *queryParam.Size
	}
	all, err := svc.repo.FindAll(ctx, queryParam.Filters, &queryParam.Sorts, queryParam.Size, &offset)
	if err != nil {
		return nil, 0, err
	}
	count, err := svc.repo.Count(ctx, queryParam.Filters)
	if err != nil {
		return nil, 0, err
	}

	return all, count, nil
}
