// Package apperrors объявляет стабильные доменные ошибки для service-слоя.
package apperrors

import "errors"

var (
	ErrUnauthorized       = errors.New("user is not authenticated")
	ErrForbidden          = errors.New("user does not have access rights")
	ErrUserNotFound       = errors.New("user not found in the database")
	ErrUserAlreadyExists  = errors.New("user with this email/username already exists")
	ErrInvalidCredentials = errors.New("incorrect email or password when logging in")
	ErrPostNotFound       = errors.New("post not found in database")
	ErrInvalidPagination  = errors.New("invalid pagination parameters")
	ErrCommentNotFound    = errors.New("comment not found in database")
	ErrInvalidUserID      = errors.New("invalid user ID was provided")
	ErrInvalidPostID      = errors.New("invalid post ID was provided")
	ErrInvalidAuthorID    = errors.New("invalid author ID was provided")
	ErrInvalidInput       = errors.New("invalid input")
)
