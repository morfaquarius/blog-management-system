package handler

import (
	"blog-management-system/internal/logger"
	"blog-management-system/internal/service"
	"net/http"
)

// CommentHandler обрабатывает чтение/создание комментариев и регистрирует
// бизнес-события только после успешной записи в БД.
type CommentHandler struct {
	commentService service.CommentServiceInterface
	eventLogger    *logger.EventLogger
}

// NewCommentHandler связывает comment service с общим асинхронным event logger.
func NewCommentHandler(commentService service.CommentServiceInterface, eventLogger *logger.EventLogger) *CommentHandler {
	return &CommentHandler{
		commentService: commentService,
		eventLogger:    eventLogger,
	}
}

// Create обрабатывает защищенный POST /api/posts/{id}/comments. Реализуйте так:
//  1. Получите authorID только из проверенного context; postID прочитайте из URL
//     и преобразуйте через strconv.Atoi. Невалидный ID завершает запрос с 400.
//  2. Декодируйте JSON-поле text в DTO, проверьте тело и не доверяйте ID из JSON.
//  3. Вызовите commentService.Create с r.Context(), authorID, postID и text.
//  4. Передайте ошибку общему mapper-у; не отправляйте событие при ошибке.
//  5. После успешного сохранения верните CommentResponse/201 и отправьте событие
//     с authorID и ID созданного комментария (не ID поста).
//
// Формат события: user <authorID> created comment <commentID>. Для ответа
// используйте публичный model.CommentResponse, а не внутреннюю модель.
// Пример порядка: получить authorID из context и postID из URL -> вызвать
// service -> при ошибке завершиться без event -> при успехе сформировать DTO,
// вернуть 201 и отправить событие с ID созданного комментария.
func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	// TODO: реализовать
}

// GetByPost обрабатывает публичный GET /api/posts/{id}/comments. Реализуйте:
//  1. Прочитайте id из URL и верните 400, если он не число или <= 0.
//  2. Разберите limit/offset по правилам PostHandler.GetAll: defaults только
//     при отсутствии параметра; некорректные значения не заменяйте.
//  3. Вызовите commentService.GetByPost с r.Context() и передайте ошибку mapper-у.
//  4. При успехе верните {"items":[...],"total":N} с JSON Content-Type/200.
//
// Маршрут публичный и не требует JWT.
// Пример пагинации: отсутствующие query keys дают defaults; присутствующий
// ключ с пустым/повторным/нечисловым значением дает 400.
func (h *CommentHandler) GetByPost(w http.ResponseWriter, r *http.Request) {
	// TODO: реализовать
}

// respondWithJSON общий helper CommentHandler. Реализуйте:
// 1. Установите JSON Content-Type до записи тела.
// 2. Запишите статус один раз и закодируйте payload.
// 3. Ошибку Encode залогируйте; после начала ответа не отправляйте второй ответ.
// Используйте тот же порядок установки заголовка/статуса/Encode, что в
// PostHandler.respondWithJSON; не копируйте разные JSON-форматы в handlers.
func (h *CommentHandler) respondWithJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	// TODO: реализовать
}

// respondWithError создает общую форму JSON-ошибки:
// 1. Используйте безопасный текст, не включая сырую ошибку БД.
// 2. Соберите ErrorResponse и передайте respondWithJSON.
// Доменные ошибки направляйте в HandleServiceError для единого mapping статусов.
func (h *CommentHandler) respondWithError(w http.ResponseWriter, message string, statusCode int) {
	// TODO: реализовать
}
