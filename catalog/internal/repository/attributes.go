package repository

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	dbtools "github.com/market/tools/pkg/dbtools"
	errorm "github.com/market/tools/pkg/helpers"
	sq "github.com/n-r-w/squirrel"

	"catalog/internal/models"
)

type attributeRepository struct {
	dbtools.TxRepository
	logger *zap.Logger
}

func NewAttributeRepository(db *pgxpool.Pool, logger *zap.Logger) AttributeRepository {
	return &attributeRepository{
		TxRepository: dbtools.NewTxRepository(db),
		logger:       logger,
	}
}

func (r *attributeRepository) Search(ctx context.Context, filter *models.AttributeFilter) ([]*models.Attribute, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	sqPsql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
	sqEq := make(sq.Eq)
	sqLike := make(sq.Like)

	if filter.Name != "" {
		sqLike["name"] = "%" + filter.Name + "%"
	}
	if filter.Value != "" {
		sqLike["value"] = "%" + filter.Value + "%"
	}

	selectQuery := sqPsql.Select("id", "name", "value").From("attributes").Where(sqEq).Where(sqLike)
	if filter.OrderBy != "" {
		selectQuery = selectQuery.OrderBy(filter.OrderBy)
	}
	// Дефолтный лимит
	limit := filter.Limit
	if limit == 0 {
		limit = 100
	}
	query, args, err := selectQuery.Limit(uint64(limit)).Offset(uint64(filter.Offset)).ToSql()
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseBuildQueryError, err)
	}

	rows, err := r.GetDb(ctxDb).Query(ctxDb, query, args...)
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseMakeQueryError, err)
	}
	defer rows.Close()

	result := make([]*models.Attribute, 0)
	for rows.Next() {
		item := &models.Attribute{}
		if err = rows.Scan(&item.Id, &item.Name, &item.Value); err != nil {
			return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
		}
		result = append(result, item)
	}
	return result, nil
}

func (r *attributeRepository) Item(ctx context.Context, id int64) (*models.Attribute, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	var item models.Attribute
	query := `SELECT id, name, value FROM attributes WHERE id=$1`
	if err := r.GetDb(ctxDb).QueryRow(ctxDb, query, id).Scan(&item.Id, &item.Name, &item.Value); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
		}
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}
	return &item, nil
}

func (r *attributeRepository) Create(ctx context.Context, item *models.Attribute) (*models.Attribute, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	query := `INSERT INTO attributes(name, value) VALUES($1, $2) RETURNING id`
	if err := r.GetDb(ctxDb).QueryRow(ctxDb, query, item.Name, item.Value).Scan(&item.Id); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}
	return item, nil
}

func (r *attributeRepository) Update(ctx context.Context, item *models.Attribute) (*models.Attribute, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	query := `UPDATE attributes SET name=$1, value=$2 WHERE id=$3 RETURNING id`
	if err := r.GetDb(ctxDb).QueryRow(ctxDb, query, item.Name, item.Value, item.Id).Scan(&item.Id); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}
	return item, nil
}

func (r *attributeRepository) Delete(ctx context.Context, id int64) error {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	query := `DELETE FROM attributes WHERE id=$1`
	_, err := r.GetDb(ctxDb).Exec(ctxDb, query, id)
	if err != nil {
		return errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}
	return nil
}
