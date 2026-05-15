package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-resty/resty/v2"
	"github.com/kirgolovin/fw/clients/httpclient"
	"github.com/kirgolovin/fw/database"
	"github.com/kirgolovin/fw/logger"
	"github.com/kirgolovin/fw/utils"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

// HttpService Реализует общие CRUD-операции (Create, Read(Get), Update, Delete)
type HttpService[Req InputModel[Entity, ID], Entity any, ID comparable] struct {
	client  *resty.Client
	baseURL string
	name    string
	log     *slog.Logger
}

func NewHttpService[Req InputModel[Entity, ID], Entity any, ID comparable](
	baseURL string,
	name string,
	logger *slog.Logger,
) *HttpService[Req, Entity, ID] {
	client := httpclient.New(httpclient.Config{
		BaseURL:            baseURL,
		PropagateRequestID: true,
	})

	return &HttpService[Req, Entity, ID]{
		client:  client,
		baseURL: baseURL,
		name:    name,
		log:     logger,
	}
}

func (svc *HttpService[Req, Entity, ID]) Get(ctx context.Context, id ID) (*Entity, error) {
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

	entity := new(Entity)
	resp, err := svc.client.R().
		SetContext(ctx).
		SetResult(entity).
		Get(fmt.Sprintf("%s/%s/%v", svc.baseURL, svc.name, id))

	if err := svc.handleResponse(resp, err); err != nil {
		return nil, err
	}

	return entity, nil
}

func (svc *HttpService[Req, Entity, ID]) Create(ctx context.Context, input Req) (*Entity, error) {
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

	entity := new(Entity)
	resp, err := svc.client.R().
		SetContext(ctx).
		SetBody(model).
		SetResult(entity).
		Post(svc.baseURL + "/" + svc.name)

	if err := svc.handleResponse(resp, err); err != nil {
		return nil, err
	}

	// Обновляем entity данными из ответа
	if resp.Result() != nil {
		if result, ok := resp.Result().(*Entity); ok {
			*entity = *result
		}
	}

	return entity, nil
}

func (svc *HttpService[Req, Entity, ID]) Update(ctx context.Context, input Req) (*Entity, error) {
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

	entity := new(Entity)
	resp, err := svc.client.R().
		SetContext(ctx).
		SetBody(model).
		SetResult(entity).
		Put(svc.baseURL + "/" + svc.name)

	if err := svc.handleResponse(resp, err); err != nil {
		return nil, err
	}

	// Обновляем entity данными из ответа
	if resp.Result() != nil {
		if result, ok := resp.Result().(*Entity); ok {
			*entity = *result
		}
	}

	return entity, nil
}

func (svc *HttpService[Req, Entity, ID]) Delete(ctx context.Context, id ID) error {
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
	resp, err := svc.client.R().
		SetContext(ctx).
		Delete(fmt.Sprintf("%s/%s/%v", svc.baseURL, svc.name, id))

	return svc.handleResponse(resp, err)
}

func (svc *HttpService[Req, Entity, ID]) List(ctx context.Context, queryParam database.QueryParam) ([]Entity, int64, error) {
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

	respList := struct {
		Data  []Entity `json:"data"`
		Total int64    `json:"total"`
		Page  *int64   `json:"page"`
		Size  *int64   `json:"size"`
	}{}

	resp, err := svc.client.R().
		SetContext(ctx).
		SetBody(queryParam).
		SetResult(&respList).
		Post(svc.baseURL + "/" + svc.name + "/list")

	if err := svc.handleResponse(resp, err); err != nil {
		return nil, 0, err
	}

	log.Debug("response data",
		slog.Int("data_count", len(respList.Data)),
		slog.Int64("total", respList.Total),
	)

	return respList.Data, respList.Total, nil
}

func (svc *HttpService[Req, Entity, ID]) handleResponse(resp *resty.Response, err error) error {
	if err != nil {
		return err
	}

	if resp.StatusCode() >= 400 {
		switch resp.StatusCode() {
		case http.StatusNotFound:
			return errors.New("не найдено")
		case http.StatusBadRequest:
			return fmt.Errorf("неверный запрос: %s", resp.String())
		case http.StatusUnauthorized:
			return errors.New("неавторизованный доступ")
		case http.StatusForbidden:
			return errors.New("доступ запрещен")
		case http.StatusInternalServerError:
			return errors.New("внутренняя ошибка сервера")
		default:
			return fmt.Errorf("ошибка HTTP %d: %s", resp.StatusCode(), resp.String())
		}
	}

	return nil
}
