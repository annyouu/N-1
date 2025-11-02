package entity

type User struct {
	ID int
	Name string
}

type Post struct {
	ID int
	UserID int
	Body string
}

