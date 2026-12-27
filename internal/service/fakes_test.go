package service

import (
	"context"

	"blog-management-system/internal/model"
	"blog-management-system/internal/repository"
)

type fakePostRepo struct {
	post                       *model.Post
	getByIDCalled              bool
	getErr                     error
	createErr                  error
	posts                      []*model.Post
	getAllErr                  error
	totalCount                 int
	getTotalCountErr           error
	exists                     bool
	existsErr                  error
	postsByAuthor              []*model.Post
	getByAuthorIDErr           error
	totalCountByAuthor         int
	getTotalCountByAuthorIDErr error
}

var _ repository.PostRepository = (*fakePostRepo)(nil)

func (r *fakePostRepo) GetByID(ctx context.Context, id int) (*model.Post, error) {
	r.getByIDCalled = true
	return r.post, r.getErr
}

func (r *fakePostRepo) Create(ctx context.Context, post *model.Post) error {
	return r.createErr
}

func (r *fakePostRepo) GetAll(ctx context.Context, limit, offset int) ([]*model.Post, error) {
	return r.posts, r.getAllErr
}

func (r *fakePostRepo) GetTotalCount(ctx context.Context) (int, error) {
	return r.totalCount, r.getTotalCountErr
}

func (r *fakePostRepo) Exists(ctx context.Context, id int) (bool, error) {
	return r.exists, r.existsErr
}

func (r *fakePostRepo) GetByAuthorID(ctx context.Context, authorID int, limit, offset int) ([]*model.Post, error) {
	return r.postsByAuthor, r.getByAuthorIDErr
}

func (r *fakePostRepo) GetTotalCountByAuthorID(ctx context.Context, authorID int) (int, error) {
	return r.totalCountByAuthor, r.getTotalCountByAuthorIDErr
}

type fakeUserRepo struct {
	user                *model.User
	getErr              error
	createErr           error
	getUserByEmail      *model.User
	getByEmailErr       error
	getUserByUsername   *model.User
	getByUsernameErr    error
	existsByEmail       bool
	existsByEmailErr    error
	existsByUsername    bool
	existsByUsernameErr error
}

var _ repository.UserRepository = (*fakeUserRepo)(nil)

func (r *fakeUserRepo) GetByID(ctx context.Context, id int) (*model.User, error) {
	return r.user, r.getErr
}

func (r *fakeUserRepo) Create(ctx context.Context, user *model.User) error {
	return r.createErr
}

func (r *fakeUserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	return r.getUserByEmail, r.getByEmailErr
}

func (r *fakeUserRepo) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	return r.getUserByUsername, r.getByUsernameErr
}

func (r *fakeUserRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	return r.existsByEmail, r.existsByEmailErr
}

func (r *fakeUserRepo) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	return r.existsByUsername, r.existsByUsernameErr
}

type fakeCommentRepo struct {
	comment             *model.Comment
	comments            []*model.Comment
	count               int
	createErr           error
	getByIDErr          error
	getByPostIDErr      error
	getCountByPostIDErr error
}

var _ repository.CommentRepository = (*fakeCommentRepo)(nil)

func (r *fakeCommentRepo) Create(ctx context.Context, comment *model.Comment) error {
	if r.createErr != nil {
		return r.createErr
	}

	r.comment = comment
	return nil
}

func (r *fakeCommentRepo) GetByID(ctx context.Context, id int) (*model.Comment, error) {
	return r.comment, r.getByIDErr
}

func (r *fakeCommentRepo) GetByPostID(ctx context.Context, postID, limit, offset int) ([]*model.Comment, error) {
	return r.comments, r.getByPostIDErr
}

func (r *fakeCommentRepo) GetCountByPostID(ctx context.Context, postID int) (int, error) {
	return r.count, r.getCountByPostIDErr
}
