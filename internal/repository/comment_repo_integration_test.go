package repository_test

import (
	"blog-management-system/internal/model"
	"blog-management-system/internal/repository"
	"context"
	"database/sql"
	"testing"
	"time"
)

func assertCommentEqual(t *testing.T, got, want *model.Comment) {
	t.Helper()

	if got == nil {
		t.Fatal("got comment = nil, want comment")
	}

	if got.ID != want.ID {
		t.Errorf("got ID = %d, want ID = %d", got.ID, want.ID)
	}

	if got.Content != want.Content {
		t.Errorf("got Content = %q, want Content = %q", got.Content, want.Content)
	}

	if got.PostID != want.PostID {
		t.Errorf("got PostID = %d, want PostID = %d", got.PostID, want.PostID)
	}

	if got.AuthorID != want.AuthorID {
		t.Errorf("got AuthorID = %d, want AuthorID = %d", got.AuthorID, want.AuthorID)
	}

	if got.CreatedAt.IsZero() {
		t.Error("got CreatedAt is zero")
	}

	if !got.CreatedAt.Equal(want.CreatedAt.Truncate(time.Microsecond)) {
		t.Errorf("got CreatedAt = %v, want %v", got.CreatedAt, want.CreatedAt.Truncate(time.Microsecond))
	}
}

func createTestComment(t *testing.T, db *sql.DB, ctx context.Context) (*repository.CommentRepo, *model.Comment) {
	_, post := createTestPost(t, db, ctx)

	commentRepo := repository.NewCommentRepo(db)

	wantComment := createTestCommentForPost(t, db, ctx, commentRepo, post.ID, post.AuthorID)

	return commentRepo, wantComment
}

func createTestCommentForPost(
	t *testing.T,
	db *sql.DB,
	ctx context.Context,
	commentRepo *repository.CommentRepo,
	postID int,
	authorID int,
) *model.Comment {
	wantComment := model.Comment{
		Content:  "Test comment content",
		PostID:   postID,
		AuthorID: authorID,
	}

	if err := commentRepo.Create(ctx, &wantComment); err != nil {
		t.Fatalf("CommentRepo.Create() error = %v, want nil", err)
	}

	if wantComment.ID < 1 {
		t.Fatalf("wantComment.ID = %d, want wantComment.ID > 0", wantComment.ID)
	}

	if wantComment.CreatedAt.IsZero() {
		t.Fatal("wantComment.CreatedAt is zero")
	}

	t.Cleanup(func() {
		query := "DELETE FROM comments WHERE id = $1"
		if _, err := db.ExecContext(ctx, query, wantComment.ID); err != nil {
			t.Errorf("db.ExecContext() error = %v, want nil", err)
		}
	})

	return &wantComment
}

func TestCommentRepo_CreateAndGet(t *testing.T) {
	if !*runIntegration {
		t.Skip("integration test requires -integration flag")
	}

	db := newTestDB(t)
	ctx := context.Background()
	commentRepo, wantComment := createTestComment(t, db, ctx)

	gotComment, err := commentRepo.GetByID(ctx, wantComment.ID)
	if err != nil {
		t.Fatalf("CommentRepo.GetByID() error = %v, want nil", err)
	}
	assertCommentEqual(t, gotComment, wantComment)

	gotComment, err = commentRepo.GetByID(ctx, -1)
	if err != nil {
		t.Fatalf("CommentRepo.GetByID() error = %v, want nil", err)
	}

	if gotComment != nil {
		t.Errorf("CommentRepo.GetByID() = %v, want nil", gotComment)
	}
}

func TestCommentRepo_GetByPostID(t *testing.T) {
	if !*runIntegration {
		t.Skip("integration test requires -integration flag")
	}

	db := newTestDB(t)
	ctx := context.Background()
	commentRepo := repository.NewCommentRepo(db)

	_, postA := createTestPost(t, db, ctx)
	_, postB := createTestPost(t, db, ctx)

	commentA1 := createTestCommentForPost(t, db, ctx, commentRepo, postA.ID, postA.AuthorID)
	commentA2 := createTestCommentForPost(t, db, ctx, commentRepo, postA.ID, postA.AuthorID)
	commentA3 := createTestCommentForPost(t, db, ctx, commentRepo, postA.ID, postA.AuthorID)

	// Комментарий другого поста для проверки фильтрации по post_id.
	createTestCommentForPost(t, db, ctx, commentRepo, postB.ID, postB.AuthorID)

	wantComments := []*model.Comment{commentA1, commentA2, commentA3}

	gotComments, err := commentRepo.GetByPostID(ctx, postA.ID, 10, 0)
	if err != nil {
		t.Fatalf("CommentRepo.GetByPostID() error = %v, want nil", err)
	}

	if len(gotComments) != len(wantComments) {
		t.Fatalf("len(gotComments) = %d, want %d", len(gotComments), len(wantComments))
	}

	for i, gotComment := range gotComments {
		assertCommentEqual(t, gotComment, wantComments[i])
	}

	gotComments, err = commentRepo.GetByPostID(ctx, postA.ID, 2, 1)
	if err != nil {
		t.Fatalf("CommentRepo.GetByPostID() error = %v, want nil", err)
	}

	wantPage := wantComments[1:]
	if len(gotComments) != len(wantPage) {
		t.Fatalf("len(gotComments) = %d, want %d", len(gotComments), len(wantPage))
	}

	for i, gotComment := range gotComments {
		assertCommentEqual(t, gotComment, wantPage[i])
	}
}

func TestCommentRepo_GetCountByPostID(t *testing.T) {
	if !*runIntegration {
		t.Skip("integration test requires -integration flag")
	}

	db := newTestDB(t)
	ctx := context.Background()
	commentRepo := repository.NewCommentRepo(db)

	_, postA := createTestPost(t, db, ctx)
	_, postB := createTestPost(t, db, ctx)

	beforeCount, err := commentRepo.GetCountByPostID(ctx, postA.ID)
	if err != nil {
		t.Fatalf("CommentRepo.GetCountByPostID() error = %v, want nil", err)
	}

	wantDiff := 3
	for range wantDiff {
		createTestCommentForPost(t, db, ctx, commentRepo, postA.ID, postA.AuthorID)
	}

	afterCount, err := commentRepo.GetCountByPostID(ctx, postA.ID)
	if err != nil {
		t.Fatalf("CommentRepo.GetCountByPostID() error = %v, want nil", err)
	}

	gotDiff := afterCount - beforeCount

	if gotDiff != wantDiff {
		t.Fatalf("gotDiff = %d, want %d", gotDiff, wantDiff)
	}

	beforeCount, err = commentRepo.GetCountByPostID(ctx, postB.ID)
	if err != nil {
		t.Fatalf("CommentRepo.GetCountByPostID() error = %v, want nil", err)
	}

	wantDiff = 1
	for range wantDiff {
		createTestCommentForPost(t, db, ctx, commentRepo, postB.ID, postB.AuthorID)
	}

	afterCount, err = commentRepo.GetCountByPostID(ctx, postB.ID)
	if err != nil {
		t.Fatalf("CommentRepo.GetCountByPostID() error = %v, want nil", err)
	}

	gotDiff = afterCount - beforeCount

	if gotDiff != wantDiff {
		t.Fatalf("gotDiff = %d, want %d", gotDiff, wantDiff)
	}
}
