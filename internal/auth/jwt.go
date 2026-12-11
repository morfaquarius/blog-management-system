// Package auth содержит функции хеширования паролей и выпуска/проверки JWT.
package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	// ErrInvalidToken indicates a missing, malformed, wrongly signed, or
	// otherwise unacceptable token.
	ErrInvalidToken = errors.New("invalid token")
	// ErrExpiredToken distinguishes a correctly parsed token whose expiry passed.
	ErrExpiredToken = errors.New("token expired")
)

// Claims содержит только публичную идентичность пользователя и стандартные
// зарегистрированные JWT-поля. Не добавляйте пароль или его хеш: payload JWT
// подписан, но не зашифрован и может быть прочитан клиентом.
type Claims struct {
	UserID   int    `json:"user_id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// JWTManager содержит ключ подписи и срок жизни токенов. Создавайте один
// экземпляр из конфигурации при старте и передавайте его сервису пользователей
// и AuthMiddleware; не создавайте новый ключ на каждый запрос.
type JWTManager struct {
	secretKey []byte
	ttl       time.Duration
}

// TODO: Реализовать NewJWTManager:
//  1. Удалите пробелы по краям secretKey и отклоните пустой ключ.
//  2. Проверьте ttlHours > 0; не подставляйте рабочий срок по умолчанию при
//     ошибочной обязательной конфигурации.
//  3. Преобразуйте TTL в time.Duration и сохраните ключ как []byte.
//  4. Верните готовый менеджер; ожидаемый результат — один экземпляр,
//     создаваемый при старте и общий для service и middleware.
//
// Секрет должен быть случайным, задаваться через окружение и никогда не
// включаться в ошибку или лог.
// Пример (добавьте strings, errors и fmt):
//
//	secretKey = strings.TrimSpace(secretKey)
//	if secretKey == "" || ttlHours <= 0 {
//	    return nil, errors.New("invalid JWT configuration")
//	}
//	ttl := time.Duration(ttlHours) * time.Hour
//	return &JWTManager{secretKey: []byte(secretKey), ttl: ttl}, nil
//
// Не включайте secretKey в текст ошибки.
func NewJWTManager(secretKey string, ttlHours int) (*JWTManager, error) {
	// Проверьте непустой секрет и положительный TTL. Секрет должен поступать из
	// конфигурации, не храниться в исходном коде и не попадать в логи.
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GenerateToken для Register/Login:
//  1. Проверьте, что manager и secretKey заданы, userID > 0 и TTL положительный.
//  2. Один раз получите time.Now().UTC() и создайте Claims с userID/email/username,
//     IssuedAt, NotBefore, ExpiresAt, стабильным Issuer и Subject=user ID.
//  3. Подпишите claims только jwt.SigningMethodHS256 ключом m.secretKey.
//  4. Если подпись не удалась, верните пустые значения и ошибку; при успехе
//     верните signed token и тот же ExpiresAt, что записан в claims.
//
// Не помещайте пароль/хеш в claims и не раскрывайте секрет в логах.
// Фрагмент claims (добавьте strconv):
//
//	now := time.Now().UTC()
//	claims := Claims{
//	    UserID: userID, Email: email, Username: username,
//	    RegisteredClaims: jwt.RegisteredClaims{
//	        Issuer: "blog-management-system",
//	        Subject: strconv.Itoa(userID),
//	        IssuedAt: jwt.NewNumericDate(now),
//	        NotBefore: jwt.NewNumericDate(now),
//	        ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
//	    },
//	}
//	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
//	signed, err := token.SignedString(m.secretKey)
//
// Верните signed и claims.ExpiresAt.Time только если err == nil.
func (m *JWTManager) GenerateToken(userID int, email, username string) (string, time.Time, error) {
	// Время задавайте в UTC. Не помещайте в claims пароль, хеш пароля или другие
	// секреты: содержимое JWT закодировано, но не зашифровано.
	// TODO: реализовать
	return "", time.Time{}, nil
}

// TODO: Реализовать ValidateToken для RequireAuth:
//  1. Отклоните пустую строку; создайте пустой Claims для ParseWithClaims.
//  2. В keyFunc разрешите только HS256 и верните m.secretKey; до проверки
//     подписи не используйте claims из токена.
//  3. Если парсер сообщил jwt.ErrTokenExpired, верните ErrExpiredToken;
//     остальные ошибки оберните ErrInvalidToken через %w/errors.Is.
//  4. После парсинга проверьте parsed != nil, parsed.Valid, claims != nil,
//     userID > 0 и заданный непрошедший срок ExpiresAt.
//  5. Верните claims только после всех проверок; иначе верните nil и ошибку.
//
// Пример keyFunc: if token.Method != jwt.SigningMethodHS256 { return nil,
// ErrInvalidToken }; return m.secretKey, nil. После ParseWithClaims проверяйте
// error, parsed != nil, parsed.Valid, claims.UserID > 0 и claims.ExpiresAt != nil.
// Для распознавания срока используйте errors.Is(err, jwt.ErrTokenExpired);
// другие ошибки оберните так: fmt.Errorf("%w: %v", ErrInvalidToken, err).
func (m *JWTManager) ValidateToken(tokenString string) (*Claims, error) {
	// Вызов парсера: claims := new(Claims); parsed, err :=
	// jwt.ParseWithClaims(tokenString, claims, keyFunc); возвращайте claims только
	// если err == nil и parsed.Valid == true.
	// Явно ограничьте допустимый алгоритм подписи HS256: нельзя выбирать алгоритм
	// проверки на основании непроверенного заголовка токена. Claims используйте
	// только после успешной проверки подписи и срока действия.
	// TODO: реализовать
	return nil, nil
}
