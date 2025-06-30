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

	"warehouse/internal/models"
)

// warehouseRepository структура для склада
type warehouseRepository struct {
	dbtools.TxRepository
	logger *zap.Logger
}

// NewWarehouseRepository конструктор репозитория сущности
func NewWarehouseRepository(db *pgxpool.Pool, logger *zap.Logger) WarehouseRepository {
	return &warehouseRepository{
		TxRepository: dbtools.NewTxRepository(db),
		logger:       logger,
	}
}

// Search возвращает список найденных по фильтру складов
func (wr *warehouseRepository) Search(ctx context.Context, filter *models.WarehousesFilter) ([]*models.Warehouse, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	sqPsql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	// устанавливаем параметры для фильтрации запроса
	sqLike := make(sq.Like, 5)
	if filter.Name != "" {
		sqLike["name"] = "%" + filter.Name + "%"
	}

	if filter.Address != "" {
		sqLike["address"] = "%" + filter.Address + "%"
	}

	sqEq := make(sq.Eq, 2)
	if filter.Phone1 != 0 {
		sqEq["phone1"] = filter.Phone1
	}

	if filter.Phone2 != 0 {
		sqEq["phone2"] = filter.Phone2
	}

	if filter.Lon != "" {
		sqLike["lon"] = "%" + filter.Lon + "%"
	}

	if filter.Lat != "" {
		sqLike["lat"] = "%" + filter.Lat + "%"
	}

	if filter.Status != "" {
		sqLike["status"] = "%" + filter.Status + "%"
	}

	// строим запрос
	selectQuery := sqPsql.Select("id", "name", "address", "phone1", "phone2", "lat", "lon", "status", "created_at",
		"created_by", "updated_at", "updated_by").From("warehouses").Where(sqLike).Where(sqEq).Where(sq.Eq{"deleted_at": nil})

	//TODO: корректно обработать данное поле
	if filter.OrderBy != "" {
		selectQuery = selectQuery.OrderBy(filter.OrderBy)
	}

	// добавляем пагинацию в запрос и преобразуем его в sql формат
	query, args, err := selectQuery.Limit(filter.GetLimit()).Offset(filter.GetOffset()).ToSql()
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseBuildQueryError, err)
	}

	rows, err := wr.GetDb(ctxDb).Query(ctxDb, query, args...)
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseMakeQueryError, err)
	}
	defer rows.Close()

	result := make([]*models.Warehouse, 0)
	for rows.Next() {
		item := &models.Warehouse{}
		if err = rows.Scan(
			&item.Id,
			&item.Name,
			&item.Address,
			&item.Phone1,
			&item.Phone2,
			&item.Lat,
			&item.Lon,
			&item.Status,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy); err != nil {
			return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
		}
		result = append(result, item)
	}

	return result, nil
}

// Item - возвращает склад по идентификатору
func (wr *warehouseRepository) Item(ctx context.Context, id int64) (*models.Warehouse, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	var item models.Warehouse

	query := `SELECT id, name, address, phone1, phone2, lat, lon, status, created_at, created_by, updated_at, updated_by 
			FROM warehouses WHERE id=$1 AND deleted_at IS NULL`
	if err := wr.GetDb(ctxDb).QueryRow(ctxDb, query, id).
		Scan(
			&item.Id,
			&item.Name,
			&item.Address,
			&item.Phone1,
			&item.Phone2,
			&item.Lat,
			&item.Lon,
			&item.Status,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
		}
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}
	wr.logger.Info("Db", zap.Any("item", item))

	return &item, nil
}

// Create создает новый склад
func (wr *warehouseRepository) Create(ctx context.Context, item *models.Warehouse) (*models.Warehouse, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	query := `INSERT INTO warehouses (name, address, phone1, phone2, lat, lon, status, created_by) 
		VALUES($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id, created_at`
	if err := wr.GetDb(ctxDb).QueryRow(ctxDb, query, item.Name, item.Address, item.Phone1, item.Phone2, item.Lat, item.Lon, item.Status, item.CreatedBy).
		Scan(&item.Id, &item.CreatedAt); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return item, nil
}

// Update редактирует склад
func (wr *warehouseRepository) Update(ctx context.Context, item *models.Warehouse) (*models.Warehouse, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	query := `UPDATE warehouses SET name=$1, address=$2, phone1=$3, phone2=$4, lat=$5, lon=$6, status=$7,
		updated_by=$8, updated_at=CURRENT_TIMESTAMP WHERE id=$9 AND deleted_at IS NULL 
		RETURNING updated_at, created_at, created_by`
	if err := wr.GetDb(ctxDb).QueryRow(ctxDb, query, item.Name, item.Address, item.Phone1, item.Phone2, item.Lat, item.Lon, item.Status,
		item.UpdatedBy, item.Id).Scan(&item.UpdatedAt, &item.CreatedAt, &item.CreatedBy); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return item, nil
}

// Delete soft удаляет склад
func (wr *warehouseRepository) Delete(ctx context.Context, deletedBy, id int64) (*time.Time, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	var deletedAt time.Time

	query := `UPDATE warehouses SET deleted_at=CURRENT_TIMESTAMP, deleted_by=$1 
		WHERE id=$2 AND deleted_at IS NULL RETURNING deleted_at`
	if err := wr.GetDb(ctxDb).QueryRow(ctxDb, query, deletedBy, id).Scan(&deletedAt); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return &deletedAt, nil
}
