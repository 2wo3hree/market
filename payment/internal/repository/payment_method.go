package repository

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/market/tools/pkg/dbtools"
	errorm "github.com/market/tools/pkg/helpers"
	sq "github.com/n-r-w/squirrel"

	"payment/internal/model"
)

// paymentMethodRepository структура для сущности платежного метода
type paymentMethodRepository struct {
	dbtools.TxRepository
	logger *zap.Logger
}

// NewPaymentMethodRepository конструктор репозитория сущности
func NewPaymentMethodRepository(db *pgxpool.Pool, logger *zap.Logger) PaymentMethodRepository {
	return &paymentMethodRepository{
		TxRepository: dbtools.NewTxRepository(db),
		logger:       logger,
	}
}

// Search возвращает список найденных по фильтру платежных методов
func (r *paymentMethodRepository) Search(ctx context.Context, filter *model.PaymentMethodsFilter) ([]*model.PaymentMethod, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	sqPsql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	selectQuery := sqPsql.Select("id", "name", "type", "description", "is_active", "created_at",
		"created_by", "updated_at", "updated_by").From("payment_methods").Where(sq.Eq{"deleted_at": nil})

	if filter.Name != "" {
		selectQuery = selectQuery.Where(sq.Like{"name": "%" + filter.Name + "%"})
	}
	if filter.Description != "" {
		selectQuery = selectQuery.Where(sq.Like{"description": "%" + filter.Description + "%"})
	}
	if filter.Type != "" {
		selectQuery = selectQuery.Where(sq.Like{"type": "%" + filter.Type + "%"})
	}
	// фильтруем по is_active только если явно задано (true или false)
	if filter.IsActive {
		selectQuery = selectQuery.Where(sq.Eq{"is_active": true})
	}

	if filter.OrderBy != "" {
		selectQuery = selectQuery.OrderBy(filter.OrderBy)
	}

	// добавляем пагинацию в запрос и преобразуем его в sql формат
	query, args, err := selectQuery.Limit(filter.GetLimit()).Offset(filter.GetOffset()).ToSql()
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseBuildQueryError, err)
	}

	rows, err := r.GetDb(ctxDb).Query(ctxDb, query, args...)
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseMakeQueryError, err)
	}
	defer rows.Close()

	result := make([]*model.PaymentMethod, 0)
	for rows.Next() {
		item := &model.PaymentMethod{}
		if err = rows.Scan(&item.ID, &item.Name, &item.Type, &item.Description, &item.IsActive,
			&item.CreatedAt, &item.CreatedBy, &item.UpdatedAt, &item.UpdatedBy); err != nil {
			return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
		}
		result = append(result, item)
	}

	return result, nil
}

// GetByID возвращает платежный метод по идентификатору
func (r *paymentMethodRepository) GetByID(ctx context.Context, id int64) (*model.PaymentMethod, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	var item model.PaymentMethod

	query := `SELECT id, name, type, description, is_active, created_at, created_by, updated_at, updated_by 
			FROM payment_methods WHERE id=$1 AND deleted_at IS NULL`
	if err := r.GetDb(ctxDb).QueryRow(ctxDb, query, id).Scan(&item.ID, &item.Name, &item.Type, &item.Description,
		&item.IsActive, &item.CreatedAt, &item.CreatedBy, &item.UpdatedAt, &item.UpdatedBy); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
		}
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}
	r.logger.Info("Db", zap.Any("item", item))

	return &item, nil
}

// Create создает новый платежный метод
func (r *paymentMethodRepository) Create(ctx context.Context, item *model.PaymentMethod) (*model.PaymentMethod, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	query := `INSERT INTO payment_methods(name, type, description, is_active, created_by) 
		VALUES($1, $2, $3, $4, $5) RETURNING id, created_at`
	if err := r.GetDb(ctxDb).QueryRow(ctxDb, query, item.Name, item.Type, item.Description, item.IsActive, item.CreatedBy).
		Scan(&item.ID, &item.CreatedAt); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return item, nil
}

// Update редактирует платежный метод
func (r *paymentMethodRepository) Update(ctx context.Context, item *model.PaymentMethod) (*model.PaymentMethod, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	query := `UPDATE payment_methods SET name=$1, type=$2, description=$3, is_active=$4,
		updated_by=$5, updated_at=CURRENT_TIMESTAMP WHERE id=$6 AND deleted_at IS NULL 
		RETURNING updated_at, created_at, created_by`
	if err := r.GetDb(ctxDb).QueryRow(ctxDb, query, item.Name, item.Type, item.Description, item.IsActive,
		item.UpdatedBy, item.ID).Scan(&item.UpdatedAt, &item.CreatedAt, &item.CreatedBy); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return item, nil
}

// Delete soft удаляет платежный метод
func (r *paymentMethodRepository) Delete(ctx context.Context, deletedBy, id int64) (*time.Time, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	var deletedAt time.Time

	query := `UPDATE payment_methods SET deleted_at=CURRENT_TIMESTAMP, deleted_by=$1 
		WHERE id=$2 AND deleted_at IS NULL RETURNING deleted_at`
	if err := r.GetDb(ctxDb).QueryRow(ctxDb, query, deletedBy, id).Scan(&deletedAt); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return &deletedAt, nil
}
