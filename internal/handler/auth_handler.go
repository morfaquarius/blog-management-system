// Package handler преобразует HTTP-запросы в вызовы service и формирует JSON-ответы.
package handler

import (
	"blog-management-system/internal/service"
	"net/http"
)

// AuthHandler обрабатывает регистрацию и вход; бизнес-правила находятся в UserService.
type AuthHandler struct {
	userService service.UserServiceInterface
}

// NewAuthHandler создает handler с интерфейсом сервиса; SQL и правила
// регистрации/входа должны оставаться за пределами HTTP-слоя.
func NewAuthHandler(userService service.UserServiceInterface) *AuthHandler {
	return &AuthHandler{
		userService: userService,
	}
}

// Register обрабатывает POST /api/register. TODO:
//  1. Проверить метод и Content-Type, декодировать ровно один JSON-объект в
//     UserCreateRequest; некорректное тело не передавать сервису.
//  2. Вызвать Validate (или оставить проверку сервису, но не дублировать
//     противоречивые правила) и Register с r.Context().
//  3. Через HandleServiceError преобразовать доменную ошибку; при успехе вернуть
//     TokenResponse со статусом 201 и application/json.
//  4. Не сериализовать внутренний model.User/Password и после любого ответа
//     завершить функцию без повторной записи статуса/тела.
//
// Для Login используйте тот же шаблон, но http.StatusOK. В обоих методах
// проверяйте HTTP-метод до чтения тела. Добавьте encoding/json и
// blog-management-system/internal/model для Decode во входной DTO.
// Порядок на примере регистрации: POST/Content-Type -> decode DTO -> validation
// -> Register -> ошибка через mapper ИЛИ TokenResponse/201. Это схема ветвления,
// а не готовый код handler-а.
// Фрагмент декодирования: json.NewDecoder(r.Body) читает DTO; отдельно
// ограничьте размер тела и проверьте, что после объекта нет второго значения.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	// TODO: реализовать
}

// Login обрабатывает POST /api/login. Реализуйте его по шагам:
//  1. Проверьте POST и декодируйте одно JSON-тело в UserLoginRequest; при
//     поврежденном JSON верните 400 и сразу завершите handler.
//  2. Проверьте DTO и вызовите userService.Login(r.Context(), &req).
//  3. При ошибке вызовите HandleServiceError и завершите handler; неверный
//     email и неверный пароль должны дать одинаковый безопасный 401.
//  4. При успехе верните TokenResponse через respondWithJSON со статусом 200.
//  5. Не сериализуйте внутреннюю User-модель и не раскрывайте неизвестную ошибку.
//
// Используйте model.UserLoginRequest как входной DTO; ограничьте декодирование
// одним JSON-объектом и отклоняйте лишнее тело после него.
// Пример проверки края: тело с корректным объектом и вторым JSON-значением
// должно получить 400, а не приниматься как один запрос.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	// TODO: реализовать
}

// GetProfile — необязательное расширение. Если реализуете его:
// 1. Защитите маршрут RequireAuth и извлеките userID из request context.
// 2. При отсутствии/неверном ID верните JSON 401 и завершите handler.
// 3. Вызовите userService.GetByID с r.Context(); ошибку передайте mapper-у.
// 4. Преобразуйте пользователя через User.ToResponse и верните JSON/200.
// Используйте только идентификатор из аутентифицированного request context;
// если контекст не содержит корректный ID, верните JSON 401 и остановитесь.
func (h *AuthHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// TODO: реализовать получение профиля (опционально)
}

// respondWithJSON — общий helper для ответов AuthHandler. Реализуйте его так:
//  1. Установите Content-Type application/json до записи тела.
//  2. Запишите statusCode один раз через WriteHeader.
//  3. Закодируйте data и обработайте ошибку encoder через серверный logger.
//     Не пытайтесь заменить уже отправленный ответ новым статусом.
//
// Обработайте ошибку кодирования серверным logger; после начала ответа не
// пытайтесь заменить статус или записать второе тело.
func (h *AuthHandler) respondWithJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	// TODO: реализовать
}

// respondWithError строит единый ErrorResponse:
// 1. Возьмите безопасное сообщение и заранее выбранный HTTP-статус.
// 2. Заполните ErrorResponse, не включая сырую внутреннюю ошибку.
// 3. Делегируйте запись respondWithJSON ровно один раз.
// Доменные ошибки сначала сопоставляйте в HandleServiceError.
// Пример DTO ответа: поля Error и Message безопасны для клиента; исходную
// ошибку сервиса используйте только для выбора статуса/безопасного сообщения.
func (h *AuthHandler) respondWithError(w http.ResponseWriter, message string, statusCode int) {
	// TODO: реализовать
}
