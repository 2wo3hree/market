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

	"catalog/internal/models"
)

// categoryRepository структура для сущности категории или подкатегории товара
type categoryRepository struct {
	dbtools.TxRepository
	logger *zap.Logger
}

// NewCategoryRepository конструктор репозитория сущности
func NewCategoryRepository(db *pgxpool.Pool, logger *zap.Logger) CategoryRepository {
	return &categoryRepository{
		TxRepository: dbtools.NewTxRepository(db),
		logger:       logger,
	}
}

// Search возвращает список найденных по фильтру категорий товаров
func (br *categoryRepository) Search(ctx context.Context, filter *models.CategoriesFilter) ([]*models.Category, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	sqPsql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	// устанавливаем параметры для фильтрации запроса
	sqEq := make(sq.Eq)
	if filter.ParentId != 0 {
		sqEq["parent_id"] = filter.ParentId
	}

	sqEq["is_archive"] = filter.IsArchive

	sqLike := make(sq.Like)
	if filter.Name != "" {
		sqLike["name"] = "%" + filter.Name + "%"
	}
	if filter.Description != "" {
		sqLike["description"] = "%" + filter.Description + "%"
	}

	// строим запрос
	selectQuery := sqPsql.Select("id", "name", "parent_id", "description", "is_archive", "created_at",
		"created_by", "updated_at", "updated_by").From("categories").Where(sqLike).Where(sqEq).Where(sq.Eq{"deleted_at": nil})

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

	result := make([]*models.Category, 0)
	for rows.Next() {
		item := &models.Category{}
		if err = rows.Scan(&item.Id, &item.Name, &item.ParentId, &item.Description, &item.IsArchive,
			&item.CreatedAt, &item.CreatedBy, &item.UpdatedAt, &item.UpdatedBy); err != nil {
			return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
		}
		result = append(result, item)
	}

	return result, nil
}

// Item - возвращает категорию по идентификатору
func (br *categoryRepository) Item(ctx context.Context, id int64) (*models.Category, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	var item models.Category

	query := `SELECT id, name, parent_id, description, is_archive, created_at, created_by, updated_at, updated_by 
			FROM categories WHERE id=$1 AND deleted_at IS NULL`
	if err := br.GetDb(ctxDb).QueryRow(ctxDb, query, id).Scan(&item.Id, &item.Name, &item.ParentId, &item.Description,
		&item.IsArchive, &item.CreatedAt, &item.CreatedBy, &item.UpdatedAt, &item.UpdatedBy); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
		}
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}
	br.logger.Info("Db", zap.Any("item", item))

	return &item, nil
}

// Create создает новую категорию товара
func (br *categoryRepository) Create(ctx context.Context, item *models.Category) (*models.Category, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	query := `INSERT INTO categories(name, parent_id, description, is_archive, created_by) 
		VALUES($1, $2, $3, $4, $5) RETURNING id, created_at`
	if err := br.GetDb(ctxDb).QueryRow(ctxDb, query, item.Name, item.ParentId, item.Description, false, item.CreatedBy).
		Scan(&item.Id, &item.CreatedAt); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return item, nil
}

// Update редактирует категорию товара
func (br *categoryRepository) Update(ctx context.Context, item *models.Category) (*models.Category, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	query := `UPDATE categories SET name=$1, parent_id=$2, description=$3, is_archive=$4,
		updated_by=$5, updated_at=CURRENT_TIMESTAMP WHERE id=$6 AND deleted_at IS NULL 
		RETURNING updated_at, created_at, created_by`
	if err := br.GetDb(ctxDb).QueryRow(ctxDb, query, item.Name, item.ParentId, item.Description, item.IsArchive,
		item.UpdatedBy, item.Id).Scan(&item.UpdatedAt, &item.CreatedAt, &item.CreatedBy); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return item, nil
}

// Delete soft удаляет категорию товара
func (br *categoryRepository) Delete(ctx context.Context, deletedBy, id int64) (*time.Time, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	var deletedAt time.Time

	query := `UPDATE categories SET deleted_at=CURRENT_TIMESTAMP, deleted_by=$1 
		WHERE id=$2 AND deleted_at IS NULL RETURNING deleted_at`
	if err := br.GetDb(ctxDb).QueryRow(ctxDb, query, deletedBy, id).Scan(&deletedAt); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return &deletedAt, nil
}
