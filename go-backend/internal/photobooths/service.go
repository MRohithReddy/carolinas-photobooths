package photobooths

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	uniqueViolationCode = "23505"
	emailConstraintName = "customers_email_lower_idx"
	phoneConstraintName = "customers_phone_idx"
)

var (
	ErrNotFound       = errors.New("customer not found")
	ErrDuplicateEmail = errors.New("email already exists")
	ErrDuplicatePhone = errors.New("phone number already exists")
)

type CustomerService interface {
	CreateCustomer(ctx context.Context, c Customer) (Customer, error)
	GetCustomers(ctx context.Context) ([]Customer, error)
	GetCustomersPaginated(ctx context.Context, page, pageSize int) (PaginatedCustomers, error)
	UpdateCustomer(ctx context.Context, id int, c Customer) (Customer, error)
	UpdateCustomerStatus(ctx context.Context, id int, status string) (Customer, error)
	DeleteCustomer(ctx context.Context, id int) error
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) EnsureSchema(ctx context.Context) error {
	const schema = `
CREATE TABLE IF NOT EXISTS customers (
	id     SERIAL PRIMARY KEY,
	name   TEXT NOT NULL,
	email  TEXT NOT NULL,
	phone  TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'new'
);
ALTER TABLE customers ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'new';
DO $$
BEGIN
	IF EXISTS (
		SELECT 1 FROM information_schema.columns
		WHERE table_schema = current_schema()
		  AND table_name = 'customers'
		  AND column_name = 'confirmed'
	) AND EXISTS (
		SELECT 1 FROM information_schema.columns
		WHERE table_schema = current_schema()
		  AND table_name = 'customers'
		  AND column_name = 'completed'
	) THEN
		UPDATE customers
		SET status = CASE
			WHEN completed THEN 'completed'
			WHEN confirmed THEN 'confirmed'
			ELSE status
		END;
	END IF;
	IF NOT EXISTS (
		SELECT 1 FROM pg_constraint
		WHERE conname = 'customers_status_check'
		  AND conrelid = 'customers'::regclass
	) THEN
		ALTER TABLE customers
			ADD CONSTRAINT customers_status_check
			CHECK (status IN ('new', 'confirmed', 'completed'));
	END IF;
END $$;
ALTER TABLE customers DROP COLUMN IF EXISTS completed;
ALTER TABLE customers DROP COLUMN IF EXISTS confirmed;
CREATE UNIQUE INDEX IF NOT EXISTS customers_email_lower_idx ON customers (LOWER(email));
CREATE UNIQUE INDEX IF NOT EXISTS customers_phone_idx ON customers (phone);
`
	_, err := s.pool.Exec(ctx, schema)
	return err
}

func (s *Service) CreateCustomer(ctx context.Context, c Customer) (Customer, error) {
	const query = `
INSERT INTO customers (name, email, phone)
VALUES ($1, $2, $3)
RETURNING id, name, email, phone, status
`
	var created Customer
	err := s.pool.QueryRow(ctx, query, c.Name, c.Email, c.Phone).
		Scan(&created.ID, &created.Name, &created.Email, &created.Phone, &created.Status)
	if err != nil {
		return Customer{}, mapPGError(err)
	}
	return created, nil
}

func (s *Service) GetCustomers(ctx context.Context) ([]Customer, error) {
	const query = `SELECT id, name, email, phone, status FROM customers ORDER BY id`
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	customers := []Customer{}
	for rows.Next() {
		var c Customer
		if err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Status); err != nil {
			return nil, err
		}
		customers = append(customers, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return customers, nil
}

func (s *Service) GetCustomersPaginated(ctx context.Context, page, pageSize int) (PaginatedCustomers, error) {
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM customers`).Scan(&total); err != nil {
		return PaginatedCustomers{}, err
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}

	offset := (page - 1) * pageSize
	const query = `
SELECT id, name, email, phone, status
FROM customers
ORDER BY id DESC
LIMIT $1 OFFSET $2
`
	rows, err := s.pool.Query(ctx, query, pageSize, offset)
	if err != nil {
		return PaginatedCustomers{}, err
	}
	defer rows.Close()

	customers := []Customer{}
	for rows.Next() {
		var c Customer
		if err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Status); err != nil {
			return PaginatedCustomers{}, err
		}
		customers = append(customers, c)
	}
	if err := rows.Err(); err != nil {
		return PaginatedCustomers{}, err
	}

	return PaginatedCustomers{
		Data:       customers,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) UpdateCustomer(ctx context.Context, id int, c Customer) (Customer, error) {
	const query = `
UPDATE customers
SET name = $1, email = $2, phone = $3
WHERE id = $4
RETURNING id, name, email, phone, status
`
	var updated Customer
	err := s.pool.QueryRow(ctx, query, c.Name, c.Email, c.Phone, id).
		Scan(&updated.ID, &updated.Name, &updated.Email, &updated.Phone, &updated.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Customer{}, ErrNotFound
		}
		return Customer{}, mapPGError(err)
	}
	return updated, nil
}

func (s *Service) UpdateCustomerStatus(ctx context.Context, id int, status string) (Customer, error) {
	const query = `
UPDATE customers
SET status = $1
WHERE id = $2
RETURNING id, name, email, phone, status
`
	var updated Customer
	err := s.pool.QueryRow(ctx, query, status, id).
		Scan(&updated.ID, &updated.Name, &updated.Email, &updated.Phone, &updated.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Customer{}, ErrNotFound
		}
		return Customer{}, err
	}
	return updated, nil
}

func (s *Service) DeleteCustomer(ctx context.Context, id int) error {
	const query = `DELETE FROM customers WHERE id = $1`
	tag, err := s.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func mapPGError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
		switch pgErr.ConstraintName {
		case emailConstraintName:
			return ErrDuplicateEmail
		case phoneConstraintName:
			return ErrDuplicatePhone
		}
	}
	return err
}
