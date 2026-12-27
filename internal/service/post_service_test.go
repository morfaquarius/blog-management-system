package service

import (
	"blog-management-system/internal/errors/apperrors"
	"blog-management-system/internal/model"
	"context"
	"errors"
	"slices"
	"testing"
)

func TestPostService_GetByID(t *testing.T) {
	wantPost := &model.Post{
		ID:       1,
		Title:    "Test post",
		Content:  "Test content",
		AuthorID: 1,
	}

	repoErr := errors.New("database connection failed")

	tests := []struct {
		name         string
		id           int
		post         *model.Post
		repoErr      error
		want         *model.Post
		wantErr      error
		wantRepoCall bool
	}{
		{
			name:         "success",
			id:           1,
			post:         wantPost,
			want:         wantPost,
			wantErr:      nil,
			wantRepoCall: true,
		},
		{
			name:         "invalid ID",
			id:           0,
			wantErr:      apperrors.ErrInvalidPostID,
			wantRepoCall: false,
		},
		{
			name:         "post not found",
			id:           999,
			post:         nil,
			wantErr:      apperrors.ErrPostNotFound,
			wantRepoCall: true,
		},
		{
			name:         "repository error",
			id:           1,
			repoErr:      repoErr,
			wantErr:      repoErr,
			wantRepoCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			postRepo := &fakePostRepo{
				post:   tt.post,
				getErr: tt.repoErr,
			}

			svc := NewPostService(postRepo, nil)

			gotPost, err := svc.GetByID(context.Background(), tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetByID() error = %v, want %v", err, tt.wantErr)
			}
			if postRepo.getByIDCalled != tt.wantRepoCall {
				t.Errorf("repository called = %v, want %v", postRepo.getByIDCalled, tt.wantRepoCall)
			}
			if tt.wantErr == nil && gotPost != tt.want {
				t.Errorf("GetByID() = %v, want %v", gotPost, tt.want)
			}
		})
	}

}

func TestPostService_GetAll(t *testing.T) {
	wantPosts := []*model.Post{
		{
			ID:       1,
			Title:    "Test post",
			Content:  "Test content",
			AuthorID: 1,
		},
	}
	wantTotalCount := 10
	getAllErr := errors.New("database connection failed")
	getTotalCountErr := errors.New("failed to get total count")
	tests := []struct {
		name             string
		limit            int
		offset           int
		posts            []*model.Post
		totalCount       int
		wantPosts        []*model.Post
		wantTotalCount   int
		getAllErr        error
		getTotalCountErr error
		wantErr          error
	}{
		{
			name:           "success",
			limit:          1,
			offset:         0,
			posts:          wantPosts,
			totalCount:     wantTotalCount,
			wantPosts:      wantPosts,
			wantTotalCount: wantTotalCount,
		},
		{
			name:    "invalid limit",
			limit:   0,
			wantErr: apperrors.ErrInvalidPagination,
		},
		{
			name:    "invalid offset",
			offset:  -1,
			wantErr: apperrors.ErrInvalidPagination,
		},
		{
			name:      "get all posts error",
			limit:     10,
			offset:    0,
			getAllErr: getAllErr,
			wantErr:   getAllErr,
		},
		{
			name:             "get total count error",
			limit:            10,
			offset:           0,
			posts:            wantPosts,
			getTotalCountErr: getTotalCountErr,
			wantErr:          getTotalCountErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			postRepo := &fakePostRepo{
				posts:            tt.posts,
				getAllErr:        tt.getAllErr,
				totalCount:       tt.totalCount,
				getTotalCountErr: tt.getTotalCountErr,
			}

			svc := NewPostService(postRepo, nil)

			gotPosts, gotTotalCount, err := svc.GetAll(context.Background(), tt.limit, tt.offset)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetAll() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if !slices.Equal(gotPosts, tt.wantPosts) {
				t.Errorf("GetAll() posts = %v, want %v", gotPosts, tt.wantPosts)
			}
			if gotTotalCount != tt.wantTotalCount {
				t.Errorf("GetAll() totalCount = %d, want %d", gotTotalCount, tt.wantTotalCount)
			}
		})
	}
}

