package service

import (
	"blog-management-system/internal/model"
	"blog-management-system/internal/repository"
	"context"
)

// CommentService содержит бизнес-правила создания и чтения комментариев.
type CommentService struct {
	repo     repository.CommentRepository
	postRepo repository.PostRepository
}

// NewCommentService связывает репозитории комментариев и постов; существование
// поста проверяется перед созданием комментария на уровне бизнес-логики.
func NewCommentService(repo repository.CommentRepository, postRepo repository.PostRepository) *CommentService {
	return &CommentService{
		repo:     repo,
		postRepo: postRepo,
	}
}

// TODO: Реализовать Create(): проверить userID/postID > 0, убедиться через
// postRepo.GetByID, что пост существует, проверить content после обрезки краевых
// пробелов и диапазон длины 1..1000, затем создать Comment. userID поступает из
// проверенного JWT-контекста, postID — из URL, поле JSON называется text.
// Верните сохраненную модель с ID; преобразование errors в HTTP и отправку
// event-события выполняют другие слои.
// Пример порядка: p, err := s.postRepo.GetByID(ctx, postID); обработайте err и
// p == nil до создания модели; затем c := &model.Comment{Content: content,
// PostID: postID, AuthorID: userID}, вызовите repo.Create и верните c.
// Добавьте apperrors и fmt, чтобы возвращать доменную not-found и оборачивать
// ошибки репозитория, не подменяя ими HTTP-ответы.
func (s *CommentService) Create(ctx context.Context, userID, postID int, content string) (*model.Comment, error) {
	// Порядок реализации: 1) отклонить userID/postID <= 0 и невалидный текст;
	// 2) проверить существование поста через postRepo.GetByID, различая not-found
	// и сбой БД; 3) собрать Comment только из аргументов сервиса; 4) сохранить
	// через repo.Create и при ошибке вернуть nil/error; 5) вернуть сохраненную
	// модель с ID. HTTP-маппинг и событие остаются в handler.
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetByPost(): проверить postID > 0 и существование поста,
// проверить limit 1..100/offset >= 0, запросить страницу и полный count.
// Default limit/offset задает handler только если query-параметр отсутствовал;
// некорректное значение не подменяйте default. При ошибке любого вызова не
// возвращайте частичный успешный результат.
// Шаблон, как для списка постов: items := repo.GetByPostID(...), total :=
// repo.GetCountByPostID(...); верните оба результата только если оба вызова
// успешны. При nil-слайсе репозитория нормализуйте ответ в пустой слайс.
func (s *CommentService) GetByPost(ctx context.Context, postID, limit, offset int) ([]*model.Comment, int, error) {
	// Порядок реализации: 1) проверить postID и существование поста; 2) проверить
	// limit/offset (defaults уже выставил handler); 3) получить items и count
	// отдельными запросами; 4) при любой ошибке вернуть nil, 0, error; 5) при
	// успехе вернуть items и total, включая пустой слайс для пустой страницы.
	// TODO: реализовать
	return nil, 0, nil
}
