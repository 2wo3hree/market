package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"orders/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
	errorm "github.com/market/tools/pkg/helpers"
	sq "github.com/n-r-w/squirrel"
)

func (o *ordersRepository) CreateOrderItems(ctx context.Context, items []*models.OrderItem, reqNumber string) ([]*models.OrderItem, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()
	order, err := o.Item(ctxDb, reqNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
		}
		return nil, err
	}
	sqlBuiler := sq.Insert("order_item").Columns("order_id", "products_id", "quantity",
		"unit_price", "old_uni_price", "total_price", "discount_ratio",
		"status", "description", "Idempotency_key",
		"create_at", "create_by", "update_at", "update_by")
	for _, item := range items {
		var totalPrice int64
		if item.Discount_ratio != 0 {
			totalPrice = item.Unit_price * int64(item.Quantity) * item.Discount_ratio / 100
		} else {
			totalPrice = item.Unit_price * int64(item.Quantity)
		}
		sqlBuiler = sqlBuiler.Values(
			order.ID, item.Products_id, item.Quantity,
			item.Unit_price, item.Old_uni_price, totalPrice, item.Discount_ratio,
			item.Status, item.Description, item.Idempotency_key,
			time.Now(), item.Create_by, time.Now(), item.Update_by,
		)
	}
	q, a, err := sqlBuiler.Suffix("RETURNING id, total_price, create_at").PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		log.Println(err)

		return nil, err
	}
	rows, err := o.TxRepository.GetDb(ctxDb).Query(ctxDb, q, a...)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	defer rows.Close()
	result := make([]*models.OrderItem, 0, len(items))
	for rows.Next() {
		var id int64
		var total_price int64
		var create_at time.Time
		if err := rows.Scan(&id, &total_price, &create_at); err != nil {
			log.Println(err)
			return nil, err
		}
		result = append(result, &models.OrderItem{
			ID:          id,
			Total_price: total_price,
			Create_at:   &create_at,
			Update_at:   &create_at,
		})
	}
	return result, nil
}
func (o *ordersRepository) DeleteOrderItem(ctx context.Context, itemID, userID int64) error {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()
	q, a, err := sq.Update("order_item").
		Set("delete_at", time.Now()).Set("delete_by", userID).Where(sq.Eq{"id": itemID}).
		PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return err
	}
	res, err := o.TxRepository.GetDb(ctxDb).Exec(ctxDb, q, a...)
	if err != nil {
		return err
	}
	rowsAffected := res.RowsAffected()
	if rowsAffected == 0 {
		return errorm.Wrap(errorm.StatusItemNotFound, fmt.Errorf("no rows in result set"))
	}

	return nil
}

func (o *ordersRepository) UpdateOrderItem(ctx context.Context, item *models.OrderItem, id int64) (*models.OrderItem, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()
	oldItem, err := o.getItem(ctx, id)
	if err != nil {
		oldItem = nil
	}
	sqlBuilder := sq.Update("order_item").
		Set("order_id", item.Order_id).Set("products_id", item.Products_id).
		Set("quantity", item.Quantity).
		Set("unit_price", item.Unit_price).
		Set("old_uni_price", item.Old_uni_price).
		Set("discount_ratio", item.Discount_ratio).
		Set("status", item.Status).Set("description", item.Description).
		Set("Idempotency_key", item.Idempotency_key).
		Set("update_at", time.Now()).Set("update_by", item.Update_by)
	total := totalChecker(item, oldItem)
	if total != 0 {
		sqlBuilder = sqlBuilder.Set("total_price", total)
	}
	q, a, err := sqlBuilder.PlaceholderFormat(sq.Dollar).Suffix("RETURNING total_price, update_at").ToSql()
	var update_at *time.Time
	var scnTotalPrice int64
	err = o.TxRepository.GetDb(ctxDb).QueryRow(ctxDb, q, a...).Scan(&scnTotalPrice, &update_at)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
	}
	if err != nil {

		return nil, err
	}
	item.Update_at = update_at
	item.Total_price = scnTotalPrice
	return item, nil
}

