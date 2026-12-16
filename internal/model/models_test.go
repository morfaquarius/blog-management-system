package model

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
)

func TestToResponse(t *testing.T) {
	user := User{
		ID:        1,
		Username:  "user",
		Email:     "user@example.com",
		Password:  "secret",
		CreatedAt: time.Now().UTC(),
	}

	wantUserResponse := UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}

	gotUserResponse := user.ToResponse()

	if gotUserResponse != wantUserResponse {
		t.Fatalf("TestToResponse() = %v, want %v", gotUserResponse, wantUserResponse)
	}

	gotData, err := json.Marshal(gotUserResponse)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	if strings.Contains(string(gotData), "secret") {
		t.Fatalf("JSON contains password: %s", gotData)
	}
}

var validationErrors validator.ValidationErrors

func TestUserCreateRequestValidate(t *testing.T) {
	baseUserCreateRequest := UserCreateRequest{
		Username: "user",
		Email:    "user@example.com",
		Password: "secret",
	}

	tests := []struct {
		name    string
		mutate  func(*UserCreateRequest)
		wantErr bool
	}{
		{
			name:    "valid request",
			wantErr: false,
		},
		{
			name: "username with leading space",
			mutate: func(r *UserCreateRequest) {
				r.Username = " user"
			},
			wantErr: true,
		},
		{
			name: "username with trailing space",
			mutate: func(r *UserCreateRequest) {
				r.Username = "user "
			},
			wantErr: true,
		},
		{
			name: "username with leading and trailing spaces",
			mutate: func(r *UserCreateRequest) {
				r.Username = " user "
			},
			wantErr: true,
		},
		{
			name: "username with internal space",
			mutate: func(r *UserCreateRequest) {
				r.Username = "user name"
			},
			wantErr: false,
		},
		{
			name: "empty username",
			mutate: func(r *UserCreateRequest) {
				r.Username = ""
			},
			wantErr: true,
		},
		{
			name: "username contains only spaces",
			mutate: func(r *UserCreateRequest) {
				r.Username = "   "
			},
			wantErr: true,
		},
		{
			name: "username exceeds maximum",
			mutate: func(r *UserCreateRequest) {
				r.Username = "gopher_panic_nil_pointer_dereference_in_the_warp_40000"
			},
			wantErr: true,
		},
		{
			name: "username below minimum",
			mutate: func(r *UserCreateRequest) {
				r.Username = "us"
			},
			wantErr: true,
		},
		{
			name: "empty email",
			mutate: func(r *UserCreateRequest) {
				r.Email = ""
			},
			wantErr: true,
		},
		{
			name: "email contains only spaces",
			mutate: func(r *UserCreateRequest) {
				r.Email = "   "
			},
			wantErr: true,
		},
		{
			name: "invalid email",
			mutate: func(r *UserCreateRequest) {
				r.Email = "user@@example..com"
			},
			wantErr: true,
		},
		{
			name: "empty password",
			mutate: func(r *UserCreateRequest) {
				r.Password = ""
			},
			wantErr: true,
		},
		{
			name: "password contains only spaces",
			mutate: func(r *UserCreateRequest) {
				r.Password = "   "
			},
			wantErr: true,
		},
		{
			name: "password below minimum",
			mutate: func(r *UserCreateRequest) {
				r.Password = "secrt"
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			userCreateRequest := baseUserCreateRequest
			if tc.mutate != nil {
				tc.mutate(&userCreateRequest)
			}
			err := userCreateRequest.Validate()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("UserCreateRequest.Validate() error = nil, want validation error, case: %s", tc.name)
				}
				if !errors.As(err, &validationErrors) {
					t.Fatalf("errors.As() = false, want true; error: %v, case: %s", err, tc.name)
				}
			} else {
				if err != nil {
					t.Fatalf("UserCreateRequest.Validate() error = %v, want nil, case: %s", err, tc.name)
				}
			}
		})
	}
}
func TestUserLoginRequestValidate(t *testing.T) {
	baseUserLoginRequest := UserLoginRequest{
		Email:    "user@example.com",
		Password: "secret",
	}

	tests := []struct {
		name    string
		mutate  func(*UserLoginRequest)
		wantErr bool
	}{
		{
			name:    "valid request",
			wantErr: false,
		},
		{
			name: "empty email",
			mutate: func(r *UserLoginRequest) {
				r.Email = ""
			},
			wantErr: true,
		},
		{
			name: "email contains only spaces",
			mutate: func(r *UserLoginRequest) {
				r.Email = "   "
			},
			wantErr: true,
		},
		{
			name: "invalid email",
			mutate: func(r *UserLoginRequest) {
				r.Email = "user@@example..com"
			},
			wantErr: true,
		},
		{
			name: "empty password",
			mutate: func(r *UserLoginRequest) {
				r.Password = ""
			},
			wantErr: true,
		},
		{
			name: "password contains only spaces",
			mutate: func(r *UserLoginRequest) {
				r.Password = "   "
			},
			wantErr: true,
		},
		{
			name: "valid password with padded spaces",
			mutate: func(r *UserLoginRequest) {
				r.Password = " secret "
			},
			wantErr: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			userLoginRequest := baseUserLoginRequest
			if tc.mutate != nil {
				tc.mutate(&userLoginRequest)
			}
			err := userLoginRequest.Validate()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("UserLoginRequest.Validate() error = nil, want validation error, case: %s", tc.name)
				}
			} else {
				if err != nil {
					t.Fatalf("UserLoginRequest.Validate() error = %v, want nil, case: %s", err, tc.name)
				}
			}
		})
	}
}
func TestPostCreateRequestValidate(t *testing.T) {
	basePostCreateRequest := PostCreateRequest{
		Title:   "Hello World",
		Content: "Lorem ipsum dolor sit amet, consectetur adipiscing elit",
	}

	tests := []struct {
		name    string
		mutate  func(*PostCreateRequest)
		wantErr bool
	}{
		{
			name:    "valid request",
			wantErr: false,
		},
		{
			name: "empty title",
			mutate: func(r *PostCreateRequest) {
				r.Title = ""
			},
			wantErr: true,
		},
		{
			name: "title contains only spaces",
			mutate: func(r *PostCreateRequest) {
				r.Title = "   "
			},
			wantErr: true,
		},
		{
			name: "title exceeds maximum",
			mutate: func(r *PostCreateRequest) {
				r.Title = strings.Repeat("a", 201)
			},
			wantErr: true,
		},
		{
			name: "valid title with one symbol",
			mutate: func(r *PostCreateRequest) {
				r.Title = "u"
			},
			wantErr: false,
		},
		{
			name: "empty content",
			mutate: func(r *PostCreateRequest) {
				r.Content = ""
			},
			wantErr: true,
		},
		{
			name: "content contains only spaces",
			mutate: func(r *PostCreateRequest) {
				r.Content = "   "
			},
			wantErr: true,
		},
		{
			name: "valid content with one symbol",
			mutate: func(r *PostCreateRequest) {
				r.Content = "u"
			},
			wantErr: false,
		},
		{
			name: "valid title with padded spaces",
			mutate: func(r *PostCreateRequest) {
				r.Title = " my post "
			},
			wantErr: false,
		},
		{
			name: "valid content with padded spaces",
			mutate: func(r *PostCreateRequest) {
				r.Content = " my content "
			},
			wantErr: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			postCreateRequest := basePostCreateRequest
			if tc.mutate != nil {
				tc.mutate(&postCreateRequest)
			}
			err := postCreateRequest.Validate()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("PostCreateRequest.Validate() error = nil, want validation error, case: %s", tc.name)
				}
			} else {
				if err != nil {
					t.Fatalf("PostCreateRequest.Validate() error = %v, want nil, case: %s", err, tc.name)
				}
			}
		})
	}
}
func TestCommentCreateRequestValidate(t *testing.T) {
	baseCommentCreateRequest := CommentCreateRequest{
		Content: "Lorem ipsum dolor sit amet, consectetur adipiscing elit",
	}

	tests := []struct {
		name    string
		mutate  func(*CommentCreateRequest)
		wantErr bool
	}{
		{
			name:    "valid request",
			wantErr: false,
		},
		{
			name: "content exceeds maximum",
			mutate: func(r *CommentCreateRequest) {
				r.Content = strings.Repeat("a", 1001)
			},
			wantErr: true,
		},
		{
			name: "empty content",
			mutate: func(r *CommentCreateRequest) {
				r.Content = ""
			},
			wantErr: true,
		},
		{
			name: "content contains only spaces",
			mutate: func(r *CommentCreateRequest) {
				r.Content = "   "
			},
			wantErr: true,
		},
		{
			name: "valid content with one symbol",
			mutate: func(r *CommentCreateRequest) {
				r.Content = "u"
			},
			wantErr: false,
		},
		{
			name: "valid content with 1000 symbols",
			mutate: func(r *CommentCreateRequest) {
				r.Content = strings.Repeat("a", 1000)
			},
			wantErr: false,
		},
		{
			name: "valid content with padded spaces",
			mutate: func(r *CommentCreateRequest) {
				r.Content = " my content "
			},
			wantErr: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			commentCreateRequest := baseCommentCreateRequest
			if tc.mutate != nil {
				tc.mutate(&commentCreateRequest)
			}
			err := commentCreateRequest.Validate()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("CommentCreateRequest.Validate() error = nil, want validation error, case: %s", tc.name)
				}
			} else {
				if err != nil {
					t.Fatalf("CommentCreateRequest.Validate() error = %v, want nil, case: %s", err, tc.name)
				}
			}
		})
	}
}
