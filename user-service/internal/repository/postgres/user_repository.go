package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Lama189/ecommerce-platform/user-service/internal/domain"
	"github.com/jackc/pgx/v5"
)

// UserRepository implements persistence for User entities in PostgreSQL.
type UserRepository struct {
	db DB
}

// NewUserRepository creates a new PostgreSQL-backed UserRepository.
func NewUserRepository(db DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create inserts a new user and populates generated fields (ID, timestamps).
func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	const query = `
		INSERT INTO users (fullname, email, username, password, role, active)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		user.Fullname,
		user.Email,
		user.Username,
		user.Password,
		string(user.Role),
		user.Active,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		mapped := mapError(err)
		if errors.Is(mapped, domain.ErrConflict) {
			return fmt.Errorf("%w: %v", domain.ErrUserAlreadyExists, mapped)
		}
		return mapped
	}
	return nil
}

// GetByID fetches a user by primary key.
func (r *UserRepository) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	const query = `
		SELECT id, fullname, email, username, password, role, active, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	return r.scanOne(ctx, query, id)
}

// GetByUsername fetches a user by username (case-insensitive).
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	const query = `
		SELECT id, fullname, email, username, password, role, active, created_at, updated_at
		FROM users
		WHERE LOWER(username) = LOWER($1)
	`
	return r.scanOne(ctx, query, username)
}

// List returns a paginated slice of users and total count.
func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]*domain.User, int64, error) {
	const countQuery = `SELECT COUNT(*) FROM users`
	var total int64
	if err := r.db.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, mapError(err)
	}

	const listQuery = `
		SELECT id, fullname, email, username, password, role, active, created_at, updated_at
		FROM users
		ORDER BY id ASC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(ctx, listQuery, limit, offset)
	if err != nil {
		return nil, 0, mapError(err)
	}
	defer rows.Close()

	users := make([]*domain.User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, mapError(err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, mapError(err)
	}

	return users, total, nil
}

// Update persists mutable fields of an existing user.
func (r *UserRepository) Update(ctx context.Context, user *domain.User) error {
	const query = `
		UPDATE users
		SET fullname = $1,
		    email = $2,
		    username = $3,
		    password = $4,
		    role = $5,
		    active = $6,
		    updated_at = NOW()
		WHERE id = $7
		RETURNING updated_at
	`
	err := r.db.QueryRow(ctx, query,
		user.Fullname,
		user.Email,
		user.Username,
		user.Password,
		string(user.Role),
		user.Active,
		user.ID,
	).Scan(&user.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUserNotFound
		}
		mapped := mapError(err)
		if errors.Is(mapped, domain.ErrConflict) {
			return fmt.Errorf("%w: %v", domain.ErrUserAlreadyExists, mapped)
		}
		return mapped
	}
	return nil
}

// ExistsByUsername checks if a username is already taken (case-insensitive).
func (r *UserRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(username) = LOWER($1))`
	var exists bool
	if err := r.db.QueryRow(ctx, query, username).Scan(&exists); err != nil {
		return false, mapError(err)
	}
	return exists, nil
}

// ExistsByEmail checks if an email is already taken (case-insensitive).
func (r *UserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = LOWER($1))`
	var exists bool
	if err := r.db.QueryRow(ctx, query, email).Scan(&exists); err != nil {
		return false, mapError(err)
	}
	return exists, nil
}

func (r *UserRepository) scanOne(ctx context.Context, query string, arg any) (*domain.User, error) {
	u, err := scanUser(r.db.QueryRow(ctx, query, arg))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, mapError(err)
	}
	return u, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(row rowScanner) (*domain.User, error) {
	var u domain.User
	var roleStr string
	if err := row.Scan(
		&u.ID,
		&u.Fullname,
		&u.Email,
		&u.Username,
		&u.Password,
		&roleStr,
		&u.Active,
		&u.CreatedAt,
		&u.UpdatedAt,
	); err != nil {
		return nil, err
	}
	u.Role = domain.Role(roleStr)
	return &u, nil
}
