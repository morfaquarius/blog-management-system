package repository

import (
	"blog-management-system/internal/model"
	"context"
	"database/sql"
)

// После rows.Next() обязательно проверьте rows.Err(): ошибка может возникнуть
// во время чтения результата, уже после успешного выполнения SQL-запроса.
// CommentRepo выполняет SQL-операции с comments и проверяет ошибки чтения строк.
type CommentRepo struct {
	db *sql.DB
}

// NewCommentRepo создает репозиторий комментариев на общем пуле PostgreSQL.
func NewCommentRepo(db *sql.DB) *CommentRepo {
	return &CommentRepo{db: db}
}

// TODO: Реализовать Create; на входе comment уже содержит автора из JWT и пост
// из URL:
//  1. Задайте UTC-время для CreatedAt.
//  2. Выполните параметризованный INSERT с явными столбцами и RETURNING id;
//     значение Content сохраните в SQL-столбец content.
//  3. Просканируйте ID в comment.ID. При ошибке БД верните обернутую ошибку,
//     включая FK-конфликт; не превращайте ошибку в успешный результат.
//  4. При успехе верните nil, оставив в модели созданные ID и время создания.
//
// Пример: `INSERT INTO comments (content, post_id, author_id, created_at)
// VALUES ($1, $2, $3, $4) RETURNING id`; передайте content/postID/authorID/now
// отдельными аргументами и вызовите QueryRowContext(...).Scan(&comment.ID).
func (r *CommentRepo) Create(ctx context.Context, comment *model.Comment) error {
	// TODO: реализовать
	return nil
}

// TODO: Реализовать GetByID:
// 1. Создайте model.Comment и SELECT с явным списком столбцов.
// 2. Выполните QueryRowContext с id-параметром и Scan в том же порядке.
// 3. Для sql.ErrNoRows верните nil, nil; остальные ошибки оберните через %w.
// 4. При успехе верните заполненный комментарий.
// SQL-шаблон: `SELECT id, content, post_id, author_id, created_at
// FROM comments WHERE id = $1`.
func (r *CommentRepo) GetByID(ctx context.Context, id int) (*model.Comment, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetByPostID:
//  1. Подготовьте SELECT по post_id с параметрами postID, limit, offset и
//     сортировкой created_at ASC, id ASC.
//  2. Выполните QueryContext, создайте пустой слайс и defer rows.Close().
//  3. В цикле просканируйте каждую строку в model.Comment и добавьте в слайс.
//  4. После цикла проверьте rows.Err(); при любой ошибке верните nil и ошибку.
//  5. Верните слайс и nil; при отсутствии строк результатом будет пустой слайс.
//
// SQL-шаблон: `SELECT id, content, post_id, author_id, created_at
// FROM comments WHERE post_id = $1 ORDER BY created_at ASC, id ASC
// LIMIT $2 OFFSET $3`. Используйте QueryContext и цикл rows.Next(), как в PostRepo.
func (r *CommentRepo) GetByPostID(ctx context.Context, postID int, limit, offset int) ([]*model.Comment, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetCountByPostID:
//  1. Выполните SELECT COUNT(*) FROM comments WHERE post_id = $1.
//  2. Передайте postID параметром и просканируйте в int.
//  3. Верните общее количество без limit/offset; при ошибке верните 0 и
//     обернутую ошибку с контекстом операции.
//
// Пример SQL: `SELECT COUNT(*) FROM comments WHERE post_id = $1`.
func (r *CommentRepo) GetCountByPostID(ctx context.Context, postID int) (int, error) {
	// TODO: реализовать
	return 0, nil
}
