// Package service реализует бизнес-правила между HTTP handlers и repositories.
package service

import (
	"blog-management-system/internal/model"
	"context"
)

// UserServiceInterface содержит операции пользователя, которые нужны HTTP-слою.
// Handler зависит от интерфейса, чтобы его можно было проверять с fake-сервисом
// без PostgreSQL и JWT-секрета.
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
