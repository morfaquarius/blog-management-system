package auth

import (
	"errors"
)

var (
	// ErrEmptyPassword indicates that hashing was requested with no password.
	ErrEmptyPassword = errors.New("password cannot be empty")
	// ErrPasswordTooShort is used only if the optional strength validator is enabled.
	ErrPasswordTooShort = errors.New("password is too short")
)

// TODO: Реализовать HashPassword:
//  1. Если пароль пустой, верните "", ErrEmptyPassword.
//  2. Вызовите bcrypt.GenerateFromPassword с DefaultCost; bcrypt сам создает соль.
//  3. При ошибке верните пустой хеш и обернутую причину; при успехе — строковый
//     хеш и nil. В сервисе регистрации в репозиторий передается только он.
//
// Исходный пароль и хеш нельзя логировать или сериализовать в JSON.
// Небольшой ориентир по API: bcrypt.GenerateFromPassword принимает байты
// пароля и cost; результат — байты хеша. Добавьте обработку ошибки и выберите
// публичный результат функции самостоятельно.
// Фрагмент вызова: bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost).
// Обработку ошибки и преобразование результата реализуйте сами.
func HashPassword(password string) (string, error) {
	// Хеш сохраняйте в users.password. Исходный пароль и хеш не логируйте и не
	// возвращайте в JSON; bcrypt сам генерирует соль и включает ее в строку хеша.
	// TODO: реализовать
	return "", nil
}

// TODO: Реализовать CheckPassword:
//  1. Передайте сохраненный hash первым аргументом, пароль — вторым в
//     bcrypt.CompareHashAndPassword.
//  2. Верните true только при nil-ошибке сравнения; неверный пароль и
//     поврежденный хеш должны вернуть false.
//  3. Не перехешируйте пароль: новая bcrypt-соль даст другую строку.
//
// UserService.Login для неверного email и неверного пароля возвращает одну
// ErrInvalidCredentials.
// При проверке передавайте сохраненный bcrypt-хеш как ожидаемое значение, а
// введенный пароль — как проверяемое; поврежденный хеш тоже означает отказ.
// Фрагмент вызова: bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)).
// Решите, как преобразовать ошибку сравнения в bool согласно контракту метода.
func CheckPassword(password, hash string) bool {
	// При входе сравнивайте пароль с хешем, а не хешируйте пароль заново: соль
	// делает результаты двух вызовов GenerateFromPassword различными.
	// TODO: реализовать
	return false
}

// TODO: Реализовать ValidatePasswordStrength только если это расширение согласовано:
// 1. Сверьте правила с API-контрактом: обязательный минимум — 6 символов.
// 2. Проверьте длину по Unicode-кодовым точкам, а не по байтам.
// 3. Верните ErrPasswordTooShort при нарушении, иначе nil.
// Не вводите дополнительные правила сложности молча; документируйте их и
// тестируйте значения на границах.
// Не делайте это необязательное расширение строже обязательного контракта.
// Например, тестируйте длину по Unicode: многобайтовый символ считается одним
// символом, а не несколькими байтами.
func ValidatePasswordStrength(password string) error {
	// TODO: реализовать (опционально)
	return nil
}
