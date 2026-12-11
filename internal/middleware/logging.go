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
//  1. Сохраните start := time.Now() и оберните ResponseWriter в status recorder.
//  2. Передайте recorder и r в next.ServeHTTP; по умолчанию статус равен 200.
//  3. После возврата залогируйте RemoteAddr, Method, URL.Path, итоговый статус
//     и time.Since(start).
//  4. Не записывайте query, Authorization, body или полный URL с секретами.
//
// Пример: wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK};
// started := time.Now(); next.ServeHTTP(wrapped, r); затем
// m.logger.Printf("%s %s %s %d %s", r.RemoteAddr, r.Method, r.URL.Path,
// wrapped.statusCode, time.Since(started)). Добавьте time и логируйте только
// path, не RawQuery.
func (m *LoggingMiddleware) Logger(next http.Handler) http.Handler {
	// Обертка ResponseWriter должна фиксировать статус при WriteHeader; если
	// handler ничего не записал, HTTP подразумевает статус 200.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: реализовать
		next.ServeHTTP(w, r)
	})
}

// TODO: Реализовать Recovery:
//  1. Оберните next.ServeHTTP в defer и вызовите recover внутри defer.
//  2. При panic запишите stack trace в серверный лог, не отправляя его клиенту.
//  3. Если ответ еще не начат — верните безопасный JSON 500; если начат, не
//     записывайте второй статус/ответ.
//  4. После восстановления не запускайте цепочку handler повторно.
//
// Пример внутренней части recover (добавьте runtime/debug и encoding/json):
//
//	if recovered := recover(); recovered != nil {
//	    m.logger.Printf("panic: %v\n%s", recovered, debug.Stack())
//	    rw, tracked := w.(*responseWriter)
//	    if !tracked || !rw.wroteHeader {
//	        w.Header().Set("Content-Type", "application/json")
//	        w.WriteHeader(http.StatusInternalServerError)
//	        if err := json.NewEncoder(w).Encode(map[string]string{
//	            "error": "internal server error",
//	        }); err != nil {
//	            m.logger.Printf("write panic response: %v", err)
//	        }
//	    }
//	}
//
// При порядке Logger -> Recovery можно проверить wroteHeader у wrapper. Если
// wrapper отсутствует, добавьте собственный tracking writer, иначе нельзя
// надежно узнать, началась ли запись ответа.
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
// Пример preflight:
//
//	origin := r.Header.Get("Origin")
//	if allowed[origin] {
//	    w.Header().Set("Access-Control-Allow-Origin", origin)
//	    w.Header().Add("Vary", "Origin")
//	}
//	if r.Method == http.MethodOptions {
//	    w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
//	    w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
//	    w.WriteHeader(http.StatusNoContent)
//	    return
//	}
//
// allowed задайте явной map[string]bool из документированных origin; не
// отражайте произвольное значение заголовка.
func (m *LoggingMiddleware) CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: реализовать
		next.ServeHTTP(w, r)
	})
}

// responseWriter фиксирует статус downstream handler:
//  1. При создании задайте statusCode=200 и добавьте wroteHeader=false.
//  2. В WriteHeader сохраните и передайте только первый код.
//  3. В Write при первом теле вызовите WriteHeader(http.StatusOK), затем
//     передайте байты embedded ResponseWriter.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	// TODO: Добавить wroteHeader bool: statusCode=200 сам по себе не показывает,
	// вызывал ли handler WriteHeader явно.
}

func (rw *responseWriter) WriteHeader(code int) {
	// TODO:
	// 1. Если wroteHeader уже true, не изменяйте статус и не вызывайте embedded
	//    WriteHeader повторно.
	// 2. Иначе сохраните code, выставьте wroteHeader=true и передайте code
	//    embedded ResponseWriter.
	// 3. Добавьте Write(p []byte): при первом вызове установите implicit 200,
	//    затем верните результат embedded ResponseWriter.Write(p).
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
