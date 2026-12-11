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
// Пример (добавьте импорты fmt и golang.org/x/crypto/bcrypt):
//
//	if password == "" {
//	    return "", ErrEmptyPassword
//	}
//	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
//	if err != nil {
//	    return "", fmt.Errorf("hash password: %w", err)
//	}
//	return string(hash), nil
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
// Пример: return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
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
// Например, минимум из обязательного контракта можно проверить через
// utf8.RuneCountInString(password) < 6 и вернуть ErrPasswordTooShort;
// добавьте unicode/utf8. Не делайте это необязательное расширение строже.
func ValidatePasswordStrength(password string) error {
	// TODO: реализовать (опционально)
	return nil
}
