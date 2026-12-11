package service

import (
	"context"
	"strings"

	"blog-management-system/internal/auth"
	"blog-management-system/internal/model"
	"blog-management-system/internal/repository"
)

// UserService координирует регистрацию, вход и получение пользователя.
// SQL остается в репозитории, а HTTP-ответы и коды статусов — в handler.
type UserService struct {
	userRepo   repository.UserRepository
	jwtManager *auth.JWTManager
}

// normalizeEmail задает единое представление email для регистрации и входа.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// NewUserService связывает интерфейс пользовательского репозитория и общий
// JWT-менеджер, созданный при старте приложения.
func NewUserService(userRepo repository.UserRepository, jwtManager *auth.JWTManager) *UserService {
	return &UserService{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

// TODO: Реализовать Register() с единым порядком бизнес-операций:
//  1. Отклонить nil req. Нормализуйте email в локальной копии DTO, не меняя
//     объект, переданный вызывающей стороной.
//  2. Вызвать normalizedReq.Validate(); проверять уже нормализованный email.
//  3. Проверить normalizedReq.Email и username через ExistsByEmail /
//     ExistsByUsername; при совпадении вернуть ErrUserAlreadyExists.
//  4. Захешировать пароль auth.HashPassword и собрать model.User, присвоив
//     Email: normalizedReq.Email. Исходный пароль не передавать в репозиторий
//     и не логировать.
//  5. Вызвать userRepo.Create; распознать UNIQUE-конфликт БД, потому что
//     Exists-проверки не защищают от гонки регистраций.
//  6. Выпустить JWT после успешной записи и вернуть TokenResponse с UserResponse.
//
// Тестами проверьте, что варианты одного email с разным регистром/краевыми
// пробелами нормализуются одинаково и не позволяют создать второй аккаунт.
// Пример: " User@Example.com " и "user@example.com" должны попасть в
// ExistsByEmail как один канонический email.
//
// Любая ошибка останавливает цепочку; не возвращайте частичный успех.
//
// Для UNIQUE race condition используйте errors.As с *pgconn.PgError и кодом
// "23505", затем верните apperrors.ErrUserAlreadyExists. Нужны импорты
// fmt/errors, apperrors и github.com/jackc/pgx/v5/pgconn. Учитывайте, что
// уникальный конфликт может относиться к email или username.
func (s *UserService) Register(ctx context.Context, req *model.UserCreateRequest) (*model.TokenResponse, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать Login:
//  1. Отклоните nil req, скопируйте DTO и нормализуйте email через
//     normalizeEmail до вызова normalizedReq.Validate().
//  2. Найдите пользователя через GetByEmail с нормализованным email;
//     nil-пользователя преобразуйте в ErrInvalidCredentials, но ошибку БД
//     верните отдельно.
//  3. Сравните normalizedReq.Password и сохраненный bcrypt-хеш через CheckPassword.
//     Неверный пароль возвращает ту же ErrInvalidCredentials, что и неизвестный email.
//  4. Выпустите JWT через jwtManager.GenerateToken и сформируйте TokenResponse
//     с User.ToResponse(), ExpiresAt и токеном.
//  5. Верните ответ только после успеха всех операций; не маскируйте ошибки БД/JWT.
//
// Неизвестный пользователь и неверный пароль должны давать одну доменную ошибку.
// Секреты и хеши не включайте в fmt.Errorf или журнал. После проверки пароля
// выпустите токен и верните TokenResponse только при успехе всех операций.
// Проверочный сценарий: одинаковый ответ 401 для отсутствующего email и
// неверного пароля; ошибка БД при поиске не должна маскироваться под 401.
func (s *UserService) Login(ctx context.Context, req *model.UserLoginRequest) (*model.TokenResponse, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetByID:
// 1. Отклоните id <= 0 доменной ошибкой.
// 2. Вызовите userRepo.GetByID(ctx, id); ошибку БД оберните через %w.
// 3. Преобразуйте nil,nil от репозитория в ErrUserNotFound.
// 4. При успехе верните внутреннюю модель; DTO и HTTP-статусы формирует handler.
// Пример результата репозитория: (nil, nil) означает "не найден"; timeout/SQL
// error — отдельная ошибка, ее не подменяйте ErrUserNotFound.
func (s *UserService) GetByID(ctx context.Context, id int) (*model.User, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetByEmail для Login:
//  1. Нормализуйте email через normalizeEmail и проверьте, что он не пуст.
//  2. Вызовите userRepo.GetByEmail(ctx, normalizedEmail).
//  3. Оберните ошибку БД через %w; nil,nil преобразуйте в ErrUserNotFound либо
//     согласованную not-found ошибку, которую Login превращает в
//     ErrInvalidCredentials.
//  4. Верните модель при успехе. Не сериализуйте ее и не раскрывайте хеш пароля.
// Пример: запрос с верхним регистром нормализуйте до вызова repository, но
// ошибку соединения верните как инфраструктурную, а не как not found.
func (s *UserService) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	// TODO: реализовать
	return nil, nil
}
