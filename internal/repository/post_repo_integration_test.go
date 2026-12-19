package repository_test

import (
	"blog-management-system/internal/model"
	"blog-management-system/internal/repository"
	"context"
	"database/sql"
	"testing"
	"time"
)

func assertPostEqual(t *testing.T, got, want *model.Post) {
	t.Helper()

	if got == nil {
		t.Fatal("got post = nil, want post")
	}

	if got.ID != want.ID {
		t.Errorf("got ID = %d, want ID = %d", got.ID, want.ID)
	}

	if got.Title != want.Title {
		t.Errorf("got Title = %q, want Title = %q", got.Title, want.Title)
	}

	if got.Content != want.Content {
		t.Errorf("got Content = %q, want Content = %q", got.Content, want.Content)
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

func createTestPost(t *testing.T, db *sql.DB, ctx context.Context) (*repository.PostRepo, *model.Post) {
	_, user := createTestUser(t, db, ctx)

	postRepo := repository.NewPostRepo(db)

	wantPost := createTestPostForAuthor(t, db, ctx, postRepo, user.ID)

	return postRepo, wantPost
}

func createTestPostForAuthor(t *testing.T, db *sql.DB, ctx context.Context, postRepo *repository.PostRepo, authorID int) *model.Post {
	wantPost := model.Post{
		Title:    "Test post",
		Content:  "Test post content",
		AuthorID: authorID,
	}

	if err := postRepo.Create(ctx, &wantPost); err != nil {
		t.Fatalf("PostRepo.Create() error = %v, want nil", err)
	}

	if wantPost.ID < 1 {
		t.Fatalf("wantPost.ID = %d, want wantPost.ID > 0", wantPost.ID)
	}

	if wantPost.CreatedAt.IsZero() {
		t.Fatal("wantPost.CreatedAt is zero")
	}

	t.Cleanup(func() {
		query := "DELETE FROM posts WHERE id = $1"
		if _, err := db.ExecContext(ctx, query, wantPost.ID); err != nil {
			t.Errorf("db.ExecContext() error = %v, want nil", err)
		}
	})

	return &wantPost
}

func TestPostRepo_CreateAndGet(t *testing.T) {
	if !*runIntegration {
		t.Skip("integration test requires -integration flag")
	}

	db := newTestDB(t)
	ctx := context.Background()
	postRepo, wantPost := createTestPost(t, db, ctx)

	gotPost, err := postRepo.GetByID(ctx, wantPost.ID)
	if err != nil {
		t.Fatalf("PostRepo.GetByID() error = %v, want nil", err)
	}
	assertPostEqual(t, gotPost, wantPost)

	gotPost, err = postRepo.GetByID(ctx, -1)
	if err != nil {
		t.Fatalf("PostRepo.GetByID() error = %v, want nil", err)
	}

	if gotPost != nil {
		t.Errorf("PostRepo.GetByID() = %v, want nil", gotPost)
	}
}

func TestPostRepo_GetAll(t *testing.T) {
	if !*runIntegration {
		t.Skip("integration test requires -integration flag")
	}

	db := newTestDB(t)
	ctx := context.Background()
	postRepo, postA := createTestPost(t, db, ctx)
	_, postB := createTestPost(t, db, ctx)
	_, postC := createTestPost(t, db, ctx)
	wantPosts := []*model.Post{postC, postB, postA}

	gotPosts, err := postRepo.GetAll(ctx, 3, 0)
	if err != nil {
		t.Fatalf("PostRepo.GetAll() error = %v, want nil", err)
	}
	if len(gotPosts) != 3 {
		t.Fatalf("len(posts) = %d, want len(posts) == 3", len(gotPosts))
	}

	for i, gotPost := range gotPosts {
		wantPost := wantPosts[i]

		if gotPost.ID != wantPost.ID {
			t.Fatalf("gotPost.ID = %d, want %d", gotPost.ID, wantPost.ID)
		}
	}

	gotPosts, err = postRepo.GetAll(ctx, 2, 1)
	if err != nil {
		t.Fatalf("PostRepo.GetAll() error = %v, want nil", err)
	}
	if len(gotPosts) != 2 {
		t.Fatalf("len(posts) = %d, want len(posts) == 2", len(gotPosts))
	}

	wantPage := wantPosts[1:]
	for i, gotPost := range gotPosts {
		wantPost := wantPage[i]

		if gotPost.ID != wantPost.ID {
			t.Fatalf("gotPost.ID = %d, want %d", gotPost.ID, wantPost.ID)
		}
	}
}

func TestPostRepo_GetTotalCount(t *testing.T) {
	if !*runIntegration {
		t.Skip("integration test requires -integration flag")
	}

	db := newTestDB(t)
	postRepo := repository.NewPostRepo(db)
	ctx := context.Background()

	beforeTotalCount, err := postRepo.GetTotalCount(ctx)
	if err != nil {
		t.Fatalf("PostRepo.GetTotalCount() error = %v, want nil", err)
	}

	wantDiff := 3
	for range wantDiff {
		createTestPost(t, db, ctx)
	}

	afterTotalCount, err := postRepo.GetTotalCount(ctx)
	if err != nil {
		t.Fatalf("PostRepo.GetTotalCount() error = %v, want nil", err)
	}

	gotDiff := afterTotalCount - beforeTotalCount

	if gotDiff != wantDiff {
		t.Fatalf("gotDiff = %d, want %d", gotDiff, wantDiff)
	}
}

func TestPostRepo_Exists(t *testing.T) {
	if !*runIntegration {
		t.Skip("integration test requires -integration flag")
	}

	db := newTestDB(t)
	ctx := context.Background()
	postRepo, post := createTestPost(t, db, ctx)

	exists, err := postRepo.Exists(ctx, post.ID)
	if err != nil {
		t.Fatalf("PostRepo.Exists() error = %v, want nil", err)
	}

	if !exists {
		t.Error("PostRepo.Exists() = false, want true")
	}

	notExists, err := postRepo.Exists(ctx, post.ID+100)
	if err != nil {
		t.Fatalf("PostRepo.Exists() error = %v, want nil", err)
	}

	if notExists {
		t.Error("PostRepo.Exists() = true, want false")
	}
}

func TestPostRepo_GetByAuthorID(t *testing.T) {
	if !*runIntegration {
		t.Skip("integration test requires -integration flag")
	}

	db := newTestDB(t)
	ctx := context.Background()
	postRepo := repository.NewPostRepo(db)

	_, authorA := createTestUser(t, db, ctx)
	_, authorB := createTestUser(t, db, ctx)

	postA1 := createTestPostForAuthor(t, db, ctx, postRepo, authorA.ID)
	postA2 := createTestPostForAuthor(t, db, ctx, postRepo, authorA.ID)
	postA3 := createTestPostForAuthor(t, db, ctx, postRepo, authorA.ID)

	// Тестовый postB1 от имени другого автора для проверки фильтрации по авторам
	createTestPostForAuthor(t, db, ctx, postRepo, authorB.ID)

	wantPosts := []*model.Post{postA3, postA2, postA1}

	gotPosts, err := postRepo.GetByAuthorID(ctx, authorA.ID, 10, 0)
	if err != nil {
		t.Fatalf("PostRepo.GetByAuthorID() error = %v, want nil", err)
	}

	if len(gotPosts) != 3 {
		t.Fatalf("len(posts) = %d, want len(posts) == 3", len(gotPosts))
	}

	for _, gotPost := range gotPosts {
		if gotPost.AuthorID != authorA.ID {
			t.Errorf("post.AuthorID = %d, want %d", gotPost.AuthorID, authorA.ID)
		}
	}

	for i, gotPost := range gotPosts {
		wantPost := wantPosts[i]

		if gotPost.ID != wantPost.ID {
			t.Fatalf("gotPost.ID = %d, want %d", gotPost.ID, wantPost.ID)
		}
	}

	gotPosts, err = postRepo.GetByAuthorID(ctx, authorA.ID, 2, 1)
	if err != nil {
		t.Fatalf("PostRepo.GetByAuthorID() error = %v, want nil", err)
	}

	if len(gotPosts) != 2 {
		t.Fatalf("len(posts) = %d, want len(posts) == 2", len(gotPosts))
	}

	for _, gotPost := range gotPosts {
		if gotPost.AuthorID != authorA.ID {
			t.Errorf("post.AuthorID = %d, want %d", gotPost.AuthorID, authorA.ID)
		}
	}

	wantPage := wantPosts[1:]
	for i, gotPost := range gotPosts {
		wantPost := wantPage[i]

		if gotPost.ID != wantPost.ID {
			t.Fatalf("gotPost.ID = %d, want %d", gotPost.ID, wantPost.ID)
		}
	}
}

func TestPostRepo_GetTotalCountByAuthorID(t *testing.T) {
	if !*runIntegration {
		t.Skip("integration test requires -integration flag")
	}

	db := newTestDB(t)
	ctx := context.Background()
	postRepo := repository.NewPostRepo(db)

	_, authorA := createTestUser(t, db, ctx)
	_, authorB := createTestUser(t, db, ctx)

	beforeTotalCount, err := postRepo.GetTotalCountByAuthorID(ctx, authorA.ID)
	if err != nil {
		t.Fatalf("PostRepo.GetTotalCountByAuthorID() error = %v, want nil", err)
	}

	wantDiff := 3
	for range wantDiff {
		createTestPostForAuthor(t, db, ctx, postRepo, authorA.ID)
	}

	afterTotalCount, err := postRepo.GetTotalCountByAuthorID(ctx, authorA.ID)
	if err != nil {
		t.Fatalf("PostRepo.GetTotalCountByAuthorID() error = %v, want nil", err)
	}

	gotDiff := afterTotalCount - beforeTotalCount

	if gotDiff != wantDiff {
		t.Fatalf("gotDiff = %d, want %d", gotDiff, wantDiff)
	}

	beforeTotalCount, err = postRepo.GetTotalCountByAuthorID(ctx, authorB.ID)
	if err != nil {
		t.Fatalf("PostRepo.GetTotalCountByAuthorID() error = %v, want nil", err)
	}

	wantDiff = 1
	for range wantDiff {
		createTestPostForAuthor(t, db, ctx, postRepo, authorB.ID)
	}

	afterTotalCount, err = postRepo.GetTotalCountByAuthorID(ctx, authorB.ID)
	if err != nil {
		t.Fatalf("PostRepo.GetTotalCountByAuthorID() error = %v, want nil", err)
	}

	gotDiff = afterTotalCount - beforeTotalCount

	if gotDiff != wantDiff {
		t.Fatalf("gotDiff = %d, want %d", gotDiff, wantDiff)
	}
}
