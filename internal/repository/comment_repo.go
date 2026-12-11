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
// Передайте содержимое, ID поста, автора и время отдельными параметрами;
// Scan результата должен заполнить ID комментария.
// Подсказка: создайте строку комментария и получите сгенерированный id одним
// round-trip; не выполняйте отдельный SELECT последнего ID.
func (r *CommentRepo) Create(ctx context.Context, comment *model.Comment) error {
	// TODO: реализовать
	return nil
}

// TODO: Реализовать GetByID:
// 1. Создайте model.Comment и SELECT с явным списком столбцов.
// 2. Выполните QueryRowContext с id-параметром и Scan в том же порядке.
// 3. Для sql.ErrNoRows верните nil, nil; остальные ошибки оберните через %w.
// 4. При успехе верните заполненный комментарий.
// Выберите поля модели явно и передайте ID как параметр запроса.
// Проверочный сценарий: sql.ErrNoRows означает отсутствие комментария; другая
// ошибка чтения не должна превращаться в пустой результат.
func (r *CommentRepo) GetByID(ctx context.Context, id int) (*model.Comment, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetByPostID:
//  1. Выберите комментарии указанного поста с параметрами пагинации и
//     стабильной сортировкой created_at ASC, id ASC.
//  2. Выполните QueryContext, создайте пустой слайс и defer rows.Close().
//  3. В цикле просканируйте каждую строку в model.Comment и добавьте в слайс.
//  4. После цикла проверьте rows.Err(); при любой ошибке верните nil и ошибку.
//  5. Верните слайс и nil; при отсутствии строк результатом будет пустой слайс.
//
// Сохраняйте стабильный порядок created_at ASC, id ASC; передайте фильтр поста,
// limit и offset отдельными параметрами.
// Пример: две записи с одинаковым created_at должны иметь однозначный порядок
// по id на соседних запросах страниц.
func (r *CommentRepo) GetByPostID(ctx context.Context, postID int, limit, offset int) ([]*model.Comment, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetCountByPostID:
//  1. Подсчитайте все комментарии для заданного postID без пагинации.
//  2. Передайте postID параметром и просканируйте в int.
//  3. Верните общее количество без limit/offset; при ошибке верните 0 и
//     обернутую ошибку с контекстом операции.
//
// Запрос должен считать все комментарии поста, не только текущую страницу.
func (r *CommentRepo) GetCountByPostID(ctx context.Context, postID int) (int, error) {
	// TODO: реализовать
	return 0, nil
}
