package middleware

import "net/http"

// TODO: Реализовать ToMiddleware адаптером типов:
//  1. Верните функцию с сигнатурой func(http.Handler) http.Handler, как требует chi.
//  2. Для переданного next создайте http.HandlerFunc, которая делегирует
//     next.ServeHTTP(w, r).
//  3. Передайте этот handler-функцию в fn и верните результат как http.Handler.
//
// Не добавляйте авторизационную логику и не вызывайте downstream при создании
// middleware — только при обработке HTTP-запроса.
//
// Пример адаптера:
//
//	return func(next http.Handler) http.Handler {
//	    nextFunc := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//	        next.ServeHTTP(w, r)
//	    })
//	    return fn(nextFunc)
//	}
//
// Пример подключения в cmd/api/main.go:
// router.Use(middleware.ToMiddleware(authMW.RequireAuth))
func ToMiddleware(fn func(http.HandlerFunc) http.HandlerFunc) func(http.Handler) http.Handler {
	// Обертка должна вызвать результат fn ровно один раз, передав исходные
	// ResponseWriter и Request.
	// TODO: реализовать
	return nil
}
