package repository

import (
	"blog-management-system/internal/model"
	"context"
	"database/sql"
)

// Методы репозитория отвечают за SQL и преобразование строк в модели, но не
// формируют HTTP-ответы. Оборачивайте ошибки через fmt.Errorf с %w, чтобы
// вызывающий сервис мог определить причину через errors.Is/errors.As.
// UserRepo выполняет SQL-операции с users через database/sql.
type UserRepo struct {
	db *sql.DB
}

// NewUserRepo создает PostgreSQL-репозиторий. Передавайте общий пул приложения,
// а не открывайте отдельное подключение на запрос или на репозиторий.
func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

// TODO: Реализовать Create; на входе user содержит валидированные поля и
// bcrypt-хеш пароля:
//  1. Задайте UTC-время для CreatedAt.
//  2. Выполните параметризованный INSERT с явными столбцами и RETURNING id;
//     пароль в SQL передается только как хеш.
//  3. Просканируйте ID в user.ID. Ошибку оберните через %w, не добавляя в текст
//     пароль/хеш; UNIQUE-конфликт должен остаться распознаваемым сервисом.
//  4. Верните nil только после успешной вставки; результат — измененная модель
//     с ID и временем создания.
//
// Пример запроса:
//
//	const q = `INSERT INTO users (username, email, password, created_at)
//	    VALUES ($1, $2, $3, $4) RETURNING id`
//	err := r.db.QueryRowContext(ctx, q, user.Username, user.Email,
//	    user.Password, now).Scan(&user.ID)
//
// Добавьте fmt для оборачивания err. PostgreSQL placeholders начинаются с $1;
// не собирайте SQL конкатенацией пользовательских значений.
func (r *UserRepo) Create(ctx context.Context, user *model.User) error {
	// TODO: реализовать
	return nil
}

// TODO: Реализовать GetByID:
//  1. Создайте model.User и SELECT с явными столбцами, включая password для
//     внутренних операций авторизации; порядок Scan должен совпасть с SELECT.
//  2. Выполните QueryRowContext с id как параметром и просканируйте все поля.
//  3. Для sql.ErrNoRows верните nil, nil; прочие ошибки оберните через %w.
//  4. При успехе верните user. Не сериализуйте эту внутреннюю модель напрямую:
//     handler должен преобразовать ее в UserResponse.
//
// Шаблон чтения: QueryRowContext(ctx, q, id).Scan(&u.ID, &u.Username,
// &u.Email, &u.Password, &u.CreatedAt); если errors.Is(err,
// sql.ErrNoRows), верните nil, nil. Добавьте errors для errors.Is.
func (r *UserRepo) GetByID(ctx context.Context, id int) (*model.User, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetByEmail:
//  1. Переиспользуйте список столбцов и Scan-порядок из GetByID.
//  2. Сравните lower(btrim(email)) с lower(btrim($1)); такое условие
//     соответствует уникальному индексу udx_users_email_lower и находит email
//     без учета регистра и краевых обычных пробелов.
//  3. Верните nil, nil только для sql.ErrNoRows; остальные ошибки оберните,
//     не подменяя сбой БД результатом «пользователь не найден».
//  4. При успехе верните заполненную модель, включая парольный хеш для service.
//
// Query-шаблон: `SELECT id, username, email, password, created_at
// FROM users WHERE lower(btrim(email)) = lower(btrim($1))`. Передавайте email
// отдельным аргументом QueryRowContext; порядок Scan должен совпадать со списком SELECT.
func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetByUsername:
//  1. Используйте SELECT из GetByID с условием username = $1.
//  2. Передайте username отдельным аргументом, не конкатенируйте SQL.
//  3. Соблюдайте nil,nil-контракт только для sql.ErrNoRows, оборачивайте
//     остальные ошибки через %w и возвращайте модель при успехе.
//
// Используйте тот же SELECT и Scan-порядок, что в GetByEmail, заменив условие
// на `WHERE username = $1` и передав username отдельным аргументом.
func (r *UserRepo) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать ExistsByEmail:
//  1. Выполните SELECT EXISTS с условием
//     lower(btrim(email)) = lower(btrim($1)), как в GetByEmail.
//  2. Передайте email отдельным параметром и просканируйте результат в bool.
//  3. Верните bool и nil либо false и обернутую ошибку. Проверка нужна для
//     удобного сообщения; уникальный индекс все равно защищает от гонки.
//
// SQL-пример: `SELECT EXISTS (SELECT 1 FROM users
// WHERE lower(btrim(email)) = lower(btrim($1)))`;
// выполните QueryRowContext(ctx, q, email).Scan(&exists).
func (r *UserRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	// TODO: реализовать
	return false, nil
}

// TODO: Реализовать ExistsByUsername:
// 1. Используйте SELECT EXISTS с условием username = $1.
// 2. Передайте username параметром и просканируйте bool.
// 3. Верните результат проверки; при ошибке верните false и обернутую причину.
// Условие SQL: `WHERE username = $1`; аргумент передавайте отдельно и ошибку
// Scan оберните через fmt.Errorf("check username: %w", err).
func (r *UserRepo) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	// TODO: реализовать
	return false, nil
}
