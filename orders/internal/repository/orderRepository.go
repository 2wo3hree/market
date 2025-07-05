package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"math"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/market/tools/pkg/dbtools"
	errorm "github.com/market/tools/pkg/helpers"

	sq "github.com/n-r-w/squirrel"

	"orders/internal/models"
)

const DefaultRepositoryTimeout = 2 * time.Second

var SelectedColumn = []string{"id", "request_number", "parent_id", "store_id",
	"warehouse_id", "suppliers_id", "update_at", "update_by", "create_at", "create_by",
	"quantity", "total_amount", "status", "description"}

type ordersRepository struct {
	logger *zap.Logger
	dbtools.TxRepository
}

func NewOrderRepository(db dbtools.TxRepository, logger *zap.Logger) OrderRepository {
	return &ordersRepository{
		TxRepository: db,
		logger:       logger,
	}
}

func (o *ordersRepository) Search(ctx context.Context, filters *models.OrderFilter) ([]*models.Order, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)

	defer cancel()
	selectQuery := sq.Select(SelectedColumn...).From("v_orders_with_total")
	if !filters.CreatedFrom.IsZero() {
		if filters.CreatedTo.IsZero() {
			t := time.Now()
			filters.CreatedTo = &t
		}

		selectQuery = selectQuery.Where(
			sq.And{
				sq.GtOrEq{"create_at": *filters.CreatedFrom},
				sq.LtOrEq{"create_at": *filters.CreatedTo},
			},
		)
	}
	if filters.Total_amountFrom != 0 {
		if filters.Total_amountTo == 0 {
			filters.Total_amountTo = math.MaxInt64
		}
		selectQuery = selectQuery.Where(
			sq.And{
				sq.GtOrEq{"total_amount": filters.Total_amountFrom},
				sq.LtOrEq{"total_amount": filters.Total_amountTo},
			},
		)

	}
	if filters.Description != "" {
		selectQuery = selectQuery.Where(sq.Like{"description": "%" + filters.Description + "%"})

	}
	if filters.Status != "" {
		selectQuery = selectQuery.Where(sq.Like{"status": "%" + filters.Status + "%"})

	}
	selectQuery = selectQuery.Limit(filters.GetLimit()).Offset(filters.GetOffset())
	q, a, err := selectQuery.PlaceholderFormat(sq.Dollar).ToSql()
	log.Println(q, a)
	if err != nil {
		return nil, err
	}
	rows, err := o.GetDb(ctxDb).Query(ctxDb, q, a...)
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseMakeQueryError, err)
	}
	defer rows.Close()
	foundOrder := make([]*models.Order, 0)
	ids := make([]int64, 0)
	for rows.Next() {
		order := &models.Order{}
		var (
			ID             sql.NullInt64
			Request_number sql.NullString
			Parent_id      sql.NullInt64
			Store_id       sql.NullInt64
			Warehouse_id   sql.NullInt64
			Suppliers_id   sql.NullInt64
			Updated_at     sql.NullTime
			Updated_by     sql.NullInt32
			Created_at     sql.NullTime
			Created_by     sql.NullInt32
			Quantity       sql.NullInt32
			Total_amount   sql.NullInt64
			Status         sql.NullString
			Description    sql.NullString
		)

		err := rows.Scan(&ID, &Request_number, &Parent_id, &Store_id,
			&Warehouse_id, &Suppliers_id,
			&Updated_at, &Updated_by, &Created_at, &Created_by,
			&Quantity, &Total_amount,
			&Status, &Description)
		if err != nil {
			return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
		}
		order.ID = sqlUnwrapINT64(ID)
		order.Request_number = sqlUnwrapString(Request_number)
		order.Parent_id = sqlUnwrapINT64(Parent_id)
		order.Store_id = sqlUnwrapINT64(Store_id)
		order.Warehouse_id = sqlUnwrapINT64(Warehouse_id)
		order.Suppliers_id = sqlUnwrapINT64(Suppliers_id)
		order.Updated_at = sqlUnWrapTime(Updated_at)
		order.Updated_by = int(sqlUnwrapInt32(Updated_by))
		order.Created_at = sqlUnWrapTime(Created_at)
		order.Created_by = int(sqlUnwrapInt32(Created_by))
		order.Quantity = int(sqlUnwrapInt32(Quantity))
		order.Total_amount = sqlUnwrapINT64(Total_amount)
		order.Status = sqlUnwrapString(Status)
		order.Description = sqlUnwrapString(Description)
		foundOrder = append(foundOrder, order)
		ids = append(ids, order.ID)

	}

	ordersItem, err := o.getItemByIDS(ctx, ids)
	if err != nil {
		return nil, err
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, order := range foundOrder {
		wg.Add(1)
		go func(o *models.Order) {
			defer wg.Done()
			mu.Lock()
			o.OrderItems = ordersItem[o.ID]
			mu.Unlock()
		}(order)
	}
	wg.Wait()

	return foundOrder, nil
}
func (o *ordersRepository) Item(ctx context.Context, req_number string) (*models.Order, error) {
	decodedReqNumber, err := url.QueryUnescape(req_number)
	if err != nil {
		return nil, fmt.Errorf("failed to decode req_number: %w", err)
	}
	clean := strings.TrimSpace(decodedReqNumber)

	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()
	sqlBuilder := sq.Select(SelectedColumn...).From("v_orders_with_total").Where(sq.Eq{"delete_at": nil})

	id, err := strconv.ParseInt(decodedReqNumber, 10, 64)
	if err != nil {
		sqlBuilder = sqlBuilder.Where(sq.Eq{"request_number": clean})
	} else {
		if id < 1 {
			return nil, errorm.Wrap(errorm.StatusItemNotFound, err)

		}
		sqlBuilder = sqlBuilder.Where(sq.Eq{"id": id})
	}
	q, a, err := sqlBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}
	row := o.TxRepository.GetDb(ctxDb).QueryRow(ctxDb, q, a...)
	order := &models.Order{}
	var (
		ID             sql.NullInt64
		Request_number sql.NullString
		Parent_id      sql.NullInt64
		Store_id       sql.NullInt64
		Warehouse_id   sql.NullInt64
		Suppliers_id   sql.NullInt64
		Updated_at     sql.NullTime
		Updated_by     sql.NullInt32
		Created_at     sql.NullTime
		Created_by     sql.NullInt32
		Quantity       sql.NullInt32
		Total_amount   sql.NullInt64
		Status         sql.NullString
		Description    sql.NullString
	)

	if err := row.Scan(&ID, &Request_number, &Parent_id, &Store_id,
		&Warehouse_id, &Suppliers_id,
		&Updated_at, &Updated_by, &Created_at, &Created_by,
		&Quantity, &Total_amount,
		&Status, &Description); err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
		}
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	order.ID = sqlUnwrapINT64(ID)
	order.Request_number = sqlUnwrapString(Request_number)
	order.Parent_id = sqlUnwrapINT64(Parent_id)
	order.Store_id = sqlUnwrapINT64(Store_id)
	order.Warehouse_id = sqlUnwrapINT64(Warehouse_id)
	order.Suppliers_id = sqlUnwrapINT64(Suppliers_id)
	order.Updated_at = sqlUnWrapTime(Updated_at)
	order.Updated_by = int(sqlUnwrapInt32(Updated_by))
	order.Created_at = sqlUnWrapTime(Created_at)
	order.Created_by = int(sqlUnwrapInt32(Created_by))
	order.Quantity = int(sqlUnwrapInt32(Quantity))
	order.Total_amount = sqlUnwrapINT64(Total_amount)
	order.Status = sqlUnwrapString(Status)
	order.Description = sqlUnwrapString(Description)
	items, err := o.getOrderItem(ctxDb, int64(order.ID))
	if err != nil {
		return order, err
	}
	order.OrderItems = items
	return order, nil

}
func (o *ordersRepository) Create(ctx context.Context, order *models.Order) (*models.Order, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()
	order.Updated_by = order.Created_by
	q, a, err := sq.Insert("orders").Columns("parent_id", "status",
		"warehouse_id", "suppliers_id", "description",
		"create_at", "update_at", "request_number",
		"create_by", "update_by",
		"quantity", "total_amount", "store_id").
		Values(order.Parent_id, order.Status,
			order.Warehouse_id, order.Suppliers_id, order.Description,
			time.Now(), time.Now(), uuid.New().String(),
			order.Created_by, order.Updated_by, order.Quantity, order.Total_amount, order.Store_id).
		Suffix("RETURNING id, request_number, create_at").
		PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}
	var id int64
	var rqNumb string
	var createTime *time.Time
	err = o.TxRepository.GetDb(ctxDb).QueryRow(ctx, q, a...).Scan(&id, &rqNumb, &createTime)
	if err != nil {
		return nil, err
	}
	order.ID = id
	order.Request_number = rqNumb
	order.Created_at = createTime
	order.Updated_at = createTime
	return order, nil

}