func (o *ordersRepository) getOrderItem(ctx context.Context, order_id int64) ([]*models.OrderItem, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()
	result := make([]*models.OrderItem, 0)
	q, a, err := sq.Select("id", "order_id", "products_id", "quantity",
		"unit_price", "old_uni_price", "total_price", "discount_ratio",
		"status", "description", "Idempotency_key",
		"create_at", "create_by", "update_at", "update_by").From("order_item").
		PlaceholderFormat(sq.Dollar).Where(sq.Eq{"order_id": order_id}).
		Where(sq.Eq{"delete_at": nil}).ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := o.TxRepository.GetDb(ctxDb).Query(ctxDb, q, a...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id              sql.NullInt64
			order_id        sql.NullInt64
			products_id     sql.NullInt64
			quantity        sql.NullInt32
			unit_price      sql.NullInt64
			old_uni_price   sql.NullInt64
			total_price     sql.NullInt64
			discount_ratio  sql.NullInt64
			status          sql.NullString
			description     sql.NullString
			Idempotency_key sql.NullString
			create_at       sql.NullTime
			create_by       sql.NullInt32
			update_at       sql.NullTime
			update_by       sql.NullInt32
		)
		if err := rows.Scan(&id, &order_id, &products_id, &quantity, &unit_price, &old_uni_price,
			&total_price, &discount_ratio, &status, &description, &Idempotency_key,
			&create_at, &create_by, &update_at, &update_by); err != nil {
			return nil, err
		}
		result = append(result, &models.OrderItem{
			ID: sqlUnwrapINT64(id), Order_id: sqlUnwrapINT64(order_id),
			Products_id: sqlUnwrapINT64(products_id), Quantity: int(sqlUnwrapInt32(quantity)),
			Unit_price:    int64(sqlUnwrapINT64(unit_price)),
			Old_uni_price: int64(sqlUnwrapINT64(old_uni_price)), Total_price: sqlUnwrapINT64(total_price),
			Discount_ratio: sqlUnwrapINT64(discount_ratio), Status: sqlUnwrapString(status),
			Description: sqlUnwrapString(description), Idempotency_key: sqlUnwrapString(Idempotency_key),
			Create_at: sqlUnWrapTime(create_at), Create_by: int(sqlUnwrapInt32(create_by)),
			Update_at: sqlUnWrapTime(update_at), Update_by: int(sqlUnwrapInt32(update_by)),
		})

	}
	return result, nil
}
func (o *ordersRepository) deleteByOrderID(ctx context.Context, order_id int, userID int) ([]int64, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()
	result := make([]int64, 0)
	q, a, err := sq.Update("order_item").Set("delete_at", time.Now()).Set("delete_by", userID).
		Where(sq.Eq{"order_id": order_id}).Suffix("RETURNING id").PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := o.TxRepository.GetDb(ctxDb).Query(ctxDb, q, a...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		err := rows.Scan(&id)
		if err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, nil
}
func (o *ordersRepository) getItemByIDS(ctx context.Context, ids []int64) (map[int64][]*models.OrderItem, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()
	sqlBuilder := sq.Select("id", "order_id", "products_id", "quantity",
		"unit_price", "old_uni_price", "total_price", "discount_ratio",
		"status", "description", "Idempotency_key",
		"create_at", "create_by", "update_at", "update_by").From("order_item")

	q, a, err := sqlBuilder.Where(sq.Eq{"order_id": ids}).Where(sq.Eq{"delete_at": nil}).
		PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := o.TxRepository.GetDb(ctxDb).Query(ctxDb, q, a...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[int64][]*models.OrderItem)

	for rows.Next() {
		var (
			id              sql.NullInt64
			order_id        sql.NullInt64
			products_id     sql.NullInt64
			quantity        sql.NullInt32
			unit_price      sql.NullInt64
			old_uni_price   sql.NullInt64
			total_price     sql.NullInt64
			discount_ratio  sql.NullInt64
			status          sql.NullString
			description     sql.NullString
			Idempotency_key sql.NullString
			create_at       sql.NullTime
			create_by       sql.NullInt32
			update_at       sql.NullTime
			update_by       sql.NullInt32
		)
		if err := rows.Scan(&id, &order_id, &products_id, &quantity, &unit_price, &old_uni_price,
			&total_price, &discount_ratio, &status, &description, &Idempotency_key,
			&create_at, &create_by, &update_at, &update_by); err != nil {
			return nil, err
		}
		orderItem := &models.OrderItem{
			ID: sqlUnwrapINT64(id), Order_id: sqlUnwrapINT64(order_id),
			Products_id: sqlUnwrapINT64(products_id), Quantity: int(sqlUnwrapInt32(quantity)),
			Unit_price:    int64(sqlUnwrapINT64(unit_price)),
			Old_uni_price: int64(sqlUnwrapINT64(old_uni_price)), Total_price: sqlUnwrapINT64(total_price),
			Discount_ratio: sqlUnwrapINT64(discount_ratio), Status: sqlUnwrapString(status),
			Description: sqlUnwrapString(description), Idempotency_key: sqlUnwrapString(Idempotency_key),
			Create_at: sqlUnWrapTime(create_at), Create_by: int(sqlUnwrapInt32(create_by)),
			Update_at: sqlUnWrapTime(update_at), Update_by: int(sqlUnwrapInt32(update_by)),
		}
		orderID := orderItem.Order_id
		result[orderID] = append(result[orderID], orderItem)
	}
	return result, nil
}
func (o *ordersRepository) getItem(ctx context.Context, itemID int64) (*models.OrderItem, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()
	q, a, err := sq.Select("id", "order_id", "products_id", "quantity",
		"unit_price", "old_uni_price", "total_price", "discount_ratio",
		"status", "description", "Idempotency_key",
		"create_at", "create_by", "update_at", "update_by").From("order_item").
		Where(sq.Eq{"id": itemID}).Where(sq.Eq{"delete_at": nil}).
		PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}
	var (
		id              sql.NullInt64
		order_id        sql.NullInt64
		products_id     sql.NullInt64
		quantity        sql.NullInt32
		unit_price      sql.NullInt64
		old_uni_price   sql.NullInt64
		total_price     sql.NullInt64
		discount_ratio  sql.NullInt64
		status          sql.NullString
		description     sql.NullString
		Idempotency_key sql.NullString
		create_at       sql.NullTime
		create_by       sql.NullInt32
		update_at       sql.NullTime
		update_by       sql.NullInt32
	)
	err = o.TxRepository.GetDb(ctxDb).QueryRow(ctxDb, q, a...).Scan(
		&id, &order_id, &products_id, &quantity, &unit_price, &old_uni_price,
		&total_price, &discount_ratio, &status, &description, &Idempotency_key,
		&create_at, &create_by, &update_at, &update_by,
	)
	if err != nil {
		return nil, err
	}
	orderItem := &models.OrderItem{
		ID: sqlUnwrapINT64(id), Order_id: sqlUnwrapINT64(order_id),
		Products_id: sqlUnwrapINT64(products_id), Quantity: int(sqlUnwrapInt32(quantity)),
		Unit_price:    int64(sqlUnwrapINT64(unit_price)),
		Old_uni_price: int64(sqlUnwrapINT64(old_uni_price)), Total_price: sqlUnwrapINT64(total_price),
		Discount_ratio: sqlUnwrapINT64(discount_ratio), Status: sqlUnwrapString(status),
		Description: sqlUnwrapString(description), Idempotency_key: sqlUnwrapString(Idempotency_key),
		Create_at: sqlUnWrapTime(create_at), Create_by: int(sqlUnwrapInt32(create_by)),
		Update_at: sqlUnWrapTime(update_at), Update_by: int(sqlUnwrapInt32(update_by)),
	}
	return orderItem, nil
}
