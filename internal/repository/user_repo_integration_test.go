package repository_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"flag"
	"os"
	"strconv"
	"testing"
	"time"

	"blog-management-system/internal/database"
	"blog-management-system/internal/model"
	"blog-management-system/internal/repository"
)

var runIntegration = flag.Bool("integration", false, "run integration tests")

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	requiredEnv := []string{
		"DB_HOST",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"DB_SSLMODE",
	}

	for _, key := range requiredEnv {
		if os.Getenv(key) == "" {
			t.Fatalf("required environment variable %s is not set", key)
		}
	}

	if os.Getenv("DB_NAME") != "blog_test_db" {
		t.Fatalf("integration tests must use blog_test_db")
	}

	port, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil {
		t.Fatalf("invalid DB_PORT: %v", err)
	}

	cfg := database.Config{
		Host:     os.Getenv("DB_HOST"),
		Port:     port,
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		DBName:   os.Getenv("DB_NAME"),
		SSLMode:  os.Getenv("DB_SSLMODE"),
	}

	ctx := context.Background()

	db, err := database.NewPostgresDB(ctx, cfg)
	if err != nil {
		t.Fatalf("NewPostgresDB() error = %v", err)
	}
	t.Cleanup(func() {
		database.Close(db)
	})

	return db
}

func assertUserEqual(t *testing.T, got, want *model.User) {
	t.Helper()

	if got == nil {
		t.Fatal("got user = nil, want user")
	}

	if got.ID != want.ID {
		t.Errorf("got ID = %d, want ID = %d", got.ID, want.ID)
	}

	if got.Username != want.Username {
		t.Errorf("got Username = %q, want Username = %q", got.Username, want.Username)
	}

	if got.Email != want.Email {
		t.Errorf("got Email = %q, want Email = %q", got.Email, want.Email)
	}

	if got.Password != want.Password {
		t.Error("got Password does not match want Password")
	}

	if got.CreatedAt.IsZero() {
		t.Error("got CreatedAt is zero")
	}

	if !got.CreatedAt.Equal(want.CreatedAt.Truncate(time.Microsecond)) {
		t.Errorf("got CreatedAt = %v, want %v", got.CreatedAt, want.CreatedAt.Truncate(time.Microsecond))
	}
}

func createTestUser(t *testing.T, db *sql.DB, ctx context.Context) (*repository.UserRepo, *model.User) {
	userRepo := repository.NewUserRepo(db)

	wantUser := model.User{
		Username: "user_" + rand.Text()[:5],
		Email:    "user_" + rand.Text()[:5] + "@example.com",
		Password: "$2a$10$vI8aWBnW3fID.ZQ4/zo1G.q1lRps.9cGLcZEiGDMVr5yUP1KUOYTa",
	}

	if err := userRepo.Create(ctx, &wantUser); err != nil {
		t.Fatalf("UserRepo.Create() error = %v, want nil", err)
	}

	if wantUser.ID < 1 {
		t.Fatalf("user.ID = %d, want user.ID > 0", wantUser.ID)
	}

	if wantUser.CreatedAt.IsZero() {
		t.Fatal("wantUser.CreatedAt is zero")
	}

	t.Cleanup(func() {
		query := "DELETE FROM users WHERE id = $1"
		if _, err := db.ExecContext(ctx, query, wantUser.ID); err != nil {
			t.Errorf("db.ExecContext() error = %v, want nil", err)
		}
	})
	return userRepo, &wantUser
}

func TestUserRepo_CreateAndGet(t *testing.T) {
	if !*runIntegration {
		t.Skip("integration test requires -integration flag")
	}

	db := newTestDB(t)
	ctx := context.Background()
	userRepo, wantUser := createTestUser(t, db, ctx)

	gotUser, err := userRepo.GetByID(ctx, wantUser.ID)
	if err != nil {
		t.Fatalf("UserRepo.GetByID() error = %v, want nil", err)
	}
	assertUserEqual(t, gotUser, wantUser)

	gotUser, err = userRepo.GetByID(ctx, -1)
	if err != nil {
		t.Fatalf("UserRepo.GetByID() error = %v, want nil", err)
	}

	if gotUser != nil {
		t.Errorf("UserRepo.GetByID() = %v, want nil", gotUser)
	}

	gotUser, err = userRepo.GetByEmail(ctx, wantUser.Email)
	if err != nil {
		t.Fatalf("UserRepo.GetByEmail() error = %v, want nil", err)
	}
	assertUserEqual(t, gotUser, wantUser)

	gotUser, err = userRepo.GetByEmail(ctx, "user_"+rand.Text()[:10]+"@example.com")
	if err != nil {
		t.Fatalf("UserRepo.GetByEmail() error = %v, want nil", err)
	}

	if gotUser != nil {
		t.Errorf("UserRepo.GetByEmail() = %v, want nil", gotUser)
	}

	gotUser, err = userRepo.GetByUsername(ctx, wantUser.Username)
	if err != nil {
		t.Fatalf("UserRepo.GetByUsername() error = %v, want nil", err)
	}
	assertUserEqual(t, gotUser, wantUser)

	gotUser, err = userRepo.GetByUsername(ctx, "user_"+rand.Text()[:10])
	if err != nil {
		t.Fatalf("UserRepo.GetByUsername() error = %v, want nil", err)
	}

	if gotUser != nil {
		t.Errorf("UserRepo.GetByUsername() = %v, want nil", gotUser)
	}
}

func TestUserRepo_Exists(t *testing.T) {
	if !*runIntegration {
		t.Skip("integration test requires -integration flag")
	}

	db := newTestDB(t)
	ctx := context.Background()
	userRepo, wantUser := createTestUser(t, db, ctx)

	existsEmail, err := userRepo.ExistsByEmail(ctx, wantUser.Email)
	if err != nil {
		t.Fatalf("UserRepo.ExistsByEmail() error = %v, want nil", err)
	}

	if !existsEmail {
		t.Error("UserRepo.ExistsByEmail() = false, want true")
	}

	existsWrongEmail, err := userRepo.ExistsByEmail(ctx, "missing_"+rand.Text()[:5]+"@example.com")
	if err != nil {
		t.Fatalf("UserRepo.ExistsByEmail() error = %v, want nil", err)
	}

	if existsWrongEmail {
		t.Error("UserRepo.ExistsByEmail() = true, want false")
	}

	existsUsername, err := userRepo.ExistsByUsername(ctx, wantUser.Username)
	if err != nil {
		t.Fatalf("UserRepo.ExistsByUsername() error = %v, want nil", err)
	}

	if !existsUsername {
		t.Error("UserRepo.ExistsByUsername() = false, want true")
	}

	existsWrongUsername, err := userRepo.ExistsByUsername(ctx, "missing_"+rand.Text()[:5])
	if err != nil {
		t.Fatalf("UserRepo.ExistsByUsername() error = %v, want nil", err)
	}

	if existsWrongUsername {
		t.Error("UserRepo.ExistsByUsername() = true, want false")
	}

}
