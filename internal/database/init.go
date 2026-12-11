// Package database отвечает за конфигурацию и жизненный цикл пула PostgreSQL.
// SQL-миграции запускаются отдельным golang-migrate CLI, не из этого пакета.
package database

import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Config содержит параметры подключения PostgreSQL, собранные приложением
// из DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME и DB_SSLMODE.
// Password используется только при построении DSN и не должен логироваться.
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// TODO: Реализовать NewPostgresDB() как единственную точку открытия пула:
//  1. Проверьте обязательные Config-поля и постройте DSN через GetDSN(cfg).
//  2. Вызовите sql.Open("pgx", dsn); он создает пул лениво, а не проверяет сеть.
//  3. Выполните PingContext с ограниченным timeout. При ошибке закройте пул и
//     верните nil вместе с обернутой причиной, не оставляя ресурс открытым.
//  4. Настройте MaxOpenConns, MaxIdleConns и ConnMaxLifetime разумными значениями;
//     idle не должен превышать max open.
//  5. Верните общий *sql.DB. Репозитории получают один пул, который закрывает
//     main при ошибке старта или graceful shutdown.
//
// Логируйте только факт успешного подключения; DSN и пароль не выводите.
// Скелет:
//
//	db, err := sql.Open("pgx", GetDSN(cfg))
//	if err != nil { return nil, fmt.Errorf("open postgres pool: %w", err) }
//	db.SetMaxOpenConns(25)
//	db.SetMaxIdleConns(5)
//	db.SetConnMaxLifetime(5 * time.Minute)
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//	if err := db.PingContext(ctx); err != nil {
//	    pingErr := fmt.Errorf("ping postgres: %w", err)
//	    if closeErr := db.Close(); closeErr != nil {
//	        return nil, errors.Join(pingErr, fmt.Errorf("close postgres pool: %w", closeErr))
//	    }
//	    return nil, pingErr
//	}
//	return db, nil
//
// Добавьте context, errors, fmt и time. Числа пула — стартовые значения;
// держите idle не больше max open и меняйте их только с обоснованием.
func NewPostgresDB(cfg Config) (*sql.DB, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetDSN:
//  1. Проверьте, что вызывающий код уже провалидировал host, port, user, dbname
//     и sslmode; пароль не выводите ни в ошибку, ни в лог.
//  2. Соберите поддерживаемый pgx URL через net/url; экранируйте user/password,
//     имя БД и query-параметры, не склеивайте их через fmt.Sprintf.
//  3. Включите host, port, user, password, dbname и sslmode.
//  4. Верните DSN как результат; ожидаемый потребитель — sql.Open("pgx", dsn).
//
// Эта функция не проверяет сетевое соединение, это делает NewPostgresDB.
// Безопасный URL-образец (добавьте net, net/url и strconv):
//
//	u := url.URL{
//	    Scheme: "postgres",
//	    Host: net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
//	    Path: cfg.DBName,
//	}
//	u.User = url.UserPassword(cfg.User, cfg.Password)
//	query := u.Query()
//	query.Set("sslmode", cfg.SSLMode)
//	u.RawQuery = query.Encode()
//	return u.String()
//
// Обязательные поля проверяйте в NewPostgresDB до использования DSN.
func GetDSN(cfg Config) string {
	// TODO: реализовать
	return ""
}

// TODO: Реализовать Close:
//  1. Если db == nil, безопасно завершите вызов.
//  2. Закройте общий пул ровно при остановке приложения; handler/repository его
//     не закрывают.
//  3. Не проглатывайте ошибку Close. Предпочтительно изменить сигнатуру на
//     error и проверить ее в cmd/api при startup cleanup и graceful shutdown.
//
// Ожидаемый результат — закрытый пул и явно обработанная ошибка, если она есть.
// Предпочтительный вариант: изменить контракт на
// func Close(db *sql.DB) error { if db == nil { return nil }; return db.Close() }
// и обработать возвращенную ошибку во всех вызовах из cmd/api.
func Close(db *sql.DB) {
	// TODO: реализовать
}

// TODO: Реализовать TestConnection:
//  1. Отклоните nil db с понятной ошибкой.
//  2. Создайте context.WithTimeout на несколько секунд и обязательно вызовите
//     cancel через defer.
//  3. Выполните db.PingContext(ctx) на уже открытом пуле; второй пул не создавайте.
//  4. Верните nil при успехе, а при сбое — ошибку PingContext, обернутую через %w.
//
// Например: ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second);
// defer cancel(); if err := db.PingContext(ctx); err != nil {
// return fmt.Errorf("check postgres connection: %w", err) }; return nil.
func TestConnection(db *sql.DB) error {
	// TODO: реализовать
	return nil
}
