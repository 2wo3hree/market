package repository

import (
	"context"
	"errors"
	"strconv"
	"time"

	"go.uber.org/zap"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sq "github.com/n-r-w/squirrel"

	"github.com/market/tools/pkg/dbtools"
	errorm "github.com/market/tools/pkg/helpers"

	"auth/internal/models"
)

// usersRepository - реализация UserRepository для работы с пользователями
type usersRepository struct {
	dbtools.TxRepository
	logger *zap.Logger
}

// NewUserRepository - создает новый экземпляр UserRepository для работы с пользователями
func NewUserRepository(db *pgxpool.Pool, logger *zap.Logger) UserRepository {
	return &usersRepository{
		TxRepository: dbtools.NewTxRepository(db),
		logger:       logger,
	}
}

// Search - поиск пользователей по фильтру
func (rr *usersRepository) Search(ctx context.Context, filter *models.UsersFilter) ([]*models.User, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	sqPsql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	sqEq := make(sq.Eq)
	if filter.ExternalId != "" {
		sqEq["external_id"] = filter.ExternalId
	}

	if filter.IsBlocked != "" {
		sqEq["is_blocked"] = filter.IsBlocked
	}

	if filter.Phone1Verified != "" {
		sqEq["phone1_verified"] = filter.Phone1Verified
	}

	if filter.Phone2Verified != "" {
		sqEq["phone2_verified"] = filter.Phone2Verified
	}

	if filter.EmailVerified != "" {
		sqEq["email_verified"] = filter.EmailVerified
	}

	sqLike := make(sq.Like)

	if filter.ExternalType != "" {
		sqLike["external_type"] = "%" + filter.ExternalType + "%"
	}

	if filter.Phone1 != 0 {
		sqLike["CAST(phone1 AS text)"] = "%" + strconv.FormatInt(filter.Phone1, 10) + "%"
	}

	if filter.Phone2 != 0 {
		sqLike["CAST(phone2 AS text)"] = "%" + strconv.FormatInt(filter.Phone2, 10) + "%"
	}

	if filter.Email != "" {
		sqLike["email"] = "%" + filter.Email + "%"
	}

	if filter.Address != "" {
		sqLike["address"] = "%" + filter.Address + "%"
	}

	if filter.Username != "" {
		sqLike["username"] = "%" + filter.Username + "%"
	}

	if filter.FirstName != "" {
		sqLike["first_name"] = "%" + filter.FirstName + "%"
	}

	if filter.MiddleName != "" {
		sqLike["middle_name"] = "%" + filter.MiddleName + "%"
	}

	if filter.LastName != "" {
		sqLike["last_name"] = "%" + filter.LastName + "%"
	}

	selectQuery := sqPsql.Select(
		"id",
		"external_id",
		"external_type",
		"is_blocked",
		"phone1",
		"phone1_verified",
		"phone2",
		"phone2_verified",
		"email",
		"email_verified",
		"password_hash",
		"address",
		"username",
		"first_name",
		"middle_name",
		"last_name",
		"created_at",
		"created_by",
		"updated_at",
		"updated_by",
		"deleted_at",
		"deleted_by",
	).From("users").Where(sq.Eq{"deleted_at": nil})

	if len(sqEq) > 0 {
		selectQuery = selectQuery.Where(sqEq)
	}

	if len(sqLike) > 0 {
		selectQuery = selectQuery.Where(sqLike)
	}

	if filter.OrderBy != "" {
		selectQuery = selectQuery.OrderBy(filter.OrderBy)
	}

	query, args, err := selectQuery.Limit(filter.GetLimit()).Offset(filter.GetOffset()).ToSql()
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseBuildQueryError, err)
	}

	rows, err := rr.GetDb(ctxDb).Query(ctxDb, query, args...)
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseMakeQueryError, err)
	}
	defer rows.Close()

	result := make([]*models.User, 0)
	for rows.Next() {
		item := &models.User{}
		if err := rows.Scan(
			&item.Id,
			&item.ExternalId,
			&item.ExternalType,
			&item.IsBlocked,
			&item.Phone1,
			&item.Phone1Verified,
			&item.Phone2,
			&item.Phone2Verified,
			&item.Email,
			&item.EmailVerified,
			&item.PasswordHash,
			&item.Address,
			&item.Username,
			&item.FirstName,
			&item.MiddleName,
			&item.LastName,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy,
			&item.DeletedAt,
			&item.DeletedBy,
		); err != nil {
			return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
		}
		result = append(result, item)
	}
	return result, nil
}

