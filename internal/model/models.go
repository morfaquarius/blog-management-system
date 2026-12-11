// Package model содержит внутренние сущности БД и публичные DTO HTTP API.
package model

import (
	"time"
)

// User представляет внутреннюю запись пользователя. Поле Password содержит
// bcrypt-хеш и исключено из JSON; наружу отдавайте UserResponse, а не User.
type User struct {
	ID        int       `json:"id" db:"id"`
	Username  string    `json:"username" db:"username"`
	Email     string    `json:"email" db:"email"`
	Password  string    `json:"-" db:"password"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Post представляет сохраненный пост и его связь с автором.
type Post struct {
	ID        int       `json:"id" db:"id"`
	Title     string    `json:"title" db:"title"`
	Content   string    `json:"content" db:"content"`
	AuthorID  int       `json:"author_id" db:"author_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Comment представляет запись комментария в PostgreSQL.
// Внешнее API называет поле Content как "text".
type Comment struct {
	ID        int       `json:"id" db:"id"`
	Content   string    `json:"text" db:"content"`
	PostID    int       `json:"post_id" db:"post_id"`
	AuthorID  int       `json:"author_id" db:"author_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// UserCreateRequest — входной JSON DTO регистрации; пароли никогда не
// возвращаются в ответах и не записываются в журнал.
type UserCreateRequest struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

// UserLoginRequest — входной JSON DTO для входа по email и паролю.
type UserLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// PostCreateRequest описывает тело создания поста. AuthorID намеренно отсутствует:
// автор определяется только по проверенному JWT-контексту.
type PostCreateRequest struct {
	Title   string `json:"title" validate:"required,min=1,max=200"`
	Content string `json:"content" validate:"required,min=1"`
}

// CommentCreateRequest принимает text; ID поста берется из URL.
type CommentCreateRequest struct {
	Content string `json:"text" validate:"required,min=1,max=1000"`
}

// UserResponse содержит только безопасные для клиента поля пользователя.
type UserResponse struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// TokenResponse возвращается после успешной регистрации или входа.
type TokenResponse struct {
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expires_at"`
	User      UserResponse `json:"user"`
}

// PostResponse задает публичную JSON-форму поста API.
type PostResponse struct {
	ID        int       `json:"id"`
	AuthorID  int       `json:"author_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// CommentResponse задает публичную JSON-форму комментария; поле Content
// сериализуется под именем text в соответствии с контрактом API.
type CommentResponse struct {
	ID        int       `json:"id"`
	PostID    int       `json:"post_id"`
	AuthorID  int       `json:"author_id"`
	Content   string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

// TODO: Реализовать ToResponse:
// 1. Возьмите ID, Username, Email и CreatedAt из внутренней User.
// 2. Создайте UserResponse явным копированием только этих полей.
// 3. Верните DTO, не копируя Password и не сериализуя User напрямую.
// Ожидаемый результат — изменение/наличие хеша не меняет JSON ответа;
// закрепите это focused-тестом.
//
// Пример ожидаемого преобразования: внутренний User с заполненным Password
// превращается в UserResponse только с id, username, email и created_at.
func (u *User) ToResponse() UserResponse {
	// TODO: реализовать
	return UserResponse{}
}

// TODO: Реализовать Validate для регистрации:
//  1. Проверьте DTO библиотекой validator, сохранив ограничения тегов:
//     username 3..50, корректный email и password минимум 6 символов.
//  2. Дополнительно проверьте, что username и email не состоят только из пробелов.
//  3. Верните ошибку валидации при первом нарушении, иначе nil.
//
// Нормализацию email здесь не выполняйте: UserService передает DTO-копию,
// где email уже обрезан и приведен к нижнему регистру.
//
// Не ужесточайте требования без обновления README и тестов.
// Примеры границ: username длиной 3 и 50 символов проходит; длиной 2 или 51 —
// нет. Email должен быть валидным, пароль ровно из 6 символов проходит.
// Фрагмент проверки, который нужно дополнить правилами пробельных значений:
// if err := validator.New().Struct(r); err != nil { return err }
func (r *UserCreateRequest) Validate() error {
	// TODO: реализовать
	return nil
}

// TODO: Реализовать Validate для входа:
//  1. Проверьте корректность email и непустой пароль библиотекой validator.
//  2. Не применяйте min=6: ранее созданная учетная запись может иметь более
//     короткий пароль, а правило силы проверяется при регистрации.
//  3. Верните первую validation error или nil.
//
// UserService нормализует email в копии DTO до вызова Validate.
// Например, непустой короткий пароль допустим при входе: минимум 6 символов
// относится к регистрации, а не к проверке существующей учетной записи.
func (r *UserLoginRequest) Validate() error {
	// TODO: реализовать
	return nil
}

// TODO: Реализовать Validate для создания поста:
//  1. Проверьте теги: title длиной 1..200 и непустой content.
//  2. После проверки тегов отклоните title/content, состоящие только из пробелов.
//  3. Верните ошибку validation или nil. Не добавляйте author_id: автор берется
//     из проверенного JWT-контекста, а не из тела запроса.
// Примеры: title из 200 символов допустим, из 201 — нет; title из пробелов
// должен отклоняться, даже если его длина попадает в допустимый диапазон.
// Для отдельной проверки пробелов ориентируйтесь на strings.TrimSpace, но
// самостоятельно решите, как представить validation error.
func (r *PostCreateRequest) Validate() error {
	// TODO: реализовать
	return nil
}

// TODO: Реализовать Validate для комментария:
//  1. Проверьте обязательный JSON-ключ text через validator.
//  2. Обрежьте пробелы только для проверки; требуйте непустой текст длиной
//     1..1000 Unicode-символов.
//  3. Верните validation error или nil. postID в DTO не добавляйте: handler
//     берет его из URL, service проверяет положительность и наличие поста.
// Примеры: 1000 Unicode-символов допустимы, 1001 — нет; строка только из
// пробелов не считается содержательным комментарием.
// Подсказка по длине: измеряйте Unicode code points, а не len в байтах.
func (r *CommentCreateRequest) Validate() error {
	// TODO: реализовать
	return nil
}
