package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/market/tools/pkg/dbtools"
	errorm "github.com/market/tools/pkg/helpers"
	sq "github.com/n-r-w/squirrel"

	"supplier/internal/models"
)

const (
	supplierProductsTable = "supplier_products"
	suppliersTable        = "suppliers"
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
        logger:       logger.With(zap.String("component", "supplier_repository")),
    }
}

func (br *supplierRepository) Search(ctx context.Context, filter *models.SuppliersFilter) ([]*models.Supplier, error) {
    ctx, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
    defer cancel()

    query := sq.Select(
        "id", "name", "address", "phone1", "phone2",
        "lat", "lon", "status", "description",
        "created_at", "created_by", "updated_at", "updated_by",
    ).From(suppliersTable).
    Where(sq.Eq{"deleted_at": nil})

    // Add name/address filters
    if filter.Name != "" {
        query = query.Where(sq.ILike{"name": "%" + filter.Name + "%"})
    }
    if filter.Address != "" {
        query = query.Where(sq.ILike{"address": "%" + filter.Address + "%"})
    }
    if filter.Status != 0 {
        query = query.Where(sq.Eq{"status": filter.Status})
    }

    // Add geospatial filter if coordinates provided
    if filter.NearLat != "" && filter.NearLon != "" && filter.Radius > 0 {
        query = query.Where(
            `ST_DWithin(
                ST_MakePoint(lon::float, lat::float)::geography,
                ST_MakePoint(?, ?)::geography,
                ?
            )`, filter.NearLon, filter.NearLat, filter.Radius)
    }

    // Add pagination
    query = query.Limit(filter.GetLimit()).Offset(filter.GetOffset())

    sql, args, err := query.PlaceholderFormat(sq.Dollar).ToSql()
    if err != nil {
        return nil, errorm.Wrap(errorm.StatusDatabaseBuildQueryError, err)
    }

    rows, err := br.GetDb(ctx).Query(ctx, sql, args...)
    if err != nil {
        return nil, errorm.Wrap(errorm.StatusDatabaseMakeQueryError, err)
    }
    defer rows.Close()

    var suppliers []*models.Supplier
    for rows.Next() {
        var s models.Supplier
        if err := rows.Scan(
            &s.Id, 
			&s.Name, 
			&s.Address,
            &s.Phone1, 
			&s.Phone2,
            &s.Lat, 
			&s.Lon, 
			&s.Status,
            &s.Description,
            &s.CreatedAt, 
			&s.CreatedBy,
            &s.UpdatedAt, 
			&s.UpdatedBy,
        ); err != nil {
            return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
        }
        suppliers = append(suppliers, &s)
    }

    return suppliers, nil
}

// Item returns supplier by ID with product relations
func (br *supplierRepository) Item(ctx context.Context, id int64) (*models.Supplier, error) {
    ctx, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
    defer cancel()

    var supplier models.Supplier
    err := br.GetDb(ctx).QueryRow(ctx,
        `SELECT id, name, address, phone1, phone2, lat, lon, 
         status, description, created_at, created_by
         FROM suppliers WHERE id=$1 AND deleted_at IS NULL`,
        id,
    ).Scan(
        &supplier.Id, 
		&supplier.Name, 
		&supplier.Address,
        &supplier.Phone1, 
		&supplier.Phone2,
        &supplier.Lat, 
		&supplier.Lon, 
		&supplier.Status,
        &supplier.Description, 
		&supplier.CreatedAt, 
		&supplier.CreatedBy,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return nil, errorm.Wrap(errorm.StatusItemNotFound, 
            fmt.Errorf("supplier %d not found", id))
    }
    if err != nil {
        return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError,
            fmt.Errorf("get supplier by id: %w", err))
    }

    // Загружаем товары поставщика
    products, err := br.getSupplierProductsTx(ctx, id)
    if err != nil {
        return nil, fmt.Errorf("get supplier products: %w", err)
    }
    supplier.Products = products

    return &supplier, nil
}

// Create new supplier with initial products
func (br *supplierRepository) Create(ctx context.Context, supplier *models.Supplier) (*models.Supplier, error) {
	if err := br.validateSupplier(supplier); err != nil {
        return nil, errorm.Wrap(errorm.StatusValidationError, err)
    }
	
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	tx, err := br.GetDb(ctxDb).Begin(ctxDb)
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, 
    		fmt.Errorf("scan supplier record: %w", err))
	}
	defer tx.Rollback(ctxDb)

	// Insert supplier
	err = tx.QueryRow(ctxDb,
		`INSERT INTO suppliers(
			name, address, phone1, phone2, lat, lon,
			status, description, created_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at`,
		supplier.Name, 
		supplier.Address,
		supplier.Phone1, 
		supplier.Phone2,
		supplier.Lat, 
		supplier.Lon,
		supplier.Status, 
		supplier.Description,
		supplier.CreatedBy,
	).Scan(
		&supplier.Id, 
		&supplier.CreatedAt,
	)

	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, 
    		fmt.Errorf("scan supplier record: %w", err))
	}

	// Insert products if any
	if len(supplier.Products) > 0 {
		if err := br.createSupplierProductsTx(ctxDb, tx, supplier.Id, supplier.Products); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctxDb); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, 
    		fmt.Errorf("scan supplier record: %w", err))
	}

	return supplier, nil
}