func TestPostService_GetByAuthor(t *testing.T) {
	wantPosts := []*model.Post{
		{
			ID:       1,
			Title:    "Author post",
			Content:  "Test content",
			AuthorID: 1,
		},
	}
	wantTotalCount := 5
	getUserErr := errors.New("database connection failed")
	getPostsErr := errors.New("failed to get posts by author")
	getTotalCountErr := errors.New("failed to get total count")

	tests := []struct {
		name                       string
		authorID                   int
		limit                      int
		offset                     int
		user                       *model.User
		posts                      []*model.Post
		totalCount                 int
		getUserErr                 error
		getByAuthorIDErr           error
		getTotalCountByAuthorIDErr error
		wantPosts                  []*model.Post
		wantTotalCount             int
		wantErr                    error
	}{
		{
			name:           "success",
			authorID:       1,
			limit:          10,
			offset:         0,
			user:           &model.User{ID: 1},
			posts:          wantPosts,
			totalCount:     wantTotalCount,
			wantPosts:      wantPosts,
			wantTotalCount: wantTotalCount,
		},
		{
			name:     "invalid author ID",
			authorID: 0,
			limit:    10,
			offset:   0,
			wantErr:  apperrors.ErrInvalidAuthorID,
		},
		{
			name:     "invalid limit",
			authorID: 1,
			limit:    0,
			offset:   0,
			wantErr:  apperrors.ErrInvalidPagination,
		},
		{
			name:     "invalid offset",
			authorID: 1,
			limit:    10,
			offset:   -1,
			wantErr:  apperrors.ErrInvalidPagination,
		},
		{
			name:       "get author repository error",
			authorID:   1,
			limit:      10,
			offset:     0,
			getUserErr: getUserErr,
			wantErr:    getUserErr,
		},
		{
			name:     "author not found",
			authorID: 999,
			limit:    10,
			offset:   0,
			wantErr:  apperrors.ErrUserNotFound,
		},
		{
			name:             "get posts by author repository error",
			authorID:         1,
			limit:            10,
			offset:           0,
			user:             &model.User{ID: 1},
			getByAuthorIDErr: getPostsErr,
			wantErr:          getPostsErr,
		},
		{
			name:                       "get total count repository error",
			authorID:                   1,
			limit:                      10,
			offset:                     0,
			user:                       &model.User{ID: 1},
			posts:                      wantPosts,
			getTotalCountByAuthorIDErr: getTotalCountErr,
			wantErr:                    getTotalCountErr,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			postRepo := &fakePostRepo{
				postsByAuthor:              tt.posts,
				getByAuthorIDErr:           tt.getByAuthorIDErr,
				totalCountByAuthor:         tt.totalCount,
				getTotalCountByAuthorIDErr: tt.getTotalCountByAuthorIDErr,
			}

			userRepo := &fakeUserRepo{
				user:   tt.user,
				getErr: tt.getUserErr,
			}

			svc := NewPostService(postRepo, userRepo)

			gotPosts, gotTotalCount, err := svc.GetByAuthor(context.Background(), tt.authorID, tt.limit, tt.offset)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("GetByAuthor() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if !slices.Equal(gotPosts, tt.wantPosts) {
				t.Errorf("GetByAuthor() posts = %v, want %v", gotPosts, tt.wantPosts)
			}
			if gotTotalCount != tt.wantTotalCount {
				t.Errorf("GetByAuthor() totalCount = %d, want %d", gotTotalCount, tt.wantTotalCount)
			}

		})
	}
}

func TestPostService_Create(t *testing.T) {
	validReq := &model.PostCreateRequest{
		Title:   "Test post",
		Content: "Test content",
	}

	wantPost := &model.Post{
		Title:    "Test post",
		Content:  "Test content",
		AuthorID: 1,
	}
	getUserErr := errors.New("database connection failed")
	createErr := errors.New("failed to create post")

	tests := []struct {
		name       string
		userID     int
		req        *model.PostCreateRequest
		user       *model.User
		getUserErr error
		createErr  error
		want       *model.Post
		wantErr    error
	}{
		{
			name:   "success",
			userID: 1,
			req:    validReq,
			user: &model.User{
				ID: 1,
			},
			want: wantPost,
		},
		{
			name:    "nil request",
			userID:  1,
			req:     nil,
			wantErr: apperrors.ErrInvalidInput,
		},
		{
			name:   "invalid request",
			userID: 1,
			req: &model.PostCreateRequest{
				Title:   "",
				Content: "Test content",
			},
			wantErr: apperrors.ErrInvalidInput,
		},
		{
			name:    "invalid user ID",
			userID:  0,
			req:     validReq,
			wantErr: apperrors.ErrInvalidUserID,
		},
		{
			name:       "get user repository error",
			userID:     1,
			req:        validReq,
			getUserErr: getUserErr,
			wantErr:    getUserErr,
		},
		{
			name:    "user not found",
			userID:  999,
			req:     validReq,
			wantErr: apperrors.ErrUserNotFound,
		},
		{
			name:      "create post repository error",
			userID:    1,
			req:       validReq,
			user:      &model.User{ID: 1},
			createErr: createErr,
			wantErr:   createErr,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			postRepo := &fakePostRepo{
				createErr: tt.createErr,
			}
			userRepo := &fakeUserRepo{
				user:   tt.user,
				getErr: tt.getUserErr,
			}

			svc := NewPostService(postRepo, userRepo)

			gotPost, err := svc.Create(context.Background(), tt.userID, tt.req)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if gotPost == nil {
				t.Fatal("Create() returned nil post, want post")
			}
			if gotPost.Title != tt.want.Title {
				t.Errorf("Create() title = %q, want %q", gotPost.Title, tt.want.Title)
			}

			if gotPost.Content != tt.want.Content {
				t.Errorf("Create() content = %q, want %q", gotPost.Content, tt.want.Content)
			}

			if gotPost.AuthorID != tt.want.AuthorID {
				t.Errorf("Create() authorID = %d, want %d", gotPost.AuthorID, tt.want.AuthorID)
			}
		})
	}
}
