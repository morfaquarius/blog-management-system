// Package middleware содержит общие HTTP middleware для логирования,
// восстановления после panic и CORS.
package middleware

import (
	"log"
	"net/http"
)

// LoggingMiddleware хранит зависимости, общие для обработки HTTP-запросов.
type LoggingMiddleware struct {
	logger *log.Logger
}

// NewLoggingMiddleware создает middleware с общим серверным logger.
func NewLoggingMiddleware(logger *log.Logger) *LoggingMiddleware {
	return &LoggingMiddleware{logger: logger}
}

// TODO: Реализовать Logger:
//  1. Зафиксируйте время начала и оберните ResponseWriter в status recorder.
//  2. Передайте обернутый writer downstream handler; если статус не задан,
//     считайте ответ успешным (200).
//  3. После возврата залогируйте RemoteAddr, Method, URL.Path, итоговый статус
//     и time.Since(start).
//  4. Не записывайте query, Authorization, body или полный URL с секретами.
//
// Записывайте только адрес, метод, путь без query, итоговый статус и длительность.
// Пример итоговой записи: 127.0.0.1 | GET /api/posts | 200 | 12.5ms.
func (m *LoggingMiddleware) Logger(next http.Handler) http.Handler {
	// Обертка ResponseWriter должна фиксировать статус при WriteHeader; если
	// handler ничего не записал, HTTP подразумевает статус 200.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: реализовать
		next.ServeHTTP(w, r)
	})
}

// TODO: Реализовать Recovery:
//  1. Обеспечьте восстановление через defer/recover вокруг downstream handler.
//  2. При panic запишите stack trace в серверный лог, не отправляя его клиенту.
//  3. Если ответ еще не начат — верните безопасный JSON 500; если начат, не
//     записывайте второй статус/ответ.
//  4. После восстановления не запускайте цепочку handler повторно.
//
// При порядке Logger -> Recovery можно проверить wroteHeader у wrapper. Если
// wrapper отсутствует, добавьте собственный tracking writer, иначе нельзя
// надежно узнать, началась ли запись ответа.
// Проверочный сценарий: panic до записи ответа дает JSON 500; panic после
// отправки заголовков логируется, но не приводит ко второму ответу.
func (m *LoggingMiddleware) Recovery(next http.Handler) http.Handler {
	// Не раскрывайте клиенту детали panic. Если заголовки уже отправлены,
	// нельзя безопасно записать новый ответ со статусом 500.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: реализовать
		next.ServeHTTP(w, r)
	})
}

// TODO: Реализовать CORS:
//  1. Задайте документированный allowlist origin для окружений проекта.
//  2. Если Origin в allowlist, установите allow-origin, methods, headers и
//     Vary: Origin до вызова next.
//  3. Для OPTIONS обработайте preflight и верните пустой успешный ответ без next.
//  4. Для запрещенного origin не отражайте его в заголовке; документируйте, что
//     запрос продолжает обрабатываться, но браузер не разрешит доступ к ответу.
//
// Не используйте "*" вместе с credentials и не доверяйте произвольному Origin.
// allowed задайте явной map[string]bool из документированных origin; не
// отражайте произвольное значение заголовка.
// Пример проверки: разрешенный Origin получает allow-origin и Vary; неизвестный
// Origin не копируется обратно в response headers.
func (m *LoggingMiddleware) CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: реализовать
		next.ServeHTTP(w, r)
	})
}

// responseWriter фиксирует первый явный или неявный статус downstream handler.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	// TODO: Добавить признак того, что downstream уже отправил заголовки.
}

func (rw *responseWriter) WriteHeader(code int) {
	// TODO: Сохраняйте и передавайте только первый статус. Реализуйте Write так,
	// чтобы запись первого тела фиксировала неявный статус 200 и возвращала
	// результат embedded ResponseWriter.Write.
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
