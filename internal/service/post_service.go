package service

import (
	"blog-management-system/internal/model"
	"blog-management-system/internal/repository"
	"context"
)

// PostService содержит бизнес-правила создания и чтения постов.
type PostService struct {
	postRepo repository.PostRepository
	userRepo repository.UserRepository
}

// NewPostService создает бизнес-сервис постов. Репозитории передаются снаружи,
// чтобы сервис не знал о конкретном SQL-драйвере и мог тестироваться с fake.
func NewPostService(postRepo repository.PostRepository, userRepo repository.UserRepository) *PostService {
	return &PostService{
		postRepo: postRepo,
		userRepo: userRepo,
	}
}

// TODO: Реализовать Create; на вход поступают DTO и userID из auth context:
//  1. Отклоните nil req, вызовите req.Validate() и проверьте userID > 0.
//  2. Убедитесь через userRepo.GetByID(ctx, userID), что автор существует;
//     различайте not-found и сбой репозитория.
//  3. Соберите model.Post из title/content и userID; не принимайте author_id
//     из тела запроса.
//  4. Сохраните post через postRepo.Create. При ошибке верните nil и ошибку.
//  5. При успехе верните ту же модель с заполненным ID. EventLogger здесь не
//     вызывайте: событие отправит handler только после этого результата.
//
// Нормализуйте title согласно правилам DTO, оборачивайте ошибки репозитория и
// возвращайте доменную ошибку для отсутствующего автора.
// Пример бизнес-отказа: userID <= 0 или пользователь отсутствует -> запись
// поста не вызывается; authorID из request body не существует в DTO.
func (s *PostService) Create(ctx context.Context, userID int, req *model.PostCreateRequest) (*model.Post, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetByID:
// 1. Отклоните id <= 0 через ErrInvalidPostID.
// 2. Вызовите postRepo.GetByID(ctx, id); ошибку БД оберните через %w.
// 3. Преобразуйте nil,nil в ErrPostNotFound; при успехе верните post.
// HTTP-код и JSON-ответ формирует только handler.
// Пример: nil-модель без ошибки из репозитория становится ErrPostNotFound;
// ошибка самого репозитория остается ошибкой инфраструктуры.
func (s *PostService) GetByID(ctx context.Context, id int) (*model.Post, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать GetAll:
//  1. Проверьте limit 1..100 и offset >= 0; некорректные значения отклоните.
//  2. Получите страницу через postRepo.GetAll(ctx, limit, offset).
//  3. Получите полное количество через GetTotalCount; не считайте только строки
//     текущей страницы.
//  4. При любой ошибке верните nil, 0 и ошибку, не частичный успех.
//  5. При успехе верните страницу и total; пустая страница допустима.
// Пример: пустая страница — пустой slice и total=0, а не успешное nil-значение
// с неясной семантикой.
func (s *PostService) GetAll(ctx context.Context, limit, offset int) ([]*model.Post, int, error) {
	// TODO: реализовать
	return nil, 0, nil
}

// TODO: Необязательное расширение GetByAuthor:
//  1. Проверьте authorID > 0, limit 1..100 и offset >= 0.
//  2. Проверьте автора и заранее выберите документированный контракт для
//     несуществующего автора (not found либо пустой список).
//  3. Получите страницу GetByAuthorID и полный счетчик GetTotalCountByAuthorID.
//  4. При любой ошибке не возвращайте частичную страницу; при успехе верните
//     items и total. Не реализуйте маршрут как обязательный для диплома.
func (s *PostService) GetByAuthor(ctx context.Context, authorID int, limit, offset int) ([]*model.Post, int, error) {
	// TODO: реализовать
	return nil, 0, nil
}
