// Package apperrors объявляет стабильные доменные ошибки для service-слоя.
package apperrors

// TODO: Определить экспортируемые sentinel-ошибки:
// 1. Добавьте импорт errors и объявите каждую ошибку один раз на уровне пакета
//    через errors.New.
// 2. Создайте весь набор ошибок ниже с именами, которые используют service и
//    handler/utils.go:
// - ErrUnauthorized - пользователь не аутентифицирован
// - ErrForbidden - пользователь не имеет прав доступа
// - ErrUserNotFound - пользователь не найден в БД
// - ErrUserAlreadyExists - пользователь с таким email/username уже существует
// - ErrInvalidCredentials - неверный email или пароль при входе
// - ErrPostNotFound - пост не найден в БД
// - ErrCommentNotFound - комментарий не найден в БД
// - ErrInvalidPostID - передан невалидный ID поста
//
// 3. В service возвращайте эти значения как доменные причины; если добавляете
//    контекст, используйте fmt.Errorf("...: %w", err), чтобы errors.Is сохранился.
// 4. В handler сопоставляйте причину через errors.Is и возвращайте HTTP-статус.
// Не создавайте новую ошибку на каждый вызов и не используйте текст сообщения
// как API-контракт.
//
// Пример создания:
// var (
//     ErrExample = errors.New("example error message")
//     ErrOther = errors.New("other error message")
// )
//
// Например, объявление одной из требуемых ошибок:
// var ErrUserNotFound = errors.New("user not found")
// А в сервисе сохраняйте sentinel при добавлении контекста:
// return fmt.Errorf("get user by id: %w", apperrors.ErrUserNotFound)
// Handler затем проверяет errors.Is(err, apperrors.ErrUserNotFound), а не строку.
