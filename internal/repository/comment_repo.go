package repository

import (
	"blog-management-system/internal/model"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// CommentRepo выполняет SQL-операции с comments и проверяет ошибки чтения строк.
type CommentRepo struct {
	db *sql.DB
}

// Проверка на этапе компиляции, что *CommentRepo реализует CommentRepository.
var _ CommentRepository = (*CommentRepo)(nil)

// NewCommentRepo создает репозиторий комментариев на общем пуле PostgreSQL.
func NewCommentRepo(db *sql.DB) *CommentRepo {
	return &CommentRepo{db: db}
}

// CommentRepo.Create() создаёт комментарий в БД
func (r *CommentRepo) Create(ctx context.Context, comment *model.Comment) error {
	const q = `
	INSERT INTO comments (content, post_id, author_id)
	VALUES ($1, $2, $3) 
	RETURNING id, created_at;
	`

	if err := r.db.QueryRowContext(
		ctx,
		q,
		comment.Content,
		comment.PostID,
		comment.AuthorID,
	).Scan(&comment.ID, &comment.CreatedAt); err != nil {
		return fmt.Errorf("create comment: %w", err)
	}

	return nil
}

// CommentRepo.GetByID() находит комментарий по id
func (r *CommentRepo) GetByID(ctx context.Context, id int) (*model.Comment, error) {
	const q = `
	SELECT id, content, post_id, author_id, created_at 
	FROM comments
	WHERE id = $1;
	`

	comment := &model.Comment{}

	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&comment.ID,
		&comment.Content,
		&comment.PostID,
		&comment.AuthorID,
		&comment.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get comment by id: %w", err)
	}

	return comment, nil
}

// PostRepo.GetByAuthorID() возвращает список комментариев поста
func (r *CommentRepo) GetByPostID(ctx context.Context, postID int, limit, offset int) ([]*model.Comment, error) {
	const q = `
	SELECT id, content, post_id, author_id, created_at
	FROM comments
	WHERE post_id = $1
	ORDER BY created_at ASC, id ASC
	LIMIT $2 OFFSET $3;
	`

	rows, err := r.db.QueryContext(ctx, q, postID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get comments by post_id: %w", err)
	}

	comments := make([]*model.Comment, 0, limit)

	defer rows.Close()

	for rows.Next() {
		comment := &model.Comment{}
		if err := rows.Scan(
			&comment.ID,
			&comment.Content,
			&comment.PostID,
			&comment.AuthorID,
			&comment.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan comment: %w", err)
		}
		comments = append(comments, comment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get comments by post_id: %w", err)
	}

	return comments, nil
}

// CommentRepo.GetCountByPostID() возвращает количество комментариев поста
func (r *CommentRepo) GetCountByPostID(ctx context.Context, postID int) (int, error) {
	const q = `
	SELECT COUNT(*) FROM comments WHERE post_id = $1;
	`

	var totalCount int
	err := r.db.QueryRowContext(ctx, q, postID).Scan(&totalCount)
	if err != nil {
		return 0, fmt.Errorf("get total count comments by post_id: %w", err)
	}

	return totalCount, nil
}
