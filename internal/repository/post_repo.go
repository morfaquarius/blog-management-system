package repository

import (
	"blog-management-system/internal/model"
	"context"
	"database/sql"
)

// Для списков используйте стабильную сортировку (created_at и при необходимости
// id), иначе записи с одинаковым временем могут перемещаться между страницами.
// PostRepo выполняет параметризованные SQL-операции с таблицей posts.
type PostRepo struct {
	db *sql.DB
}

// NewPostRepo создает репозиторий поверх общего пула PostgreSQL приложения.
func NewPostRepo(db *sql.DB) *PostRepo {
	return &PostRepo{db: db}
}

// TODO: Реализовать Create. Начните с модели post, уже проверенной сервисом:
//  1. Получите одно время UTC и присвойте его post.CreatedAt.
//  2. Выполните параметризованный INSERT с явным списком столбцов и
//     RETURNING id; author_id берите из post, его ранее установил service.
//  3. Просканируйте возвращенный ID в post.ID. При SQL-ошибке верните ее с
//     контекстом операции через %w; не скрывайте уникальные/FK-конфликты.
//  4. При успехе верните nil: ожидаемый результат — заполненные ID и CreatedAt.
//     Событие не отправляйте: это делает handler после успешного возврата.
//
// Пример:
//
//	now := time.Now().UTC()
//	const q = `INSERT INTO posts (title, content, author_id, created_at)
//	    VALUES ($1, $2, $3, $4) RETURNING id`
//	err := r.db.QueryRowContext(ctx, q, post.Title, post.Content,
//	    post.AuthorID, now).Scan(&post.ID)
//
// Добавьте fmt и time; при успехе присвойте post.CreatedAt = now.
func (r *PostRepo) Create(ctx context.Context, post *model.Post) error {
	// TODO: реализовать
	return nil
}

// TODO: Реализовать GetByID:
//  1. Создайте пустую model.Post и подготовьте SELECT с явным списком полей.
//  2. Вызовите QueryRowContext с id как отдельным параметром и выполните Scan
//     в том же порядке, что столбцы в SELECT.
//  3. Если errors.Is(err, sql.ErrNoRows), верните nil, nil; любую другую ошибку
//     оберните через %w, чтобы service отличил сбой БД от отсутствия записи.
//  4. При успехе верните заполненный post и nil.
//
// Пример SQL: `SELECT id, title, content, author_id, created_at FROM posts WHERE id = $1`;
// Scan в порядке ID, Title, Content, AuthorID, CreatedAt.
func (r *PostRepo) GetByID(ctx context.Context, id int) (*model.Post, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetAll:
//  1. Подготовьте SELECT с явными полями, ORDER BY created_at DESC, id DESC,
//     LIMIT и OFFSET; limit/offset передайте параметрами, не вставляйте в SQL.
//  2. Выполните QueryContext; при ошибке верните nil и обернутую причину.
//  3. Создайте пустой непустой по nil-семантике слайс, defer rows.Close и
//     добавляйте в него каждую успешно просканированную запись.
//  4. После rows.Next проверьте rows.Err(); при ошибке верните nil и ошибку.
//  5. Верните страницу и nil. Ожидаемый результат без записей — пустой слайс.
//
// Шаблон обхода результата:
//
//	posts := make([]*model.Post, 0)
//	for rows.Next() {
//	    post := new(model.Post)
//	    if err := rows.Scan(&post.ID, &post.Title, &post.Content,
//	        &post.AuthorID, &post.CreatedAt); err != nil {
//	        return nil, fmt.Errorf("scan post: %w", err)
//	    }
//	    posts = append(posts, post)
//	}
//	if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate posts: %w", err) }
//
// Примените этот шаблон к результату QueryContext, после defer rows.Close().
func (r *PostRepo) GetAll(ctx context.Context, limit, offset int) ([]*model.Post, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetTotalCount:
//  1. Выполните SELECT COUNT(*) FROM posts через QueryRowContext без пагинации.
//  2. Просканируйте число в int; при ошибке запроса/Scan верните 0 и ошибку
//     с контекстом через %w.
//  3. При успехе верните полное количество постов и nil.
//
// Пример: `SELECT COUNT(*) FROM posts`; выполните
// r.db.QueryRowContext(ctx, q).Scan(&total).
func (r *PostRepo) GetTotalCount(ctx context.Context) (int, error) {
	// TODO: реализовать
	return 0, nil
}

// TODO: Реализовать Exists:
//  1. Используйте SELECT EXISTS (SELECT 1 FROM posts WHERE id = $1).
//  2. Передайте id отдельно в QueryRowContext и просканируйте результат в bool.
//  3. Верните значение проверки; при ошибке Scan верните false и ошибку с
//     контекстом. Не загружайте полную модель ради проверки существования.
//
// Пример SQL: `SELECT EXISTS (SELECT 1 FROM posts WHERE id = $1)`;
// Scan запишите в bool, а id передайте отдельным параметром.
func (r *PostRepo) Exists(ctx context.Context, id int) (bool, error) {
	// TODO: реализовать
	return false, nil
}

// TODO: Реализовать GetByAuthorID:
//  1. Возьмите алгоритм GetAll и добавьте WHERE author_id = $1.
//  2. Передайте authorID, limit и offset отдельными параметрами в правильном
//     порядке; сохраните ORDER BY created_at DESC, id DESC.
//  3. Закройте rows, просканируйте каждую запись, проверьте rows.Err().
//  4. Верните непустой по nil-семантике слайс; при ошибках верните nil и ошибку.
//
// Скелет запроса: `... FROM posts WHERE author_id = $1
// ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`; значения передайте
// как authorID, limit, offset и переиспользуйте цикл/Scan из GetAll.
func (r *PostRepo) GetByAuthorID(ctx context.Context, authorID int, limit, offset int) ([]*model.Post, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetTotalCountByAuthorID:
//  1. Выполните SELECT COUNT(*) FROM posts WHERE author_id = $1.
//  2. Передайте authorID параметром и просканируйте в int.
//  3. Верните количество всех постов автора, не только текущей страницы;
//     ошибку Scan оберните через %w.
//
// SQL-пример: `SELECT COUNT(*) FROM posts WHERE author_id = $1`.
func (r *PostRepo) GetTotalCountByAuthorID(ctx context.Context, authorID int) (int, error) {
	// TODO: реализовать
	return 0, nil
}
