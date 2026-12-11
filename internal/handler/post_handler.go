package handler

import (
	"blog-management-system/internal/logger"
	"blog-management-system/internal/service"
	"net/http"
)

// PostHandler обрабатывает HTTP-операции чтения/создания постов и отправляет
// события в асинхронный журнал после успешного сохранения.
type PostHandler struct {
	postService service.PostServiceInterface
	eventLogger *logger.EventLogger
}

// NewPostHandler связывает post service с общим event logger приложения.
func NewPostHandler(postService service.PostServiceInterface, eventLogger *logger.EventLogger) *PostHandler {
	return &PostHandler{
		postService: postService,
		eventLogger: eventLogger,
	}
}

// Create обрабатывает защищенный POST /api/posts. TODO:
//  1. Получить положительный authorID через middleware context; не доверять
//     author_id из JSON (отклоните неизвестные поля либо игнорируйте по контракту).
//  2. Декодировать один PostCreateRequest, проверить DTO и вызвать service.Create
//     с r.Context().
//  3. Ошибку передать в HandleServiceError; при успехе отправить событие строго
//     после сохранения и вернуть публичный PostResponse со статусом 201.
//  4. Не отправлять event при неуспехе и не допускать второго HTTP-ответа.
//
// После успешной записи отправьте событие с authorID и созданным post.ID.
// Ответ преобразуйте в публичный model.PostResponse; model.Post напрямую не
// кодируйте. Нужные импорты добавьте самостоятельно.
// Мини-сценарий: service error -> mapper и return; success -> event + public
// response + 201. Порядок важен: никаких событий до успешной записи.
func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	// TODO: реализовать
}

// GetByID обрабатывает публичный GET /api/posts/{id}. Реализуйте по шагам:
// 1. Прочитайте chi URL param "id", выполните strconv.Atoi и проверьте id > 0.
// 2. При ошибке пути верните JSON 400 и не вызывайте service.
// 3. Вызовите postService.GetByID(r.Context(), id); ошибку передайте mapper-у.
// 4. При успехе соберите PostResponse и верните JSON со статусом 200.
// Маршрут публичный: auth middleware на него не устанавливайте.
// Проверьте и преобразуйте URL-параметр до вызова сервиса; для ошибки пути
// верните 400 и завершите handler.
// Примеры: "abc", "0" и отрицательный ID отклоняются до вызова service;
// положительный числовой ID передается дальше.
func (h *PostHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// TODO: реализовать
}

// GetAll обрабатывает публичный GET /api/posts. Реализуйте по шагам:
//  1. Разберите limit/offset: defaults 10/0 применяйте только при отсутствии
//     ключа; повторный или нечисловой параметр должен дать JSON 400.
//  2. Проверьте limit в диапазоне 1..100 и offset >= 0; при ошибке завершите handler.
//  3. Вызовите postService.GetAll с r.Context(), limit и offset.
//  4. Передайте ошибку общему mapper-у; при успехе верните
//     {"items":[...],"total":N} с JSON Content-Type и статусом 200.
//
// Различайте отсутствующий параметр, одно корректное значение и повторяющиеся
// значения; defaults применяются только при полном отсутствии параметра.
// Примеры: limit отсутствует -> 10; limit=25 -> 25; limit=abc или два limit
// должны завершиться JSON 400.
func (h *PostHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	// TODO: реализовать
}

// GetByAuthor обслуживает необязательное расширение GET /api/posts/author/{authorID}.
// Если реализуете его:
//  1. Прочитайте authorID из chi URL params; проверьте преобразование в int и > 0.
//  2. Разберите limit/offset по правилам GetAll.
//  3. Вызовите postService.GetByAuthor и обработайте ошибку общим mapper-ом.
//  4. При успехе верните страницу и total в том же JSON-формате, что GetAll.
//  5. Зарегистрируйте после обязательных маршрутов и проверьте тестом, что chi
//     не трактует "author" как {id} у /api/posts/{id}.
//
// Получите authorID через chi URL params и проверьте его до вызова service.
func (h *PostHandler) GetByAuthor(w http.ResponseWriter, r *http.Request) {
	// TODO: реализовать
}

// respondWithJSON общий helper ответов PostHandler. Реализуйте по шагам:
//  1. Установите JSON Content-Type до отправки заголовков.
//  2. Запишите statusCode один раз, затем закодируйте payload.
//  3. Если Encode завершился ошибкой, сообщите о ней серверному logger; не
//     пытайтесь отправить второй статус или JSON-тело.
func (h *PostHandler) respondWithJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	// TODO: реализовать
}

// respondWithError создает общий JSON ErrorResponse:
// 1. Сформируйте безопасные Error и Message без деталей SQL/внутренней ошибки.
// 2. Передайте DTO и statusCode в respondWithJSON.
// Для ошибок сервиса используйте HandleServiceError, а не дублируйте mapping.
func (h *PostHandler) respondWithError(w http.ResponseWriter, message string, statusCode int) {
	// TODO: реализовать
}
