package usecase

import (
	"data_app/entity"
	"data_app/repository"
)

type FetchPostsUseCase struct {
	UserRepo repository.UserRepository
}

// コンストラクタ関数
func NewFetchPostUseCase(repo repository.UserRepository) *FetchPostsUseCase {
	return &FetchPostsUseCase {
		UserRepo: repo,
	}
}

// N + 1(普通にやった場合)
func (uc *FetchPostsUseCase) FetchUsers() (map[int][]entity.Post, error) {
	users, err := uc.UserRepo.GetAllUsers()
	if err != nil {
		return nil, err
	}

	result := make(map[int][]entity.Post)

	for _, u := range users {
		posts, _ := uc.UserRepo.GetPostsByUserID(u.ID)
		result[u.ID] = posts
	}
	return result, nil
}

// JOIN版
func (uc *FetchPostsUseCase) FetchWithJoin() (map[int][]entity.Post, error) {
	return uc.UserRepo.GetAllUsersWithPosts()
}