// Update modifies supplier information and returns the updated entity
func (br *supplierRepository) Update(ctx context.Context, supplier *models.Supplier) (*models.Supplier, error) {
    if err := br.validateSupplier(supplier); err != nil {
        return nil, errorm.Wrap(errorm.StatusValidationError, err)
    }
	
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
    defer cancel()

    tx, err := br.GetDb(ctxDb).Begin(ctxDb)
    if err != nil {
        return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, 
    		fmt.Errorf("scan supplier record: %w", err))
    }
    defer tx.Rollback(ctxDb)

    // Verify supplier exists and isn't deleted
    var exists bool
    err = tx.QueryRow(ctxDb,
        `SELECT EXISTS(SELECT 1 FROM suppliers WHERE id=$1 AND deleted_at IS NULL)`,
        supplier.Id,
    ).Scan(&exists)
    
    if err != nil {
        return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, 
    		fmt.Errorf("scan supplier record: %w", err))
    }
    if !exists {
        return nil, errorm.Wrap(errorm.StatusItemNotFound, 
            fmt.Errorf("supplier %d not found or deleted", supplier.Id))
    }

    // Update all supplier fields
    err = tx.QueryRow(ctxDb,
        `UPDATE suppliers SET
            name = $1,
            address = $2,
            phone1 = $3,
            phone2 = $4,
            lat = $5,
            lon = $6,
            status = $7,
            description = $8,
            updated_by = $9,
            updated_at = CURRENT_TIMESTAMP
         WHERE id = $10 AND deleted_at IS NULL
         RETURNING updated_at, created_at, created_by`,
        supplier.Name,
        supplier.Address,
        supplier.Phone1,
        supplier.Phone2,
        supplier.Lat,
        supplier.Lon,
        supplier.Status,
        supplier.Description,
        supplier.UpdatedBy,
        supplier.Id,
    ).Scan(
        &supplier.UpdatedAt,
        &supplier.CreatedAt,
        &supplier.CreatedBy,
    )

    if err != nil {
        return nil, errorm.Wrap(errorm.StatusDatabaseUpdateError, err)
    }

    if err := tx.Commit(ctxDb); err != nil {
        return nil, errorm.Wrap(errorm.StatusDatabaseCommitError, err)
    }

    br.logger.Debug("Supplier updated",
        zap.Int64("supplier_id", supplier.Id),
        zap.Int64("updated_by", supplier.UpdatedBy.Int64))

    return supplier, nil
}

// Delete performs a soft delete of the supplier and its associated products
func (br *supplierRepository) Delete(ctx context.Context, deletedBy, id int64) (*time.Time, error) {
	ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
	defer cancel()

	tx, err := br.GetDb(ctxDb).Begin(ctxDb)
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, 
    		fmt.Errorf("scan supplier record: %w", err))
	}
	defer tx.Rollback(ctxDb)

	// First check if supplier exists and isn't already deleted
	var exists bool
	err = tx.QueryRow(ctxDb,
		`SELECT EXISTS(SELECT 1 FROM suppliers WHERE id=$1 AND deleted_at IS NULL)`,
		id,
	).Scan(&exists)

	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, 
    		fmt.Errorf("scan supplier record: %w", err))
	}
	if !exists {
		return nil, errorm.Wrap(errorm.StatusItemNotFound, 
			fmt.Errorf("supplier %d not found or already deleted", id))
	}

	// Soft delete associated products first
	_, err = tx.Exec(ctxDb,
		`UPDATE supplier_products SET deleted_at=CURRENT_TIMESTAMP, deleted_by=$1 
		 WHERE supplier_id=$2 AND deleted_at IS NULL`,
		deletedBy, id,
	)
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseUpdateError, 
			fmt.Errorf("failed to delete supplier products: %w", err))
	}

	// Soft delete the supplier
	var deletedAt time.Time
	err = tx.QueryRow(ctxDb,
		`UPDATE suppliers SET 
			deleted_at=CURRENT_TIMESTAMP, 
			deleted_by=$1,
			status=$2
		 WHERE id=$3 AND deleted_at IS NULL 
		 RETURNING deleted_at`,
		deletedBy,
		models.StatusDeleted,
		id,
	).Scan(&deletedAt)

	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, 
    		fmt.Errorf("scan supplier record: %w", err))
	}

	// Commit transaction
	if err := tx.Commit(ctxDb); err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, 
    		fmt.Errorf("scan supplier record: %w", err))
	}

	br.logger.Info("Supplier soft deleted",
		zap.Int64("supplier_id", id),
		zap.Int64("deleted_by", deletedBy),
		zap.Time("deleted_at", deletedAt))

	return &deletedAt, nil
}

