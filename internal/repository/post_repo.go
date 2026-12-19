package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"blog-management-system/internal/model"
)

// PostRepo выполняет параметризованные SQL-операции с таблицей posts.
type PostRepo struct {
	db *sql.DB
}

// Проверка на этапе компиляции, что *PostRepo реализует PostRepository.
var _ PostRepository = (*PostRepo)(nil)

// NewPostRepo создает репозиторий поверх общего пула PostgreSQL приложения.
func NewPostRepo(db *sql.DB) *PostRepo {
	return &PostRepo{db: db}
}

// PostRepo.Create() создаёт пост в БД
func (r *PostRepo) Create(ctx context.Context, post *model.Post) error {
	const q = `
	INSERT INTO posts (title, content, author_id)
	VALUES ($1, $2, $3) 
	RETURNING id, created_at;
	`

	if err := r.db.QueryRowContext(
		ctx,
		q,
		post.Title,
		post.Content,
		post.AuthorID,
	).Scan(&post.ID, &post.CreatedAt); err != nil {
		return fmt.Errorf("create post: %w", err)
	}

	return nil
}

// PostRepo.GetByID() находит пост по id
func (r *PostRepo) GetByID(ctx context.Context, id int) (*model.Post, error) {
	const q = `
	SELECT id, title, content, author_id, created_at 
	FROM posts
	WHERE id = $1;
	`

	post := &model.Post{}

	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&post.ID,
		&post.Title,
		&post.Content,
		&post.AuthorID,
		&post.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("get post by id: %w", err)
	}

	return post, nil
}

// PostRepo.GetAll() показывает посты по указанному limit и offset
func (r *PostRepo) GetAll(ctx context.Context, limit, offset int) ([]*model.Post, error) {
	const q = `
	SELECT id, title, content, author_id, created_at
	FROM posts
	ORDER BY created_at DESC, id DESC
	LIMIT $1 OFFSET $2;
	`

	rows, err := r.db.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get all posts: %w", err)
	}

	posts := make([]*model.Post, 0, limit)

	defer rows.Close()

	for rows.Next() {
		post := &model.Post{}
		if err := rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.AuthorID,
			&post.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan post: %w", err)
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get all posts: %w", err)
	}

	return posts, nil
}

// PostRepo.GetTotalCount() возвращает общее количество постов
func (r *PostRepo) GetTotalCount(ctx context.Context) (int, error) {
	const q = `
	SELECT COUNT(*) FROM posts;
	`

	var totalCount int
	err := r.db.QueryRowContext(ctx, q).Scan(&totalCount)
	if err != nil {
		return 0, fmt.Errorf("get total count posts: %w", err)
	}

	return totalCount, nil
}

// PostRepo.Exists() проверяет существование поста по id
func (r *PostRepo) Exists(ctx context.Context, id int) (bool, error) {
	const q = `
		SELECT EXISTS (
		SELECT 1
		FROM posts
		WHERE id = $1
);
	`
	var exists bool

	if err := r.db.QueryRowContext(ctx, q, id).Scan(&exists); err != nil {
		return false, fmt.Errorf("exists post by id: %w", err)
	}

	return exists, nil
}

// PostRepo.GetByAuthorID() возвращает список постов автора
func (r *PostRepo) GetByAuthorID(ctx context.Context, authorID int, limit, offset int) ([]*model.Post, error) {
	const q = `
	SELECT id, title, content, author_id, created_at
	FROM posts
	WHERE author_id = $1
	ORDER BY created_at DESC, id DESC
	LIMIT $2 OFFSET $3;
	`

	rows, err := r.db.QueryContext(ctx, q, authorID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get posts by author_id: %w", err)
	}

	posts := make([]*model.Post, 0, limit)

	defer rows.Close()

	for rows.Next() {
		post := &model.Post{}
		if err := rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.AuthorID,
			&post.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan post: %w", err)
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get posts by author_id: %w", err)
	}

	return posts, nil
}

// PostRepo.GetTotalCountByAuthorID() возвращает количество постов автора
func (r *PostRepo) GetTotalCountByAuthorID(ctx context.Context, authorID int) (int, error) {
	const q = `
	SELECT COUNT(*) FROM posts WHERE author_id = $1;
	`

	var totalCount int
	err := r.db.QueryRowContext(ctx, q, authorID).Scan(&totalCount)
	if err != nil {
		return 0, fmt.Errorf("get total count posts by author_id: %w", err)
	}

	return totalCount, nil
}
