package service

import (
	"blog-management-system/internal/model"
	"context"
)

// CommentServiceInterface описывает операции комментариев, отделяя бизнес-логику
// от HTTP и позволяя тестировать handlers без подключения к БД.
type CommentServiceInterface interface {
	// Create получает userID из проверенного JWT, postID — из URL, а content —
	// из проверенного текстового поля запроса.
	Create(ctx context.Context, userID, postID int, content string) (*model.Comment, error)

	// GetByPost возвращает страницу комментариев и полный count для ответа API.
	GetByPost(ctx context.Context, postID, limit, offset int) ([]*model.Comment, int, error)
}