// GetSupplierProducts returns all products for a supplier
func (br *supplierRepository) GetSupplierProducts(ctx context.Context, supplierID int64) ([]*models.SupplierProduct, error) {
    ctx, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
    defer cancel()

    rows, err := br.GetDb(ctx).Query(ctx,
        `SELECT id, product_id, price, discount_ratio, 
         min_order_quantity, created_at
         FROM supplier_products 
         WHERE supplier_id=$1 AND deleted_at IS NULL`,
        supplierID,
    )
    if err != nil {
        return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
    }
    defer rows.Close()

    var products []*models.SupplierProduct
    for rows.Next() {
        var p models.SupplierProduct
        if err := rows.Scan(
            &p.ID, 
			&p.ProductID, 
			&p.Price,
            &p.DiscountRatio, 
			&p.MinOrderQuantity,
            &p.CreatedAt,
        ); err != nil {
            return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
        }
        products = append(products, &p)
    }
    return products, nil
}

// AddProductToSupplier adds a single product to supplier
func (br *supplierRepository) AddProductToSupplier(ctx context.Context, product *models.SupplierProduct) error {
    ctx, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
    defer cancel()

    return br.GetDb(ctx).QueryRow(ctx,
        `INSERT INTO supplier_products(
            supplier_id, product_id, price,
            discount_ratio, min_order_quantity
        ) VALUES ($1, $2, $3, $4, $5)
        RETURNING id, created_at`,
        product.SupplierID, 
		product.ProductID, 
		product.Price,
        product.DiscountRatio, 
		product.MinOrderQuantity,
    ).Scan(
		&product.ID,
		&product.CreatedAt,
	)
}

// UpdateSupplierProduct updates a supplier's product
func (br *supplierRepository) UpdateSupplierProduct(ctx context.Context, product *models.SupplierProduct) error {
    ctx, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
    defer cancel()

    _, err := br.GetDb(ctx).Exec(ctx,
        `UPDATE supplier_products SET
            price = $1,
            discount_ratio = $2,
            min_order_quantity = $3
         WHERE id = $4 AND supplier_id = $5`,
        product.Price,
        product.DiscountRatio,
        product.MinOrderQuantity,
        product.ID,
        product.SupplierID,
    )
    return errorm.Wrap(errorm.StatusDatabaseUpdateError, err)
}

// === Status and Validation Helpers ===

func (s models.SupplierStatus) String() string {
    switch s {
    case models.StatusActive:
        return "active"
    case models.StatusBlocked:
        return "blocked"
    case models.StatusPending:
        return "pending"
    case models.StatusDeleted:
        return "deleted"
    default:
        return "unknown"
    }
}

func (s models.SupplierStatus) Valid() bool {
    return s >= models.StatusActive && s <= models.StatusDeleted
}

func (br *supplierRepository) validateSupplier(s *models.Supplier) error {
    if !s.Status.Valid() {
        return fmt.Errorf("invalid supplier status: %d", s.Status)
    }
    
    if s.Phone1 == "" {
        return errors.New("phone1 is required")
    }
    
    if s.Name == "" {
        return errors.New("name is required")
    }
    
    return nil
}

// === Database Helpers ===

func (br *supplierRepository) getSupplierProductsTx(ctx context.Context, tx pgx.Tx, supplierID int64) ([]*models.SupplierProduct, error) {
	rows, err := tx.Query(ctx,
		`SELECT id, product_id, price, discount_ratio, 
		 min_order_quantity, created_at
		 FROM supplier_products WHERE supplier_id=$1 AND deleted_at IS NULL`,
		supplierID,
	)
	if err != nil {
		return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
	}
	defer rows.Close()

	var products []*models.SupplierProduct
	for rows.Next() {
		var p models.SupplierProduct
		if err := rows.Scan(
			&p.ID, 
			&p.ProductID, 
			&p.Price,
			&p.DiscountRatio, 
			&p.MinOrderQuantity,
			&p.CreatedAt,
		); err != nil {
			return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
		}
		products = append(products, &p)
	}
	return products, nil
}

func (br *supplierRepository) createSupplierProductsTx(
	ctx context.Context,
	tx pgx.Tx,
	supplierID int64,
	products []*models.SupplierProduct,
) error {
	for _, p := range products {
		err := tx.QueryRow(ctx,
			`INSERT INTO supplier_products(
				supplier_id, product_id, price,
				discount_ratio, min_order_quantity
			) VALUES ($1, $2, $3, $4, $5)
			RETURNING id, created_at`,
			supplierID, 
			p.ProductID, 
			p.Price,
			p.DiscountRatio, 
			p.MinOrderQuantity,
		).Scan(
			&p.ID, 
			&p.CreatedAt,
		)

		if err != nil {
			return errorm.Wrap(errorm.StatusDatabaseInsertError, err)
		}
	}
	return nil
}
