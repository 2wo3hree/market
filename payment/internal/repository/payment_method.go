package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"payment/internal/model"
)

// PaymentMethodRepositoryImpl реализация репозитория для работы с платежными методами
type PaymentMethodRepositoryImpl struct {
	db *sql.DB
}

// NewPaymentMethodRepository создает новый репозиторий
func NewPaymentMethodRepository(db *sql.DB) *PaymentMethodRepositoryImpl {
	return &PaymentMethodRepositoryImpl{db: db}
}

// Search возвращает список платежных методов по фильтру
func (r *PaymentMethodRepositoryImpl) Search(ctx context.Context) ([]*model.PaymentMethod, error) {
	query := `
		SELECT id, name, type, description, is_active, created_at, created_by, 
		       updated_at, updated_by, deleted_at, deleted_by
		FROM payment_methods
		WHERE deleted_at IS NULL
		ORDER BY id DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query payment methods: %w", err)
	}
	defer rows.Close()

	var methods []*model.PaymentMethod
	for rows.Next() {
		method := &model.PaymentMethod{}
		err := rows.Scan(
			&method.ID,
			&method.Name,
			&method.Type,
			&method.Description,
			&method.IsActive,
			&method.CreatedAt,
			&method.CreatedBy,
			&method.UpdatedAt,
			&method.UpdatedBy,
			&method.DeletedAt,
			&method.DeletedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan payment method: %w", err)
		}
		methods = append(methods, method)
	}

	return methods, nil
}

// GetByID возвращает платежный метод по ID
func (r *PaymentMethodRepositoryImpl) GetByID(ctx context.Context, id int64) (*model.PaymentMethod, error) {
	query := `
		SELECT id, name, type, description, is_active, created_at, created_by, 
		       updated_at, updated_by, deleted_at, deleted_by
		FROM payment_methods
		WHERE id = $1 AND deleted_at IS NULL
	`

	method := &model.PaymentMethod{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&method.ID,
		&method.Name,
		&method.Type,
		&method.Description,
		&method.IsActive,
		&method.CreatedAt,
		&method.CreatedBy,
		&method.UpdatedAt,
		&method.UpdatedBy,
		&method.DeletedAt,
		&method.DeletedBy,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get payment method: %w", err)
	}

	return method, nil
}

// Create создает новый платежный метод
func (r *PaymentMethodRepositoryImpl) Create(ctx context.Context, method *model.PaymentMethod) error {
	query := `
		INSERT INTO payment_methods (name, type, description, is_active, created_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	err := r.db.QueryRowContext(ctx, query,
		method.Name,
		method.Type,
		method.Description,
		method.IsActive,
		time.Now(),
		method.CreatedBy,
	).Scan(&method.ID)

	if err != nil {
		return fmt.Errorf("failed to create payment method: %w", err)
	}

	return nil
}

// Update обновляет платежный метод
func (r *PaymentMethodRepositoryImpl) Update(ctx context.Context, method *model.PaymentMethod) error {
	query := `
		UPDATE payment_methods
		SET name = $1, type = $2, description = $3, is_active = $4,
		    updated_at = $5, updated_by = $6
		WHERE id = $7 AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query,
		method.Name,
		method.Type,
		method.Description,
		method.IsActive,
		time.Now(),
		method.UpdatedBy,
		method.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update payment method: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("payment method not found")
	}

	return nil
}

// Delete мягко удаляет платежный метод
func (r *PaymentMethodRepositoryImpl) Delete(ctx context.Context, id int64, deletedBy int64) error {
	query := `
		UPDATE payment_methods
		SET deleted_at = $1, deleted_by = $2
		WHERE id = $3 AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, time.Now(), deletedBy, id)
	if err != nil {
		return fmt.Errorf("failed to delete payment method: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("payment method not found")
	}

	return nil
}