func (o *ordersRepository) Update(ctx context.Context, order *models.Order, reqNumber string) (*models.Order, error) {
	decodedReqNumber, err := url.QueryUnescape(reqNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to decode req_number: %w", err)
	}
	clean := strings.TrimSpace(decodedReqNumber)
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()
	sqlBuilder := sq.Update("orders").Set("parent_id", order.Parent_id).
		Set("status", order.Status).
		Set("warehouse_id", order.Warehouse_id).
		Set("suppliers_id", order.Suppliers_id).
		Set("description", order.Description).
		Set("update_at", time.Now()).
		Set("update_by", order.Updated_by).
		Set("quantity", order.Quantity).
		Set("total_amount", order.Total_amount).
		Set("store_id", order.Store_id)
	id, err := strconv.ParseInt(clean, 10, 64)
	if err != nil {
		sqlBuilder = sqlBuilder.Where("request_number = ?", clean)
	} else {
		if id < 1 {
			return nil, errorm.Wrap(errorm.StatusItemNotFound, err)

		}
		sqlBuilder = sqlBuilder.Where("id = ?", id)
	}
	q, a, err := sqlBuilder.Suffix("RETURNING id, request_number, update_at").
		PlaceholderFormat(sq.Dollar).ToSql()
	var returningID int64
	var request_number string
	var created_at *time.Time
	err = o.TxRepository.GetDb(ctxDb).QueryRow(ctxDb, q, a...).Scan(&returningID, &request_number, &created_at)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
	}
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)

	}
	order.ID = returningID
	order.Request_number = request_number
	order.Created_at = created_at
	return order, nil
}
func (o *ordersRepository) Delete(ctx context.Context, req_number string, userID int) (int, error) {
	decodedReqNumber, err := url.QueryUnescape(req_number)
	if err != nil {
		return 0, fmt.Errorf("failed to decode req_number: %w", err)
	}
	clean := strings.TrimSpace(decodedReqNumber)
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()
	sqlBuilder := sq.Update("orders").
		Set("delete_at", time.Now()).
		Set("delete_by", userID)
	id, err := strconv.ParseInt(clean, 10, 64)
	if err != nil {
		sqlBuilder = sqlBuilder.Where(sq.Eq{"request_number": decodedReqNumber})
	} else {
		if id < 1 {
			return 0, errorm.Wrap(errorm.StatusItemNotFound, err)

		}
		sqlBuilder = sqlBuilder.Where(sq.Eq{"id": id})
	}
	q, a, err := sqlBuilder.Suffix("RETURNING id").PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return 0, errorm.Wrap(errorm.StatusDatabaseBuildQueryError, err)
	}

	var returningID int64
	err = o.GetDb(ctxDb).QueryRow(ctxDb, q, a...).Scan(&returningID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, errorm.Wrap(errorm.StatusItemNotFound, err)
		}
	}

	if err != nil {

		return 0, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}
	errCh := make(chan error, 1)

	go func() {

		_, err = o.deleteByOrderID(ctxDb, int(returningID), userID)
		errCh <- err
	}()
	err = <-errCh
	return int(returningID), err
}
