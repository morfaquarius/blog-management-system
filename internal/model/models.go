// Package model содержит внутренние сущности БД и публичные DTO HTTP API.
package model

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
)

// User представляет внутреннюю запись пользователя. Поле Password содержит
// bcrypt-хеш и исключено из JSON; наружу отдавайте UserResponse, а не User.
type User struct {
	ID        int       `json:"id" db:"id"`
	Username  string    `json:"username" db:"username"`
	Email     string    `json:"email" db:"email"`
	Password  string    `json:"-" db:"password"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Post представляет сохраненный пост и его связь с автором.
type Post struct {
	ID        int       `json:"id" db:"id"`
	Title     string    `json:"title" db:"title"`
	Content   string    `json:"content" db:"content"`
	AuthorID  int       `json:"author_id" db:"author_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Comment представляет запись комментария в PostgreSQL.
// Внешнее API называет поле Content как "text".
type Comment struct {
	ID        int       `json:"id" db:"id"`
	Content   string    `json:"text" db:"content"`
	PostID    int       `json:"post_id" db:"post_id"`
	AuthorID  int       `json:"author_id" db:"author_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// UserCreateRequest — входной JSON DTO регистрации; пароли никогда не
// возвращаются в ответах и не записываются в журнал.
type UserCreateRequest struct {
	Username string `json:"username" validate:"required,notblank,notrimmed,min=3,max=50"`
	Email    string `json:"email" validate:"required,notblank,email"`
	Password string `json:"password" validate:"required,notblank,min=6"`
}

// UserLoginRequest — входной JSON DTO для входа по email и паролю.
type UserLoginRequest struct {
	Email    string `json:"email" validate:"required,notblank,email"`
	Password string `json:"password" validate:"required,notblank"`
}

// PostCreateRequest описывает тело создания поста. AuthorID намеренно отсутствует:
// автор определяется только по проверенному JWT-контексту.
type PostCreateRequest struct {
	Title   string `json:"title" validate:"required,notblank,min=1,max=200"`
	Content string `json:"content" validate:"required,notblank,min=1"`
}

// CommentCreateRequest принимает text; ID поста берется из URL.
type CommentCreateRequest struct {
	Content string `json:"text" validate:"required,notblank,min=1,max=1000"`
}

// UserResponse содержит только безопасные для клиента поля пользователя.
type UserResponse struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// TokenResponse возвращается после успешной регистрации или входа.
type TokenResponse struct {
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expires_at"`
	User      UserResponse `json:"user"`
}

// PostResponse задает публичную JSON-форму поста API.
type PostResponse struct {
	ID        int       `json:"id"`
	AuthorID  int       `json:"author_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// CommentResponse задает публичную JSON-форму комментария; поле Content
// сериализуется под именем text в соответствии с контрактом API.
type CommentResponse struct {
	ID        int       `json:"id"`
	PostID    int       `json:"post_id"`
	AuthorID  int       `json:"author_id"`
	Content   string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

// ToResponse() преобразует User в UserResponse
func (u *User) ToResponse() UserResponse {
	return UserResponse{ID: u.ID, Username: u.Username, Email: u.Email, CreatedAt: u.CreatedAt}
}

// validate экземпляр валидатора
var validate = newValidator()

// newValidator() конструктор инициализации валидатора
func newValidator() *validator.Validate {
	v := validator.New()
	if err := v.RegisterValidation("notblank", func(fl validator.FieldLevel) bool {
		return strings.TrimSpace(fl.Field().String()) != ""
	}); err != nil {
		panic(fmt.Errorf("register notblank validation: %w", err))
	}
	if err := v.RegisterValidation("notrimmed", func(fl validator.FieldLevel) bool {
		value := fl.Field().String()
		return value == strings.TrimSpace(value)
	}); err != nil {
		panic(fmt.Errorf("register notrimmed validation: %w", err))
	}
	return v
}

// UserCreateRequest.Validate() валидирует запрос на регистрацию аккаунта
func (r *UserCreateRequest) Validate() error {
	if err := validate.Struct(r); err != nil {
		return fmt.Errorf("user create request validation: %w", err)
	}
	return nil
}

// UserLoginRequest.Validate() валидирует запрос на авторизацию аккаунта
func (r *UserLoginRequest) Validate() error {
	if err := validate.Struct(r); err != nil {
		return fmt.Errorf("user login request validation: %w", err)
	}
	return nil
}

// PostCreateRequest.Validate() валидирует запрос на создание поста
func (r *PostCreateRequest) Validate() error {
	if err := validate.Struct(r); err != nil {
		return fmt.Errorf("post create request validation: %w", err)
	}
	return nil
}

// CommentCreateRequest.Validate() валидирует запрос на создание комментария
func (r *CommentCreateRequest) Validate() error {
	if err := validate.Struct(r); err != nil {
		return fmt.Errorf("comment create request validation: %w", err)
	}
	return nil
}
