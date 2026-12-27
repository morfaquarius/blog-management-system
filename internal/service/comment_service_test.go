package service

import (
	"blog-management-system/internal/errors/apperrors"
	"blog-management-system/internal/model"
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestCommentService_Create(t *testing.T) {
	user := &model.User{
		ID: 1,
	}

	post := &model.Post{
		ID: 2,
	}

	validReq := &model.CommentCreateRequest{
		Content: "Test comment",
	}

	getUserErr := errors.New("get user error")
	getPostErr := errors.New("get post error")
	createErr := errors.New("create comment error")

	tests := []struct {
		name         string
		userID       int
		postID       int
		req          *model.CommentCreateRequest
		wantErr      error
		getUserErr   error
		getPostErr   error
		createErr    error
		userNotFound bool
		postNotFound bool
	}{
		{
			name:   "success",
			userID: 1,
			postID: 2,
			req:    validReq,
		},
		{
			name:    "nil request",
			userID:  1,
			postID:  2,
			req:     nil,
			wantErr: apperrors.ErrInvalidInput,
		},
		{
			name:   "invalid request",
			userID: 1,
			postID: 2,
			req: &model.CommentCreateRequest{
				Content: "   ",
			},
			wantErr: apperrors.ErrInvalidInput,
		},
		{
			name:    "invalid user ID",
			userID:  0,
			postID:  2,
			req:     validReq,
			wantErr: apperrors.ErrInvalidUserID,
		},
		{
			name:    "invalid post ID",
			userID:  1,
			postID:  0,
			req:     validReq,
			wantErr: apperrors.ErrInvalidPostID,
		},
		{
			name:       "get user error",
			userID:     1,
			postID:     2,
			req:        validReq,
			getUserErr: getUserErr,
			wantErr:    getUserErr,
		},
		{
			name:         "user not found",
			userID:       1,
			postID:       2,
			req:          validReq,
			wantErr:      apperrors.ErrUserNotFound,
			userNotFound: true,
		},
		{
			name:       "get post error",
			userID:     1,
			postID:     2,
			req:        validReq,
			getPostErr: getPostErr,
			wantErr:    getPostErr,
		},
		{
			name:         "post not found",
			userID:       1,
			postID:       2,
			req:          validReq,
			wantErr:      apperrors.ErrPostNotFound,
			postNotFound: true,
		},
		{
			name:      "create comment error",
			userID:    1,
			postID:    2,
			req:       validReq,
			createErr: createErr,
			wantErr:   createErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &fakeUserRepo{
				user:   user,
				getErr: tt.getUserErr,
			}

			if tt.userNotFound {
				userRepo.user = nil
			}

			postRepo := &fakePostRepo{
				post:   post,
				getErr: tt.getPostErr,
			}

			if tt.postNotFound {
				postRepo.post = nil
			}

			commentRepo := &fakeCommentRepo{
				createErr: tt.createErr,
			}

			svc := NewCommentService(commentRepo, postRepo, userRepo)

			gotComment, err := svc.Create(context.Background(), tt.userID, tt.postID, tt.req)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("Create() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Create() unexpected error = %v", err)
			}

			wantComment := &model.Comment{
				Content:  validReq.Content,
				PostID:   post.ID,
				AuthorID: user.ID,
			}

			if !reflect.DeepEqual(gotComment, wantComment) {
				t.Errorf("Create() comment = %+v, want %+v", gotComment, wantComment)
			}

			if !reflect.DeepEqual(commentRepo.comment, wantComment) {
				t.Errorf("Create() saved comment = %+v, want %+v", commentRepo.comment, wantComment)
			}
		})
	}
}

func TestCommentService_GetByPostID(t *testing.T) {
	post := &model.Post{
		ID: 2,
	}

	comments := []*model.Comment{
		{
			ID:       1,
			Content:  "First comment",
			PostID:   2,
			AuthorID: 1,
		},
		{
			ID:       2,
			Content:  "Second comment",
			PostID:   2,
			AuthorID: 2,
		},
	}

	getPostErr := errors.New("get post error")
	getByPostIDErr := errors.New("get comments error")
	getCountByPostIDErr := errors.New("get comments count error")

	tests := []struct {
		name                string
		postID              int
		limit               int
		offset              int
		getPostErr          error
		getByPostIDErr      error
		getCountByPostIDErr error
		postNotFound        bool
		wantErr             error
	}{
		{
			name:   "success",
			postID: 2,
			limit:  10,
			offset: 0,
		},
		{
			name:    "invalid post ID",
			postID:  0,
			limit:   10,
			offset:  0,
			wantErr: apperrors.ErrInvalidPostID,
		},
		{
			name:    "invalid limit",
			postID:  2,
			limit:   0,
			offset:  0,
			wantErr: apperrors.ErrInvalidPagination,
		},
		{
			name:    "invalid offset",
			postID:  2,
			limit:   10,
			offset:  -1,
			wantErr: apperrors.ErrInvalidPagination,
		},
		{
			name:       "get post error",
			postID:     2,
			limit:      10,
			offset:     0,
			getPostErr: getPostErr,
			wantErr:    getPostErr,
		},
		{
			name:         "post not found",
			postID:       2,
			limit:        10,
			offset:       0,
			postNotFound: true,
			wantErr:      apperrors.ErrPostNotFound,
		},
		{
			name:           "get comments error",
			postID:         2,
			limit:          10,
			offset:         0,
			getByPostIDErr: getByPostIDErr,
			wantErr:        getByPostIDErr,
		},
		{
			name:                "get comments count error",
			postID:              2,
			limit:               10,
			offset:              0,
			getCountByPostIDErr: getCountByPostIDErr,
			wantErr:             getCountByPostIDErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			postRepo := &fakePostRepo{
				post:   post,
				getErr: tt.getPostErr,
			}

			if tt.postNotFound {
				postRepo.post = nil
			}

			commentRepo := &fakeCommentRepo{
				comments:            comments,
				count:               2,
				getByPostIDErr:      tt.getByPostIDErr,
				getCountByPostIDErr: tt.getCountByPostIDErr,
			}

			svc := NewCommentService(commentRepo, postRepo, nil)

			gotComments, gotTotalCount, err := svc.GetByPostID(
				context.Background(),
				tt.postID,
				tt.limit,
				tt.offset,
			)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("GetByPostID() error = %v, want %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("GetByPostID() unexpected error: %v", err)
			}

			if !reflect.DeepEqual(gotComments, comments) {
				t.Errorf("GetByPostID() comments = %v, want %v", gotComments, comments)
			}

			if gotTotalCount != 2 {
				t.Errorf("GetByPostID() totalCount = %d, want %d", gotTotalCount, 2)
			}
		})
	}
}