// Item - получение пользователя по идентификатору
func (rr *usersRepository) Item(ctx context.Context, id int64) (*models.User, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	var item models.User

	query := `
		SELECT
			id,
			external_id,
			external_type,
			is_blocked,
			phone1,
			phone1_verified,
			phone2,
			phone2_verified,
			email,
			email_verified,
			password_hash,
			address,
			username,
			first_name,
			middle_name,
			last_name,
			created_at,
			created_by,
			updated_at,
			updated_by,
			deleted_at,
			deleted_by
		FROM users
	  	WHERE id=$1
    	AND deleted_at is NULL
    `

	if err := rr.GetDb(ctxDb).QueryRow(ctxDb, query, id).Scan(
		&item.Id,
		&item.ExternalId,
		&item.ExternalType,
		&item.IsBlocked,
		&item.Phone1,
		&item.Phone1Verified,
		&item.Phone2,
		&item.Phone2Verified,
		&item.Email,
		&item.EmailVerified,
		&item.PasswordHash,
		&item.Address,
		&item.Username,
		&item.FirstName,
		&item.MiddleName,
		&item.LastName,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.DeletedAt,
		&item.DeletedBy,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
		}
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}
	rr.logger.Info("Db", zap.Any("item", item))
	return &item, nil
}

// Create - создание пользователя
func (rr *usersRepository) Create(ctx context.Context, item *models.User) (*models.User, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()
	query := `
		INSERT INTO users(
			external_id,
			external_type,
			is_blocked,
			phone1,
			phone1_verified,
			phone2,
			phone2_verified,
			email,
			email_verified,
			password_hash,
			address,
			username,
			first_name,
			middle_name,
			last_name,
			created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id, created_by
	`
	if err := rr.GetDb(ctxDb).QueryRow(ctxDb, query,
		item.ExternalId,
		item.ExternalType,
		item.IsBlocked,
		item.Phone1,
		item.Phone1Verified,
		item.Phone2,
		item.Phone2Verified,
		item.Email,
		item.EmailVerified,
		item.PasswordHash,
		item.Address,
		item.Username,
		item.FirstName,
		item.MiddleName,
		item.LastName,
		item.CreatedBy,
	).Scan(&item.Id, &item.CreatedBy); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}
	return item, nil
}

func (rr *usersRepository) Update(ctx context.Context, item *models.User) (*models.User, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	if item.PasswordHash != "" {
		query := `
			UPDATE users
			SET
				external_id=$1,
				external_type=$2,
				is_blocked=$3,
				phone1=$4,
				phone1_verified=$5,
				phone2=$6,
				phone2_verified=$7,
				email=$8,
				email_verified=$9,
				password_hash=$10,
				address=$11,
				username=$12,
				first_name=$13,
				middle_name=$14,
				last_name=$15,
				updated_by=$16,
				updated_at=CURRENT_TIMESTAMP
			WHERE
				id=$17
			AND
				deleted_at IS NULL
			RETURNING
				updated_at,
				created_at,
				created_by
		`
		if err := rr.GetDb(ctxDb).QueryRow(ctxDb, query,
			item.ExternalId,
			item.ExternalType,
			item.IsBlocked,
			item.Phone1,
			item.Phone1Verified,
			item.Phone2,
			item.Phone2Verified,
			item.Email,
			item.EmailVerified,
			item.PasswordHash,
			item.Address,
			item.Username,
			item.FirstName,
			item.MiddleName,
			item.LastName,
			item.CreatedBy,
			item.Id,
		).Scan(&item.UpdatedAt, &item.CreatedAt, &item.CreatedBy); err != nil {
			return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
		}

	} else {
		query := `
			UPDATE users
			SET
				external_id=$1,
				external_type=$2,
				is_blocked=$3,
				phone1=$4,
				phone1_verified=$5,
				phone2=$6,
				phone2_verified=$7,
				email=$8,
				email_verified=$9,
				address=$11,
				username=$12,
				first_name=$13,
				middle_name=$14,
				last_name=$15,
				updated_by=$16,
				updated_at=CURRENT_TIMESTAMP
			WHERE
				id=$17
			AND
				deleted_at IS NULL
			RETURNING
				updatad_at,
				created_at,
				created_by
		`
		if err := rr.GetDb(ctxDb).QueryRow(ctxDb, query,
			item.ExternalId,
			item.ExternalType,
			item.IsBlocked,
			item.Phone1,
			item.Phone1Verified,
			item.Phone2,
			item.Phone2Verified,
			item.Email,
			item.EmailVerified,
			item.Address,
			item.Username,
			item.FirstName,
			item.MiddleName,
			item.LastName,
			item.CreatedBy,
			item.Id,
		).Scan(&item.UpdatedAt, &item.CreatedAt, item.CreatedBy); err != nil {
			return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
		}
	}

	return item, nil
}

// Delete - удаление пользователя
func (rr *usersRepository) Delete(ctx context.Context, deleteBy int64, id int64) (*time.Time, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	var deleteAt time.Time

	query := `
		UPDATE users
		SET deleted_at=CURRENT_TIMESTAMP, deleted_by=$1
		WHERE id=$2 AND deleted_at IS NULL
		RETURNING deleted_at
	`
	if err := rr.GetDb(ctxDb).QueryRow(ctxDb, query, deleteBy, id).Scan(&deleteAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
		}
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}

	return &deleteAt, nil
}
