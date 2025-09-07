package orderrepo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"wbtest/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	findByUIDQuery               = "SELECT * FROM orders WHERE order_uid = @order_uid LIMIT 1"
	baseGetOrdersQuery           = "SELECT * FROM orders WHERE true"
	baseGetOrdersTotalCountQuery = "SELECT COUNT(order_uid) FROM orders WHERE true"
)

var (
	NotFoundErr       = errors.New("order not fount")
	orderCreateNilErr = errors.New("orderrepo.Create(): order is empty")
)

type db interface {
	Conn() *pgxpool.Pool
}

type Options struct {
	DB db
}

type Repo struct {
	db db
}

type GetAllFilters struct {
	DateCreated *time.Time
}

func New(o *Options) *Repo {
	return &Repo{db: o.DB}
}

func (r *Repo) Create(ctx context.Context, order *model.Order) error {
	if order == nil {
		return orderCreateNilErr
	}

	args := pgx.NamedArgs{
		"order_uid":          order.OrderUID,
		"track_number":       order.TrackNumber,
		"entry":              order.Entry,
		"locale":             order.Locale,
		"internal_signature": order.InternalSignature,
		"customer_id":        order.CustomerID,
		"delivery_service":   order.DeliveryService,
		"shardkey":           order.Shardkey,
		"sm_id":              order.SmID,
		"date_created":       order.DateCreated,
		"oof_shard":          order.OofShard,
	}

	deliveryJSON, err := json.Marshal(order.Delivery)
	if err != nil {
		return fmt.Errorf("orderrepo.Create(): failed to marshal delivery: %w", err)
	}
	args["delivery"] = deliveryJSON

	paymentJSON, err := json.Marshal(order.Payment)
	if err != nil {
		return fmt.Errorf("orderrepo.Create(): failed to marshal payment: %w", err)
	}
	args["payment"] = paymentJSON

	if len(order.Items) > 0 {
		itemsJSON, err := json.Marshal(order.Items)
		if err != nil {
			return fmt.Errorf("orderrepo.Create(): failed to marshal items: %w", err)
		}

		args["items"] = itemsJSON
	}

	insertColumns := make([]string, 0, len(args))
	valueColumns := make([]string, 0, len(args))

	for key, _ := range args {
		insertColumns = append(insertColumns, key)
		valueColumns = append(valueColumns, "@"+key)
	}

	query := `
		INSERT INTO orders (` + strings.Join(insertColumns, ",") + `)
		VALUES (` + strings.Join(valueColumns, ",") + `)
	`
	_, err = r.db.Conn().Exec(ctx, query, args)
	if err != nil {
		return err
	}

	return nil
}

func (r *Repo) FindByForUID(ctx context.Context, uid string) (*model.Order, error) {
	args := pgx.NamedArgs{"order_uid": uid}
	var order model.Order
	if err := r.db.Conn().QueryRow(ctx, findByUIDQuery, args).Scan(
		&order.OrderUID,
		&order.TrackNumber,
		&order.Entry,
		&order.Delivery,
		&order.Payment,
		&order.Items,
		&order.Locale,
		&order.InternalSignature,
		&order.CustomerID,
		&order.DeliveryService,
		&order.Shardkey,
		&order.SmID,
		&order.DateCreated,
		&order.OofShard,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, NotFoundErr
		}

		return nil, fmt.Errorf("orderrepo.FindByForUID(): %w", err)
	}

	return &order, nil
}

func (r *Repo) GetAll(ctx context.Context, filters *GetAllFilters) ([]model.Order, error) {
	totalCount, err := r.getOrdersTotalCount(ctx, filters)
	if err != nil {
		return nil, fmt.Errorf("orderrepo.GetAll(): %w", err)
	}

	if totalCount < 1 {
		return []model.Order{}, nil
	}

	orders, err := r.getOrders(ctx, filters, totalCount)
	if err != nil {
		return nil, fmt.Errorf("orderrepo.GetAll(): %w", err)
	}

	return orders, nil
}

func (r *Repo) getOrdersTotalCount(ctx context.Context, filters *GetAllFilters) (int64, error) {
	args := pgx.NamedArgs{}
	query := baseGetOrdersTotalCountQuery
	if filters.DateCreated != nil {
		query = fmt.Sprintf("%s %s", baseGetOrdersTotalCountQuery, "AND date_created >= @date_created AND date_created < @date_created + INTERVAL '1 day'")
		args["date_created"] = *filters.DateCreated
	}

	var totalCount int64
	if err := r.db.Conn().QueryRow(ctx, query, args).Scan(&totalCount); err != nil {
		return totalCount, fmt.Errorf("orderrepo.getOrdersTotalCount(): %w", err)
	}

	return totalCount, nil
}

func (r *Repo) getOrders(ctx context.Context, filters *GetAllFilters, limit int64) ([]model.Order, error) {
	args := pgx.NamedArgs{}
	query := baseGetOrdersQuery
	if filters.DateCreated != nil {
		query = fmt.Sprintf("%s %s", query, "AND date_created >= @date_created AND date_created < @date_created + INTERVAL '1 day'")
		args["date_created"] = *filters.DateCreated
	}

	rows, err := r.db.Conn().Query(ctx, query, args)
	if err != nil {
		return nil, fmt.Errorf("orderrepo.getOrders(): %w", err)
	}
	defer rows.Close()

	orders := make([]model.Order, 0, limit)
	for rows.Next() {
		var order model.Order
		if err := rows.Scan(
			&order.OrderUID,
			&order.TrackNumber,
			&order.Entry,
			&order.Delivery,
			&order.Payment,
			&order.Items,
			&order.Locale,
			&order.InternalSignature,
			&order.CustomerID,
			&order.DeliveryService,
			&order.Shardkey,
			&order.SmID,
			&order.DateCreated,
			&order.OofShard,
		); err != nil {
			log.Printf("orderrepo.getOrders(): scan err: %v", err)
			continue
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("orderrepo.getOrders(): %w", err)
	}

	return orders, nil
}
