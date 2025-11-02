package infrastructure

import (
	"database/sql"
	"data_app/entity"
	"data_app/repository"
)

type PgUserRepository struct {
	db *sql.DB
}

func NewPgUserRepository(db *sql.DB) repository.UserRepository {
	return &PgUserRepository{
		db: db,
	}
}

func (r *PgUserRepository) GetAllUsers() ([]entity.User, error) {
	rows, err := r.db.Query("SELECT id, name FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []entity.User
	for rows.Next() {
		var u entity.User
		rows.Scan(&u.ID, &u.Name)
		users = append(users, u)
	}
	return users, nil
}

func (r *PgUserRepository) GetPostsByUserID(userID int) ([]entity.Post, error) {
	rows, err := r.db.Query("SELECT id, user_id, body FROM posts WHERE user_id = $1", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []entity.Post
	for rows.Next() {
		var p entity.Post
		rows.Scan(&p.ID, &p.UserID, &p.Body)
		posts = append(posts, p)
	}
	return posts, nil
}

func (r *PgUserRepository) GetAllUsersWithPosts() (map[int][]entity.Post, error) {
	rows, err := r.db.Query(`
		SELECT u.id, p.id, p.body
		FROM users u
		INNER JOIN posts p ON p.user_id = u.id
		ORDER BY u.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int][]entity.Post)
	for rows.Next() {
		var uid int
		var pid sql.NullInt64
		var body sql.NullString
		rows.Scan(&uid, &pid, &body)

		if pid.Valid {
			result[uid] = append(result[uid], entity.Post{
				ID: int(pid.Int64),
				UserID: uid,
				Body: body.String,
			})
		} else {
			result[uid] = []entity.Post{}
		}
	}
	return result, nil
}