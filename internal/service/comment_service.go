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
// Различайте отсутствие поста и сбой репозитория; ошибки оборачивайте так, чтобы
// вызывающий слой мог определить исходную причину. HTTP и event остаются в handler.
// Пример: валидный текст + неизвестный postID -> ErrPostNotFound; repo.Create
// не должен вызываться, event формирует handler только после успеха.
func (s *CommentService) Create(ctx context.Context, userID, postID int, content string) (*model.Comment, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetByPost(): проверить postID > 0 и существование поста,
// проверить limit 1..100/offset >= 0, запросить страницу и полный count.
// Default limit/offset задает handler только если query-параметр отсутствовал;
// некорректное значение не подменяйте default. При ошибке любого вызова не
// возвращайте частичный успешный результат.
// Пример: если получение страницы прошло, а count завершился ошибкой, верните
// ошибку без частичного списка.
func (s *CommentService) GetByPost(ctx context.Context, postID, limit, offset int) ([]*model.Comment, int, error) {
	// TODO: реализовать
	return nil, 0, nil
}
