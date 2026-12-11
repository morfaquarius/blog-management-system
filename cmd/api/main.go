// Package main собирает зависимости приложения и запускает HTTP API.
package main

import (
	"log"

	"blog-management-system/internal/handler"
	"blog-management-system/internal/middleware"

	"github.com/go-chi/chi/v5"
)

func main() {
	// TODO: Реализовать main как последовательность ниже; после создания ресурса
	// подготовьте cleanup, чтобы освободить его при ошибке следующего шага:
	// 1. Загрузить .env и прочитать/проверить конфигурацию.
	// 2. Подключить PostgreSQL; затем создать JWT manager.
	// 3. Создать репозитории на одном DB-пуле, затем сервисы.
	// 4. Создать и запустить EventLogger до приема HTTP-запросов.
	// 5. Создать handlers, middleware, router и http.Server.
	// 6. Обрабатывать signal/server error, остановить HTTP, logger и DB по порядку.
	// Миграции выполняются до процесса через make migrate-up/Compose job; main
	// не запускает golang-migrate. Секреты не логируйте.
	// Для .env: отсутствие файла допустимо при настроенном окружении; прочие
	// ошибки загрузки обработайте. Не перезаписывайте переменные молча.
	// Пример обработки отсутствующего .env (до создания ресурсов):
	// if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
	//     log.Printf("load environment: %v", err)
	//     return
	// }
	// Для этой проверки нужны errors, os и github.com/joho/godotenv.

	// TODO: Разобрать конфигурацию до открытия ресурсов:
	// 1. Прочитайте SERVER_HOST/PORT, DB_HOST/PORT/USER/PASSWORD/NAME/SSLMODE,
	//    JWT_SECRET/EXPIRY_HOURS и EVENT_LOG_PATH.
	// 2. Задайте defaults только документированным необязательным значениям.
	// 3. Проверьте обязательные поля и обработайте ошибки Atoi/ParseBool.
	// 4. Верните понятную startup-ошибку без значений секретов.
	// Для чисел используйте strconv.Atoi/os.LookupEnv: LookupEnv отличает
	// отсутствующую переменную от переменной, заданной пустой строкой.

	// Схема должна быть подготовлена заранее: локально make migrate-up, в Compose
	// успешный migrate job. При недоступной/неподготовленной БД завершите startup
	// с понятной ошибкой; не пытайтесь автоматически откатывать миграции.

	// TODO: Подключить PostgreSQL:
	// 1. Убедитесь, что schema уже применена отдельным migration CLI job.
	// 2. Соберите database.Config и вызовите database.NewPostgresDB один раз.
	// 3. При последующей startup-ошибке закройте пул; при успехе оставьте его
	//    открытым до завершения HTTP и EventLogger.

	// TODO: Создать JWTManager после проверки конфигурации:
	// 1. Вызовите auth.NewJWTManager(jwtSecret, jwtExpiryHours).
	// 2. При ошибке закройте уже созданный DB pool и завершите startup.
	// 3. Один экземпляр передавайте UserService и AuthMiddleware.

	// TODO: Создать репозитории:
	// 1. Передайте общий *sql.DB в NewUserRepo, NewPostRepo, NewCommentRepo.
	// 2. Не открывайте отдельный пул/соединение на репозиторий.
	// 3. При ошибке следующей инициализации закройте общий пул из main.

	// TODO: Создать сервисы после репозиториев:
	// 1. NewUserService(userRepo, jwtManager).
	// 2. NewPostService(postRepo, userRepo).
	// 3. NewCommentService(commentRepo, postRepo).
	// Передавайте им интерфейсы; сервисы не пишут HTTP-ответы и не создают DB-пулы.

	// TODO: Поднять EventLogger:
	// 1. Создайте его с EVENT_LOG_PATH (default ./logs/events.log).
	// 2. При ошибке создания прекратите startup и закройте DB.
	// 3. Вызовите Start ровно один раз до приема запросов; если следующий шаг
	//    завершился ошибкой, вызовите Stop, чтобы закрыть файл.
	// TODO: Создать handlers после сервисов и logger:
	// 1. NewAuthHandler(userService); 2. NewPostHandler(postService, eventLogger);
	// 3. NewCommentHandler(commentService, eventLogger).
	// TODO: Создать LoggingMiddleware и AuthMiddleware один раз:
	// передайте общий logger/JWTManager; не читайте секрет в middleware и не
	// создавайте новые экземпляры на каждый запрос.
	// TODO: Передать готовые handlers/middleware в setupRouter и получить router.

	// TODO: Запустить HTTP server:
	// 1. Создайте http.Server с net.JoinHostPort(host, port), router и таймаутами.
	// 2. Запустите ListenAndServe в goroutine и отправьте результат в buffered channel.
	// 3. ErrServerClosed считайте штатным только при инициированном shutdown;
	//    другие ошибки сохраните для итоговой обработки.
	// Фрагмент конфигурации сервера (добавьте net, net/http, strconv и time):
	//
	//	server := &http.Server{
	//	    Addr: net.JoinHostPort(host, strconv.Itoa(port)),
	//	    Handler: router,
	//	    ReadHeaderTimeout: 5 * time.Second,
	//	    ReadTimeout: 15 * time.Second,
	//	    WriteTimeout: 30 * time.Second,
	//	    IdleTimeout: 60 * time.Second,
	//	}
	//	serverErr := make(chan error, 1)
	//	go func() { serverErr <- server.ListenAndServe() }()

	// TODO: Дождаться остановки:
	// 1. Создайте signal.NotifyContext для SIGINT/SIGTERM.
	// 2. Через select дождитесь сигнала или serverErr.
	// 3. Не теряйте ошибку сервера: даже при ней перейдите к общему cleanup.
	// Используйте select между ctx.Done() и serverErr; далее всегда переходите
	// к общему cleanup, даже если ListenAndServe завершился неожиданной ошибкой.
	// Для signal.NotifyContext понадобятся context, os, os/signal и syscall.

	// TODO: Выполнить graceful shutdown:
	// 1. Вызовите Server.Shutdown с timeout 30 секунд, чтобы прекратить HTTP-запросы.
	// 2. Вызовите EventLogger.Stop и дождитесь drain очереди/закрытия файла.
	// 3. Закройте DB pool последним.
	// 4. Соберите и сообщите ошибки всех этапов; cleanup выполняйте даже при
	//    ошибке Shutdown. Не вызывайте log.Fatal до освобождения ресурсов.
	// Пример начала graceful shutdown:
	// shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	// defer cancel()
	// shutdownErr := server.Shutdown(shutdownCtx)
	// eventLogger.Stop()
	// затем закройте db и выведите/объедините ошибки shutdown и cleanup.

	log.Println("Server starting... (TODO: implement main.go)")
}

