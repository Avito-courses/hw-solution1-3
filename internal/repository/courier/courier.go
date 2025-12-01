package courier

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	courierModel "github.com/Avito-courses/hw-solution1-3/internal/model/courier"
)

const tableCouriers = "couriers"

type Repository struct {
	pool         *pgxpool.Pool
	queryBuilder squirrel.StatementBuilderType
}

func NewCourierRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool:         pool,
		queryBuilder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

// GetByID возвращает курьера по ID
func (r *Repository) GetByID(ctx context.Context, id int) (*courierModel.Courier, error) {
	query := r.queryBuilder.
		Select("id", "name", "phone", "status", "created_at", "updated_at").
		From(tableCouriers).
		Where(squirrel.Eq{"id": id})

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	var courier courierModel.Courier
	err = r.pool.QueryRow(ctx, sql, args...).Scan(
		&courier.ID,
		&courier.Name,
		&courier.Phone,
		&courier.Status,
		&courier.CreatedAt,
		&courier.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, courierModel.ErrCourierNotFound
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	return &courier, nil
}

// GetAll возвращает всех курьеров
func (r *Repository) GetAll(ctx context.Context) ([]courierModel.Courier, error) {
	query, args, err := r.queryBuilder.
		Select("id", "name", "phone", "status", "created_at", "updated_at").
		From(tableCouriers).
		OrderBy("id").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	defer rows.Close()

	couriers := make([]courierModel.Courier, 0)
	for rows.Next() {
		var courier courierModel.Courier
		err := rows.Scan(
			&courier.ID,
			&courier.Name,
			&courier.Phone,
			&courier.Status,
			&courier.CreatedAt,
			&courier.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error reading data: %w", err)
		}
		couriers = append(couriers, courier)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}

	return couriers, nil
}

// Create создает нового курьера
func (r *Repository) Create(ctx context.Context, courier courierModel.Courier) (id int, err error) {
	query, args, err := r.queryBuilder.
		Insert(tableCouriers).
		Columns("name", "phone", "status").
		Values(courier.Name, courier.Phone, courier.Status).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return id, fmt.Errorf("failed to build query: %w", err)
	}

	err = r.pool.QueryRow(ctx, query, args...).Scan(&id)
	if err != nil {
		return id, handleUniqueViolationError(err)
	}

	return id, nil
}

// Update обновляет данные курьера (частичное обновление)
func (r *Repository) Update(ctx context.Context, data courierModel.Courier) error {
	updateBuilder := r.queryBuilder.
		Update(tableCouriers).
		Set("updated_at", squirrel.Expr("NOW()")).
		Where(squirrel.Eq{"id": data.ID})

	if data.Name != "" {
		updateBuilder = updateBuilder.Set("name", data.Name)
	}
	if data.Phone != "" {
		updateBuilder = updateBuilder.Set("phone", data.Phone)
	}
	if data.Status != "" {
		updateBuilder = updateBuilder.Set("status", data.Status)
	}

	query, args, err := updateBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}

	result, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return handleUniqueViolationError(err)
	}

	if result.RowsAffected() == 0 {
		return courierModel.ErrCourierNotFound
	}

	return nil
}

// Delete удаляет курьера
func (r *Repository) Delete(ctx context.Context, id int) error {
	query, args, err := r.queryBuilder.
		Delete(tableCouriers).
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}

	result, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("database error: %w", err)
	}

	if result.RowsAffected() == 0 {
		return courierModel.ErrCourierNotFound
	}

	return nil
}

func handleUniqueViolationError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return courierModel.ErrPhoneExists
	}
	return fmt.Errorf("database error: %w", err)
}
