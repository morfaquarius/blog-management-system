package service

import (
	"blog-management-system/internal/model"
	"context"
)

// PostServiceInterface задает бизнес-операции постов и позволяет подменять
// service fake-реализацией в тестах handler-пакета.
type PostServiceInterface interface {
	// Create принимает userID только из проверенного auth middleware.
	Create(ctx context.Context, userID int, req *model.PostCreateRequest) (*model.Post, error)

	// GetByID возвращает публично доступный пост или доменную ошибку not found.
	GetByID(ctx context.Context, id int) (*model.Post, error)

	// GetAll возвращает страницу постов и общее число записей до пагинации.
	GetAll(ctx context.Context, limit, offset int) ([]*model.Post, int, error)

	// GetByAuthor возвращает страницу одного автора; этот маршрут необязателен
	// и может быть оставлен как учебное расширение.
	GetByAuthor(ctx context.Context, authorID int, limit, offset int) ([]*model.Post, int, error)
}
