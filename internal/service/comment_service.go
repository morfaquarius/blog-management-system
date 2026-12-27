package service

import (
	"blog-management-system/internal/errors/apperrors"
	"blog-management-system/internal/model"
	"blog-management-system/internal/repository"
	"context"
	"errors"
	"fmt"
	"strings"
)

// CommentService содержит бизнес-правила создания и чтения комментариев.
type CommentService struct {
	commentRepo repository.CommentRepository
	postRepo    repository.PostRepository
	userRepo    repository.UserRepository
}

var _ CommentServiceInterface = (*CommentService)(nil)

// NewCommentService связывает репозитории комментариев и постов
func NewCommentService(commentRepo repository.CommentRepository, postRepo repository.PostRepository, userRepo repository.UserRepository) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
		postRepo:    postRepo,
		userRepo:    userRepo,
	}
}

// Create() создаёт комментарий по переданному модели в запросе
func (s *CommentService) Create(ctx context.Context, userID, postID int, req *model.CommentCreateRequest) (*model.Comment, error) {
	if req == nil {
		return nil, apperrors.ErrInvalidInput
	}
	req.Content = strings.TrimSpace(req.Content)
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("validate comment request: %w", errors.Join(apperrors.ErrInvalidInput, err))
	}
	if userID <= 0 {
		return nil, apperrors.ErrInvalidUserID
	}
	if postID <= 0 {
		return nil, apperrors.ErrInvalidPostID
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	if user == nil {
		return nil, apperrors.ErrUserNotFound
	}

	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, fmt.Errorf("get post by id: %w", err)
	}
	if post == nil {
		return nil, apperrors.ErrPostNotFound
	}

	comment := &model.Comment{
		Content:  req.Content,
		PostID:   post.ID,
		AuthorID: user.ID,
	}

	if err := s.commentRepo.Create(ctx, comment); err != nil {
		return nil, fmt.Errorf("create comment: %w", err)
	}

	return comment, nil
}

// PostService.GetByPostID() возвращает все комментарии под постом и общее кол-во комментариев под постом в числовом формате
func (s *CommentService) GetByPostID(ctx context.Context, postID, limit, offset int) ([]*model.Comment, int, error) {
	if postID <= 0 {
		return nil, 0, apperrors.ErrInvalidPostID
	}
	if limit < 1 || limit > 100 {
		return nil, 0, apperrors.ErrInvalidPagination
	}
	if offset < 0 {
		return nil, 0, apperrors.ErrInvalidPagination
	}

	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, 0, fmt.Errorf("get post by id: %w", err)
	}
	if post == nil {
		return nil, 0, apperrors.ErrPostNotFound
	}

	comments, err := s.commentRepo.GetByPostID(ctx, postID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get comments by post id: %w", err)
	}

	count, err := s.commentRepo.GetCountByPostID(ctx, postID)
	if err != nil {
		return nil, 0, fmt.Errorf("get count comments by post id: %w", err)
	}

	return comments, count, nil
}