func setupRouter(authHandler *handler.AuthHandler, postHandler *handler.PostHandler, commentHandler *handler.CommentHandler, loggingMW *middleware.LoggingMiddleware, authMW *middleware.AuthMiddleware) *chi.Mux {
	// TODO: Реализовать setupRouter по шагам:
	// 1. Создайте chi.Router и подключите готовые middleware в правильном порядке.
	// 2. Создайте группу /api; новые DB/JWT/service зависимости здесь не создавайте.
	// 3. Зарегистрируйте публичные register/login/health/read маршруты.
	// 4. В отдельной группе подключите RequireAuth только к POST создания ресурсов.
	// 5. Верните настроенный *chi.Mux. Ниже — сокращенный шаблон:
	//
	//	router := chi.NewRouter()
	//	router.Use(loggingMW.Logger, loggingMW.Recovery, loggingMW.CORS)
	//	router.Route("/api", func(api chi.Router) {
	//	    api.Post("/register", authHandler.Register)
	//	    api.Post("/login", authHandler.Login)
	//	    // Остальные публичные GET-рoutes регистрируются в этой группе.
	//	    api.Group(func(protected chi.Router) {
	//	        protected.Use(middleware.ToMiddleware(authMW.RequireAuth))
	//	        protected.Post("/posts", postHandler.Create)
	//	        protected.Post("/posts/{id}/comments", commentHandler.Create)
	//	    })
	//	})
	//
	// Logger стоит снаружи Recovery: он увидит итоговый статус после panic.

	// Порядок middleware: Logger должен видеть статус после Recovery; подключите
	// экземпляры один раз на весь router, не создавайте их на route.

	// Публичные маршруты (шаг 3):
	// POST /api/register, POST /api/login, GET /api/health, GET /api/posts,
	// GET /api/posts/{id}, GET /api/posts/{id}/comments.
	// Health отвечает JSON {"status":"ok"}/200. /api/posts/author/{authorID}
	// — необязательное расширение, регистрируйте его только после обязательных.
	// Health handler может быть inline: api.Get("/health", func(w http.ResponseWriter,
	// r *http.Request) { w.Header().Set("Content-Type", "application/json");
	// w.WriteHeader(http.StatusOK); if err := json.NewEncoder(w).Encode(
	// map[string]string{"status": "ok"}); err != nil { log.Printf("health response: %v", err) } }).
	// Для этого фрагмента нужны encoding/json и net/http.

	// Защищенные маршруты (шаг 4): в отдельной группе подключите authMW.RequireAuth
	// через middleware.ToMiddleware, затем добавьте POST /posts и
	// POST /posts/{id}/comments. Убедитесь тестом, что публичные маршруты не
	// требуют JWT; event handler пишет только после успешного service.

	return nil
}
