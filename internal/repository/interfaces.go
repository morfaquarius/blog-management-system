// Package repository объявляет контракты доступа к хранилищу и PostgreSQL-реализации.
package repository

import (
	"blog-management-system/internal/model"
	"context"
)

// UserRepository описывает только операции с пользователями, нужные
// регистрации, входу и получению профиля. Добавляйте сюда новые методы лишь
// вместе с соответствующей функцией сервиса и API, если она входит в scope.
type UserRepository interface {
	// Create создает нового пользователя в базе данных
	Create(ctx context.Context, user *model.User) error

	// GetByID получает пользователя по ID
	GetByID(ctx context.Context, id int) (*model.User, error)

	// GetByEmail получает пользователя по email
	GetByEmail(ctx context.Context, email string) (*model.User, error)

	// GetByUsername получает пользователя по username
	GetByUsername(ctx context.Context, username string) (*model.User, error)

	// ExistsByEmail проверяет существование пользователя по email
	ExistsByEmail(ctx context.Context, email string) (bool, error)

	// ExistsByUsername проверяет существование пользователя по username
	ExistsByUsername(ctx context.Context, username string) (bool, error)
}

// PostRepository описывает чтение и создание постов. Методы списков принимают
// limit и offset; проверку допустимого диапазона выполняет service до SQL.
type PostRepository interface {
	// Create создает новый пост
	Create(ctx context.Context, post *model.Post) error

	// GetByID получает пост по ID
	GetByID(ctx context.Context, id int) (*model.Post, error)

	// GetAll получает все посты с пагинацией
	// limit - количество записей на странице
	// offset - смещение от начала
	GetAll(ctx context.Context, limit, offset int) ([]*model.Post, error)

	// GetTotalCount получает общее количество постов
	GetTotalCount(ctx context.Context) (int, error)

	// Exists проверяет существование поста по ID
	Exists(ctx context.Context, id int) (bool, error)

	// GetByAuthorID получает посты определенного автора
	GetByAuthorID(ctx context.Context, authorID int, limit, offset int) ([]*model.Post, error)

	// GetTotalCountByAuthorID получает общее количество постов автора
	GetTotalCountByAuthorID(ctx context.Context, authorID int) (int, error)
}

// CommentRepository описывает создание комментариев и чтение комментариев
// конкретного поста. Проверка существования поста и диапазона пагинации
// выполняется в service, а SQL-запросы реализуются в CommentRepo.
type CommentRepository interface {
	// Create создает новый комментарий
	Create(ctx context.Context, comment *model.Comment) error

	// GetByID получает комментарий по ID
	GetByID(ctx context.Context, id int) (*model.Comment, error)

	// GetByPostID получает комментарии к посту с пагинацией
	GetByPostID(ctx context.Context, postID int, limit, offset int) ([]*model.Comment, error)

	// GetCountByPostID получает количество комментариев к посту
	GetCountByPostID(ctx context.Context, postID int) (int, error)
}
