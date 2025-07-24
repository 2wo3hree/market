package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/market/tools/pkg/dbtools"
	errorm "github.com/market/tools/pkg/helpers"
	sq "github.com/n-r-w/squirrel"
	"go.uber.org/zap"

	"store/internal/models"
)

// storeRepository структура для сущности категории или подкатегории товара
type storeRepository struct {
	dbtools.TxRepository
	logger *zap.Logger
}

func NewStoreRepository(db *pgxpool.Pool, logger *zap.Logger) StoreRepository {
	return &storeRepository{
		TxRepository: dbtools.NewTxRepository(db),
		logger:       logger,
	}
}

// Search возвращает список найденных по фильтру магазинов
func (s *storeRepository) Search(ctx context.Context, filter *models.StoresFilter) ([]*models.Store, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	sqPsql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	// устанавливаем обязательные параметры для фильтрации запроса
	sqEq := make(sq.Eq)
	if filter.Status != "" {
		sqEq["status"] = filter.Status
	}

	sqLike := make(sq.Like)
	if filter.Name != "" {
		sqLike["name"] = "%" + filter.Name + "%"
	}
	if filter.Address != "" {
		sqLike["address"] = "%" + filter.Address + "%"
	}

	// устанавливаем не обязательные параметры для фильтрации запроса
	if filter.Phone1 != 0 {
		sqEq["phone1"] = filter.Phone1
	}
	if filter.Phone2 != 0 {
		sqEq["phone2"] = filter.Phone2
	}

	if filter.Lat != "" {
		sqLike["lat"] = "%" + filter.Lat + "%"
	}
	if filter.Lng != "" {
		sqLike["lng"] = "%" + filter.Lng + "%"
	}

	// строим запрос
	selectQuery := sqPsql.Select("id", "name", "address", "phone1", "phone2", "lat",
		"lng", "status", "created_at", "created_by", "updated_at", "updated_by").
		From("stores").
		Where(sqEq).
		Where(sqLike).
		Where(sq.Eq{"deleted_at": nil})

	if filter.OrderBy != "" {
		selectQuery = selectQuery.OrderBy(filter.OrderBy)
	}

	// добавляем пагинацию в запрос и преобразуем его в sql формат
	query, args, err := selectQuery.Limit(filter.GetLimit()).Offset(filter.GetOffset()).ToSql()
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseBuildQueryError, err)
	}

	rows, err := s.GetDb(ctxDb).Query(ctxDb, query, args...)
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseMakeQueryError, err)
	}
	defer rows.Close()

	result := make([]*models.Store, 0)
	for rows.Next() {
		item := &models.Store{}
		if err = rows.Scan(&item.Id, &item.Name, &item.Address, &item.Phone1, &item.Phone2,
			&item.Lat, &item.Lng, &item.Status, &item.CreatedAt, &item.CreatedBy,
			&item.UpdatedAt, &item.UpdatedBy); err != nil {
			return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
		}
		result = append(result, item)
	}

	s.logger.Info("search store Db:", zap.Any("item", result))

	return result, nil
}

// Item - возвращает информацию о магазине по идентификатору
func (s *storeRepository) Item(ctx context.Context, id int64) (*models.Store, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	var item models.Store

	sqPsql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	sqEq := make(sq.Eq)
	sqEq["id"] = id

	// строим запрос
	selectQuery := sqPsql.Select("id", "name", "address", "phone1", "phone2", "lat",
		"lng", "status", "created_at", "created_by", "updated_at", "updated_by").
		From("stores").
		Where(sqEq).
		Where(sq.Eq{"deleted_at": nil})

	// Преобразуем запрос в sql формат
	query, args, err := selectQuery.ToSql()
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseBuildQueryError, err)
	}

	if err = s.GetDb(ctxDb).
		QueryRow(ctxDb, query, args...).
		Scan(&item.Id, &item.Name, &item.Address, &item.Phone1,
			&item.Phone2, &item.Lat, &item.Lng, &item.Status,
			&item.CreatedAt, &item.CreatedBy, &item.UpdatedAt,
			&item.UpdatedBy); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
		}
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}
	s.logger.Info("item store Db:", zap.Any("item", item))

	return &item, nil
}

