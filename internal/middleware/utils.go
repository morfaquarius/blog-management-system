package middleware

import "net/http"

// TODO: Реализовать ToMiddleware адаптером типов:
//  1. Верните функцию с сигнатурой func(http.Handler) http.Handler, как требует chi.
//  2. Внутри адаптера передайте следующий handler в функцию-обертку, сохранив
//     исходные ResponseWriter и Request без изменений.
//  3. Передайте этот handler-функцию в fn и верните результат как http.Handler.
//
// Не добавляйте авторизационную логику и не вызывайте downstream при создании
// middleware — только при обработке HTTP-запроса.
// Пример преобразования типов: chi ожидает middleware на основе http.Handler,
// а RequireAuth принимает http.HandlerFunc; адаптер соединяет эти контракты.
//
// Подключите результат этого адаптера при регистрации auth middleware в router.
func ToMiddleware(fn func(http.HandlerFunc) http.HandlerFunc) func(http.Handler) http.Handler {
	// Обертка должна вызвать результат fn ровно один раз, передав исходные
	// ResponseWriter и Request.
	// TODO: реализовать
	return nil
}
