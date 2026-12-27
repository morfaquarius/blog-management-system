// Package service реализует бизнес-правила между HTTP handlers и repositories.
package service

import (
	"blog-management-system/internal/model"
	"context"
)

// UserServiceInterface содержит операции пользователя, которые нужны HTTP-слою.
type UserServiceInterface interface {
	// Register валидирует и сохраняет пользователя, хеширует пароль и выдает JWT.
	Register(ctx context.Context, req *model.UserCreateRequest) (*model.TokenResponse, error)

	// Login проверяет учетные данные и возвращает токен без раскрытия деталей
	// о том, отсутствует email или неверен пароль.
	Login(ctx context.Context, req *model.UserLoginRequest) (*model.TokenResponse, error)

	// GetByID возвращает внутреннюю модель; перед HTTP-ответом преобразуйте ее
	// в публичный UserResponse, чтобы Password не попал в JSON.
	GetByID(ctx context.Context, id int) (*model.User, error)
}

// PostServiceInterface задает бизнес-операции постов и позволяет подменять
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

// CommentServiceInterface описывает операции комментариев
type CommentServiceInterface interface {
	// Create создаёт комментарий
	Create(ctx context.Context, userID, postID int, req *model.CommentCreateRequest) (*model.Comment, error)
	// GetByPost возвращает страницу комментариев и полный count для ответа API.
	GetByPostID(ctx context.Context, postID, limit, offset int) ([]*model.Comment, int, error)
}
