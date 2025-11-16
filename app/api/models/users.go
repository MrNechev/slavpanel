package models

import "time"

type User struct {
	Username  string    `post:"username"`
	Email     string    `post:"email"`
	Password  string    `post:"password"`
	ID        int       "id"
	IsAdmin   int       "is_admin"
	CreatedAt time.Time "created_at"
}

type LoginPayload struct {
	Email    string `post:"email"`
	Password string `post:"password"`
}
