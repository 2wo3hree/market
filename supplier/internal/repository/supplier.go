package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/market/tools/pkg/dbtools"
	errorm "github.com/market/tools/pkg/helpers"
	sq "github.com/n-r-w/squirrel"
	"go.uber.org/zap"

	"supplier/internal/models"
)

// supplierRepository is structure for supplier entity
type supplierRepository struct {
    dbtools.TxRepository
    logger *zap.Logger
}

// NewSupplierRepository is a constructor for supplier
func NewSupplierRepository(db *pgxpool.Pool, logger *zap.Logger) SupplierRepository {
    return &supplierRepository{
        TxRepository: dbtools.NewTxRepository(db),
        logger:       logger,
    }
}

// Search finds suppliers based on filtering criteria: name/address, status, radius
func (br *supplierRepository) Search(ctx context.Context, filter *models.SuppliersFilter) ([]*models.Supplier, error) {
    if ctx.Err() != nil {
        return nil, ctx.Err()
    }
    
    ctx, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
    defer cancel()

    searchQuery := sq.Select(
        "id", "name", "address", "phone1", "phone2",
        "lat", "lon", "status", "description",
        "created_at", "created_by", "updated_at", "updated_by",
    ).From("suppliers").
    Where(sq.Eq{"deleted_at": nil})

    // name/address filters
    if filter.Name != "" {
        searchQuery = searchQuery.Where(sq.ILike{"name": "%" + filter.Name + "%"})
    }
    if filter.Address != "" {
        searchQuery = searchQuery.Where(sq.ILike{"address": "%" + filter.Address + "%"})
    }
    if filter.Status != 0 {
        searchQuery = searchQuery.Where(sq.Eq{"status": filter.Status})
    }

    // geospatial filter if coordinates provided
    if filter.NearLat != "" && filter.NearLon != "" && filter.Radius > 0 {
        // SQL query to find out the supplier via lat/lon and radius
        searchQuery = searchQuery.Where(
            `ST_DWithin(
                ST_MakePoint(lon::float, lat::float)::geography,
                ST_MakePoint(?, ?)::geography,
                ?
            )`, 
            filter.NearLon, 
            filter.NearLat, 
            filter.Radius,
        )
    }

    // pagination
    searchQuery = searchQuery.Limit(filter.GetLimit()).Offset(filter.GetOffset())

    sql, args, err := searchQuery.PlaceholderFormat(sq.Dollar).ToSql()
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

// Item retrieves a supplier by ID including all its active products
func (br *supplierRepository) Item(ctx context.Context, id int64) (*models.Supplier, error) {
    if ctx.Err() != nil {
        return nil, ctx.Err()
    }
    
    ctx, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
    defer cancel()

    itemQuery := `
        SELECT id, name, address, phone1, phone2, lat, lon, 
        status, description, created_at, created_by
        FROM suppliers WHERE id=$1 AND deleted_at IS NULL
    `

    var supplier models.Supplier
    err := br.GetDb(ctx).QueryRow(ctx,
        itemQuery,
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
    products, err := br.GetSupplierProducts(ctx, id)
    if err != nil {
        return nil, fmt.Errorf("get supplier products: %w", err)
    }
    supplier.Products = products

    return &supplier, nil
}

// Create new supplier with initial products
func (br *supplierRepository) Create(ctx context.Context, supplier *models.Supplier) (*models.Supplier, error) {
    if err := supplier.Validate(); err != nil {
        return nil, fmt.Errorf("validation failed: %w", err)
    }

    var result *models.Supplier
    err := br.WithTx(ctx, func(ctx context.Context) error {
        
        // Insert supplier
        insertQuery := `
            INSERT INTO suppliers(
                name, address, phone1, phone2, lat, lon,
                status, description, created_by
            ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
            RETURNING id, created_at
        `

        err := br.GetDb(ctx).QueryRow(
            ctx, 
            insertQuery,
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
            return fmt.Errorf("insert supplier: %w", err)
        }

        // Insert products if any
        if len(supplier.Products) > 0 {
            
            if err := br.createSupplierProducts(
                ctx, 
                br.GetDb(ctx), 
                supplier.Id, 
                supplier.Products,
            ); err != nil {
                return fmt.Errorf("insert products: %w", err)
            }

        }

        result = supplier
        return nil
    })

    return result, err
}

// Update modifies supplier information and returns the updated entity
func (br *supplierRepository) Update(ctx context.Context, supplier *models.Supplier) (*models.Supplier, error) {
    ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
    defer cancel()

    // First get the current values from the database
    current, err := br.Item(ctxDb, supplier.Id)
    if err != nil {
        return nil, err
    }

    // Build the update query
    sqlBuilder := sq.Update("suppliers").
        Set("updated_at", time.Now()).
        Set("updated_by", supplier.UpdatedBy)

    // Only update fields that have non-zero values
    if supplier.Name != "" {
        sqlBuilder = sqlBuilder.Set("name", supplier.Name)
    } else {
        sqlBuilder = sqlBuilder.Set("name", current.Name)
    }

    if supplier.Address != "" {
        sqlBuilder = sqlBuilder.Set("address", supplier.Address)
    } else {
        sqlBuilder = sqlBuilder.Set("address", current.Address)
    }

    if supplier.Phone1 != "" {
        sqlBuilder = sqlBuilder.Set("phone1", supplier.Phone1)
    } else {
        sqlBuilder = sqlBuilder.Set("phone1", current.Phone1)
    }

    // Handle Phone2 (which might be NULL in database)
    if supplier.Phone2.Valid {
        sqlBuilder = sqlBuilder.Set("phone2", supplier.Phone2)
    } else {
        sqlBuilder = sqlBuilder.Set("phone2", current.Phone2)
    }

    // Continue for other fields...
    if supplier.Lat != "" {
        sqlBuilder = sqlBuilder.Set("lat", supplier.Lat)
    } else {
        sqlBuilder = sqlBuilder.Set("lat", current.Lat)
    }

    if supplier.Lon != "" {
        sqlBuilder = sqlBuilder.Set("lon", supplier.Lon)
    } else {
        sqlBuilder = sqlBuilder.Set("lon", current.Lon)
    }

    if supplier.Status != 0 {
        sqlBuilder = sqlBuilder.Set("status", supplier.Status)
    } else {
        sqlBuilder = sqlBuilder.Set("status", current.Status)
    }

    if supplier.Description.Valid {
        sqlBuilder = sqlBuilder.Set("description", supplier.Description)
    } else {
        sqlBuilder = sqlBuilder.Set("description", current.Description)
    }

    sqlBuilder = sqlBuilder.Where("id = ?", supplier.Id).
        Suffix("RETURNING updated_at")

    q, a, err := sqlBuilder.PlaceholderFormat(sq.Dollar).ToSql()
    if err != nil {
        return nil, errorm.Wrap(errorm.StatusDatabaseBuildQueryError, err)
    }

    var updatedAt time.Time
    err = br.TxRepository.GetDb(ctxDb).QueryRow(ctxDb, q, a...).Scan(&updatedAt)
    if errors.Is(err, pgx.ErrNoRows) {
        return nil, errorm.Wrap(errorm.StatusItemNotFound, err)
    }
    if err != nil {
        return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
    }
    
    br.logger.Debug("Supplier updated",
        zap.Int64("supplier_id", supplier.Id),
        zap.String("name", supplier.Name),
        zap.Time("updated_at", updatedAt))
    
    supplier.UpdatedAt = sql.NullTime{Time: updatedAt, Valid: true}
    return supplier, nil
}

// Delete updates (soft-delete) supplier information and returns the updated entity
func (br *supplierRepository) Delete(ctx context.Context, id, userID int64) (*time.Time, error) {
    ctxDb, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
    defer cancel()

    q := `
        UPDATE suppliers 
        SET deleted_at = NOW(),
            deleted_by = $1,
            status = $2
        WHERE id = $3 AND deleted_at IS NULL
        RETURNING deleted_at
    `
    
    var deletedAt time.Time
    err := br.GetDb(ctxDb).QueryRow(ctxDb, q, 
        userID, 
        models.StatusDeleted,
        id,
    ).Scan(&deletedAt)
    
    if errors.Is(err, pgx.ErrNoRows) {
        return nil, nil
    }
    if err != nil {
        br.logger.Error("Delete query failed",
            zap.Int64("id", id),
            zap.Error(err))
        return nil, err
    }
    
    return &deletedAt, nil
}

// total number of suppliers
func (br *supplierRepository) Count(ctx context.Context, filter *models.SuppliersFilter) (int64, error) {
    if ctx.Err() != nil {
        return 0, ctx.Err()
    }
    
    ctx, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
    defer cancel()

    countQuery := sq.Select("COUNT(*)").From("suppliers").
        Where(sq.Eq{"deleted_at": nil})

    if filter.Name != "" {
        countQuery = countQuery.Where(sq.ILike{"name": "%" + filter.Name + "%"})
    }
    if filter.Address != "" {
        countQuery = countQuery.Where(sq.ILike{"address": "%" + filter.Address + "%"})
    }
    if filter.Status != 0 {
        countQuery = countQuery.Where(sq.Eq{"status": filter.Status})
    }

    sql, args, err := countQuery.PlaceholderFormat(sq.Dollar).ToSql()
    if err != nil {
        return 0, fmt.Errorf("failed to build count query: %w", err)
    }

    var count int64
    err = br.GetDb(ctx).QueryRow(ctx, sql, args...).Scan(&count)
    if err != nil {
        return 0, fmt.Errorf("failed to count suppliers: %w", err)
    }

    return count, nil
}

// GetSupplierProducts returns all products for a supplier
func (br *supplierRepository) GetSupplierProducts(ctx context.Context, supplierId int64) ([]*models.SupplierProduct, error) {
    if ctx.Err() != nil {
        return nil, ctx.Err()
    }
    
    ctx, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
    defer cancel()

    getSupplierProductsquery := `
        SELECT id, product_id, price, discount_ratio, min_order_quantity, created_at
        FROM supplier_products 
        WHERE supplier_id=$1 AND deleted_at IS NULL
    `

    rows, err := br.GetDb(ctx).Query(
        ctx,
        getSupplierProductsquery,
        supplierId,
    )

    if err != nil {
        return nil, errorm.Wrap(errorm.StatusDatabaseScanRecordError, err)
    }
    defer rows.Close()

    var products []*models.SupplierProduct

    for rows.Next() {
        var p models.SupplierProduct
        if err := rows.Scan(
            &p.Id, 
			&p.ProductId, 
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
    
    addProductToSupplierquery := `
        INSERT INTO supplier_products(
            supplier_id, product_id, price,
            discount_ratio, min_order_quantity
        ) VALUES ($1, $2, $3, $4, $5)
        RETURNING id, created_at
    `

    return br.GetDb(ctx).QueryRow(ctx,
        addProductToSupplierquery,
        product.SupplierId, 
		product.ProductId, 
		product.Price,
        product.DiscountRatio, 
		product.MinOrderQuantity,
    ).Scan(
		&product.Id,
		&product.CreatedAt,
	)
}

// UpdateSupplierProduct updates a supplier's product
func (br *supplierRepository) UpdateSupplierProduct(ctx context.Context, product *models.SupplierProduct) error {
    ctx, cancel := context.WithTimeout(ctx, DefaultRepositoryTimeout)
    defer cancel()

    updateSupplierProductquery := `
        UPDATE supplier_products 
        SET price = $1,
            discount_ratio = $2,
            min_order_quantity = $3
        WHERE id = $4 AND supplier_id = $5
    `

    _, err := br.GetDb(ctx).Exec(ctx,
        updateSupplierProductquery,
        product.Price,
        product.DiscountRatio,
        product.MinOrderQuantity,
        product.Id,
        product.SupplierId,
    )
    return err
}

// createSupplierProducts inserts multiple products for a supplier in a single operation
func (br *supplierRepository) createSupplierProducts(
    ctx context.Context,
    db dbtools.IQuery,
    supplierId int64,
    products []*models.SupplierProduct,
) error {
    for _, p := range products {
        query := `
            INSERT INTO supplier_products(
                supplier_id, product_id, price,
                discount_ratio, min_order_quantity
            ) VALUES ($1, $2, $3, $4, $5)
            RETURNING id, created_at
        `

        err := db.QueryRow(ctx,
            query,
            supplierId, 
            p.ProductId, 
            p.Price,
            p.DiscountRatio, 
            p.MinOrderQuantity,
        ).Scan(&p.Id, &p.CreatedAt)

        if err != nil {
            return fmt.Errorf("failed to insert product %d: %w", p.ProductId, err)
        }
    }
    return nil
}
