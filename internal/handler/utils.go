package handler

import (
	"net/http"
)

// ErrorResponse — стабильная внешняя форма JSON-ошибки. Внутренние тексты SQL,
// DSN, stack trace и секреты в Message не помещаются.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// TODO: Реализовать WriteError; вызывайте его только до отправки другого ответа:
//  1. Проверьте statusCode; некорректный диапазон замените на безопасный 500.
//  2. Сформируйте ErrorResponse: Error из http.StatusText, Message из безопасного
//     текста вызывающего слоя.
//  3. Установите application/json до WriteHeader, затем запишите статус один раз.
//  4. Закодируйте ровно один JSON-объект; ошибку encoder сообщите в server log,
//     но не пытайтесь перезаписать уже начатый ответ.
//
// Пример:
//
//	if statusCode < 400 || statusCode > 599 { statusCode = http.StatusInternalServerError }
//	w.Header().Set("Content-Type", "application/json")
//	w.WriteHeader(statusCode)
//	err := json.NewEncoder(w).Encode(ErrorResponse{
//	    Error: http.StatusText(statusCode), Message: message,
//	})
//
// Добавьте encoding/json и log; в HandleServiceError также нужны errors,
// apperrors и validator/v10. Ошибку Encode выведите только в серверный лог.
func WriteError(w http.ResponseWriter, message string, statusCode int) {
	// TODO: реализовать
}

// TODO: Реализовать HandleServiceError:
//  1. Если err == nil, ничего не записывайте и завершите вызов.
//  2. Для validator.ValidationErrors используйте errors.As и верните безопасный
//     JSON 400 с описанием полей, не раскрывая внутреннюю структуру.
//  3. Для доменных sentinel-ошибок используйте errors.Is и соответствующие
//     статусы из списка ниже:
//     - ErrUserAlreadyExists -> 409 Conflict
//     - ErrInvalidCredentials -> 401 Unauthorized
//     - ErrUserNotFound -> 404 Not Found
//     - ErrPostNotFound -> 404 Not Found
//     - ErrCommentNotFound -> 404 Not Found
//     - ErrInvalidPostID -> 400 Bad Request
//     - ErrForbidden -> 403 Forbidden
//     - ErrUnauthorized -> 401 Unauthorized
//
//  4. Неизвестные ошибки преобразуйте в общий 500; подробную причину логируйте
//     только на серверной стороне. Никогда не включайте SQL, DSN или stack trace
//     во внешний JSON.
//  5. В каждой ветке вызовите WriteError ровно один раз и сразу завершите функцию.
//
// Пример ветвления:
//
//	switch {
//	case errors.Is(err, apperrors.ErrUserAlreadyExists):
//	    WriteError(w, "user already exists", http.StatusConflict)
//	case errors.Is(err, apperrors.ErrUserNotFound):
//	    WriteError(w, "user not found", http.StatusNotFound)
//	default:
//	    WriteError(w, "internal server error", http.StatusInternalServerError)
//	}
//
// Перед switch проверьте err == nil; для validator.ValidationErrors используйте
// errors.As и возвращайте 400 без раскрытия внутреннего текста валидатора.
func HandleServiceError(w http.ResponseWriter, err error) {
	// TODO: реализовать
}
