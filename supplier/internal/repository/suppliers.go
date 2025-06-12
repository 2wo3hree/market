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

	"supplier/internal/models"
)

// supplierRepository is structure for supplier entity
type supplierRepository struct {
	dbtools.TxRepository
	logger *zap.Logger
}

// NewSupplierRepository конструктор репозитория сущности
func NewSupplierRepository(db *pgxpool.Pool, logger *zap.Logger) SuppliersRepository {
	return &supplierRepository{
		TxRepository: dbtools.NewTxRepository(db),
		logger:       logger,
	}
}

// TODO: REALISE THE SEARCH BY ADDRESS, DESCRIPTION, (maybe add phones, LON & LAT)
func (br *supplierRepository) Search(ctx context.Context, filter *models.SuppliersFilter) ([]*models.Supplier, error) {
	
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	sqPsql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	// устанавливаем параметры для фильтрации запроса
	sqEq := make(sq.Eq)
	if filter.Address != "" {
		sqEq["address"] = filter.Address
	}

	sqLat := make(sq.Eq)
	if filter.Lat != "" {
		sqLat["lat"] = filter.Lat
	}

	sqLon := make(sq.Eq)
	if filter.Lon != "" {
		sqLon["lon"] = filter.Lon
	}

	sqEq["status"] = filter.Status

	sqNear := make(sq.Like)
	if filter.Name != "" {
		sqNear["Address"] = "%" + filter.Address + "%"
	}
	if filter.Description != "" {
		sqNear["description"] = "%" + filter.Description + "%"
	}

	// строим запрос
	selectQuery := sqPsql.Select(
		"id", 
		"name", 
		"address",
		"phone1",
		"phone2",
		"lat",
		"lon", 
		"status", 
		"description", 
		"created_at",
		"created_by", 
		"updated_at", 
		"updated_by",
	).From("suppliers").Where(sqNear).Where(sqEq).Where(sq.Eq{"deleted_at": nil})

	if filter.OrderBy != "" {
		selectQuery = selectQuery.OrderBy(filter.OrderBy)
	}

	// добавляем пагинацию в запрос и преобразуем его в sql формат
	query, args, err := selectQuery.Limit(filter.GetLimit()).Offset(filter.GetOffset()).ToSql()
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseBuildQueryError, err)
	}

	rows, err := br.GetDb(ctxDb).Query(ctxDb, query, args...)
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseMakeQueryError, err)
	}
	defer rows.Close()

	result := make([]*models.Supplier, 0)
	
	for rows.Next() {
		item := &models.Supplier{}
		if err = rows.Scan(
			&item.Id, 
			&item.Name, 
			&item.Address, 
			&item.Status,
			&item.Description, 
			&item.CreatedAt, 
			&item.CreatedBy, 
			&item.UpdatedAt, 
			&item.UpdatedBy,
			); err != nil {
			return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
		}
		result = append(result, item)
	}

	return result, nil
}

// Item returns supplier by Id
func (br *supplierRepository) Item(ctx context.Context, id int64) (*models.Supplier, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	var item models.Supplier

	query := `SELECT id, name, address, status, description, created_at, created_by, updated_at, updated_by 
			FROM suppliers WHERE id=$1 AND deleted_at IS NULL`
	
	if err := br.GetDb(ctxDb).QueryRow(ctxDb, query, id).Scan(
		&item.Id, 
		&item.Name, 
		&item.Address, 
		&item.Status, 
		&item.Description,
		&item.CreatedAt, 
		&item.CreatedBy, 
		&item.UpdatedAt, 
		&item.UpdatedBy,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
		}

		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	br.logger.Info("Db", zap.Any("item", item))

	return &item, nil
}

// Create new supplier
func (br *supplierRepository) Create(ctx context.Context, item *models.Supplier) (*models.Supplier, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	query := `INSERT INTO suppliers(name, address, status, description, created_by) 
		VALUES($1, $2, $3, $4, $5) RETURNING id, created_at`

	if err := br.GetDb(ctxDb).QueryRow(
		ctxDb, 
		query, 
		item.Name, 
		item.Address, 
		item.Status,
		item.Description, 
		item.CreatedBy,
		).Scan(
			&item.Id, 
			&item.CreatedAt,
		); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return item, nil
}

// Updates the supplier info
func (br *supplierRepository) Update(ctx context.Context, item *models.Supplier) (*models.Supplier, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	query := `UPDATE suppliers SET name=$1, address=$2, status=$3, description=$4,
		updated_by=$5, updated_at=CURRENT_TIMESTAMP WHERE id=$6 AND deleted_at IS NULL 
		RETURNING updated_at, created_at, created_by`
	
	if err := br.GetDb(ctxDb).QueryRow(
	ctxDb, 
	query, 
	item.Name, 
	item.Description, 
	item.UpdatedBy, 
	item.Id,
	).Scan(
		&item.UpdatedAt, 
		&item.CreatedAt, 
		&item.CreatedBy,
	); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return item, nil
}

// Soft delete the supplier by Id
func (br *supplierRepository) Delete(ctx context.Context, deletedBy, id int64) (*time.Time, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	var deletedAt time.Time

	query := `UPDATE suppliers SET deleted_at=CURRENT_TIMESTAMP, deleted_by=$1 
		WHERE id=$2 AND deleted_at IS NULL RETURNING deleted_at`

	if err := br.GetDb(ctxDb).QueryRow(ctxDb, query, deletedBy, id).Scan(&deletedAt); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return &deletedAt, nil
}
