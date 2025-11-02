package repository

import "data_app/entity"

type UserRepository interface {
	GetAllUsers() ([]entity.User, error)
	// N+1用
	GetPostsByUserID(userID int) ([]entity.Post, error)
	// JOIN用
	GetAllUsersWithPosts() (map[int][]entity.Post, error)
}

