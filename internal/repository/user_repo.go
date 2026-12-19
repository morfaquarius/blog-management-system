package repository

import (
	"blog-management-system/internal/model"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// UserRepo выполняет SQL-операции с users через database/sql.
type UserRepo struct {
	db *sql.DB
}

// Проверка на этапе компиляции, что *UserRepo реализует UserRepository.
var _ UserRepository = (*UserRepo)(nil)

// NewUserRepo создает PostgreSQL-репозиторий
func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

// UserRepo.Create() создаёт пользователя в БД
func (r *UserRepo) Create(ctx context.Context, user *model.User) error {
	const q = `
	INSERT INTO users (username, email, password)
	VALUES ($1, $2, $3) 
	RETURNING id, created_at;
	`

	if err := r.db.QueryRowContext(
		ctx,
		q,
		user.Username,
		user.Email,
		user.Password,
	).Scan(&user.ID, &user.CreatedAt); err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

// UserRepo.GetByID() находит пользователя по id
func (r *UserRepo) GetByID(ctx context.Context, id int) (*model.User, error) {
	const q = `
	SELECT id, username, email, password, created_at 
	FROM users
	WHERE id = $1;
	`

	user := &model.User{}

	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

// UserRepo.GetByEmail() находит пользователя по email
func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	const q = `
	SELECT id, username, email, password, created_at 
	FROM users
	WHERE lower(btrim(email)) = lower(btrim($1));
	`
	user := &model.User{}

	err := r.db.QueryRowContext(ctx, q, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}

	return user, nil
}

// UserRepo.GetByUsername() находит пользователя по username
func (r *UserRepo) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	const q = `
	SELECT id, username, email, password, created_at 
	FROM users
	WHERE username = $1;
	`
	user := &model.User{}

	err := r.db.QueryRowContext(ctx, q, username).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("get user by username: %w", err)
	}

	return user, nil
}

// UserRepo.ExistsByEmail() проверяет существование пользователя по email
func (r *UserRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	const q = `
		SELECT EXISTS (
		SELECT 1
		FROM users
		WHERE lower(btrim(email)) = lower(btrim($1))
);
	`
	var exists bool

	if err := r.db.QueryRowContext(ctx, q, email).Scan(&exists); err != nil {
		return false, fmt.Errorf("exists user by email: %w", err)
	}

	return exists, nil
}

// UserRepo.ExistsByUsername() проверяет существование пользователя по username
func (r *UserRepo) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	const q = `
		SELECT EXISTS (
    SELECT 1
    FROM users
    WHERE username = $1
);
	`
	var exists bool

	if err := r.db.QueryRowContext(ctx, q, username).Scan(&exists); err != nil {
		return false, fmt.Errorf("exists user by username: %w", err)
	}

	return exists, nil
}