// Create - создаёт запись о магазине
func (s *storeRepository) Create(ctx context.Context, item *models.Store) (*models.Store, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	// sqPsql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	// insertQuery := sqPsql.Insert("stores").
	// 	Columns("name", "address", "phone1",
	// 		"phone2", "lat", "lng", "status", "created_by").
	// 	Values(item.Name, item.Address, item.Phone1,
	// 		item.Phone2, item.Lat, item.Lng, item.Status, item.CreatedBy).
	// 	Suffix("RETURNING \"id\",\"created_at\"")

	// // Преобразуем запрос в sql формат
	// query, args, err := insertQuery.ToSql()
	// if err != nil {
	// 	return nil, errorm.Wrap(errorm.StatusDatabaseBuildQueryError, err)
	// }

	// if err = s.GetDb(ctxDb).
	// 	QueryRow(ctxDb, query, args...).
	// 	Scan(&item.Id, &item.CreatedAt); err != nil {
	// 	return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	// }
	// s.logger.Info("create store Db:", zap.Any("item", item))

	// return item, nil

	// Insert supplier

	var result *models.Store

	insertQuery := `
            INSERT INTO stores(
                name, address, phone1, phone2, lat, lng,
                status, created_by
            ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
            RETURNING id, created_at
        `

	err := s.GetDb(ctxDb).QueryRow(
		ctxDb,
		insertQuery,
		item.Name,
		item.Address,
		item.Phone1,
		item.Phone2,
		item.Lat,
		item.Lng,
		item.Status,
		item.CreatedBy,
	).Scan(
		&item.Id,
		&item.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("insert supplier: %w", err)
	}

	result = item

	return result, err
}

// Update - обновляет информацию о магазине по идентификатору и фильтру
func (s *storeRepository) Update(ctx context.Context, item *models.Store) (*models.Store, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	sqPsql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar).Update("stores")

	if item.Name != "" {
		sqPsql = sqPsql.Set("name", item.Name)
	}
	if item.Address != "" {
		sqPsql = sqPsql.Set("address", item.Address)
	}
	if item.Phone1 != 0 {
		sqPsql = sqPsql.Set("phone1", item.Phone1)
	}
	if item.Phone2 != 0 {
		sqPsql = sqPsql.Set("phone2", item.Phone2)
	}
	if item.Lat != "" {
		sqPsql = sqPsql.Set("lat", item.Lat)
	}
	if item.Lng != "" {
		sqPsql = sqPsql.Set("lng", item.Lng)
	}
	if item.Status != "" {
		sqPsql = sqPsql.Set("status", item.Status)
	}

	sqPsql = sqPsql.
		Set("updated_at", time.Now()).
		Set("updated_by", item.UpdatedBy).
		Where(sq.Eq{"id": item.Id}).
		Where(sq.Eq{"deleted_at": nil}).
		Suffix("RETURNING updated_at")

	// Преобразуем запрос в sql формат
	query, args, err := sqPsql.ToSql()
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseBuildQueryError, err)
	}

	var updatedAt time.Time

	if err = s.GetDb(ctxDb).
		QueryRow(ctxDb, query, args...).Scan(&updatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
		}
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	s.logger.Info("update store Db:", zap.Any("item", item))

	result := &models.Store{UpdatedAt: sql.NullTime{Time: updatedAt, Valid: true}}
	return result, nil
}

// Delete - помечает магазин как удалённый
func (s *storeRepository) Delete(ctx context.Context, deletedBy, id int64) (*time.Time, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	sqPsql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	deleteQuery := sqPsql.Update("stores").
		Set("deleted_at", time.Now()).
		Set("deleted_by", deletedBy).
		Where(sq.Eq{"id": id}).
		Where(sq.Eq{"deleted_at": nil}).
		Suffix("RETURNING deleted_at")

	// Преобразуем запрос в sql формат
	query, args, err := deleteQuery.ToSql()
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseBuildQueryError, err)
	}

	var deletedAt time.Time

	if err = s.GetDb(ctxDb).QueryRow(ctxDb, query, args...).Scan(&deletedAt); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return &deletedAt, nil
}
