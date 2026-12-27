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

// PostService содержит бизнес-правила создания и чтения постов.
type PostService struct {
	postRepo repository.PostRepository
	userRepo repository.UserRepository
}

// Проверка на этапе компиляции, что *PostService реализует PostServiceInterface.
var _ PostServiceInterface = (*PostService)(nil)

// NewPostService создает бизнес-сервис постов. Репозитории передаются снаружи,
// чтобы сервис не знал о конкретном SQL-драйвере и мог тестироваться с fake.
func NewPostService(postRepo repository.PostRepository, userRepo repository.UserRepository) *PostService {
	return &PostService{
		postRepo: postRepo,
		userRepo: userRepo,
	}
}

// PostService.Create() создаёт пост по переданному модели в запросе
func (s *PostService) Create(ctx context.Context, userID int, req *model.PostCreateRequest) (*model.Post, error) {
	if req == nil {
		return nil, apperrors.ErrInvalidInput
	}
	req.Title = strings.TrimSpace(req.Title)
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("validate post request: %w", errors.Join(apperrors.ErrInvalidInput, err))
	}
	if userID <= 0 {
		return nil, apperrors.ErrInvalidUserID
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	if user == nil {
		return nil, apperrors.ErrUserNotFound
	}

	post := &model.Post{
		Title:    req.Title,
		Content:  req.Content,
		AuthorID: user.ID,
	}

	if err := s.postRepo.Create(ctx, post); err != nil {
		return nil, fmt.Errorf("create post: %w", err)
	}

	return post, nil
}

// PostService.GetByID() возвращает пост по переданному ID
func (s *PostService) GetByID(ctx context.Context, id int) (*model.Post, error) {
	if id <= 0 {
		return nil, apperrors.ErrInvalidPostID
	}

	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get post by id: %w", err)
	}
	if post == nil {
		return nil, apperrors.ErrPostNotFound
	}

	return post, nil
}

// PostService.GetAll() возвращает все посты и общее кол-во постов в числовом формате
func (s *PostService) GetAll(ctx context.Context, limit, offset int) ([]*model.Post, int, error) {
	if limit < 1 || limit > 100 {
		return nil, 0, apperrors.ErrInvalidPagination
	}
	if offset < 0 {
		return nil, 0, apperrors.ErrInvalidPagination
	}

	posts, err := s.postRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get all posts: %w", err)
	}

	totalCount, err := s.postRepo.GetTotalCount(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("get total count posts: %w", err)
	}

	return posts, totalCount, nil
}

// PostService.GetByAuthor() возвращает все посты автора и общее кол-во постов автора в числовом формате
func (s *PostService) GetByAuthor(ctx context.Context, authorID int, limit, offset int) ([]*model.Post, int, error) {
	if authorID <= 0 {
		return nil, 0, apperrors.ErrInvalidAuthorID
	}
	if limit < 1 || limit > 100 {
		return nil, 0, apperrors.ErrInvalidPagination
	}
	if offset < 0 {
		return nil, 0, apperrors.ErrInvalidPagination
	}

	user, err := s.userRepo.GetByID(ctx, authorID)
	if err != nil {
		return nil, 0, fmt.Errorf("get author by id: %w", err)
	}
	if user == nil {
		return nil, 0, apperrors.ErrUserNotFound
	}

	posts, err := s.postRepo.GetByAuthorID(ctx, authorID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get posts by author id: %w", err)
	}

	totalCount, err := s.postRepo.GetTotalCountByAuthorID(ctx, authorID)
	if err != nil {
		return nil, 0, fmt.Errorf("get total count posts by author id: %w", err)
	}

	return posts, totalCount, nil
}
