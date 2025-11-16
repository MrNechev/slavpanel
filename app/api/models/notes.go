package models

import "time"

type NoteSection struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Notes     []Note    `json:"notes"`
}

type Note struct {
	ID        int       `json:"id"`
	SectionID int       `json:"section_id"`
	UserID    int       `json:"user_id"`
	Header    string    `json:"header"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TodoList struct {
	ID        int        `json:"id"`
	UserID    int        `json:"user_id"`
	Name      string     `json:"name"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Items     []TodoItem `json:"items"`
}

type TodoItem struct {
	ID         int       `json:"id"`
	TodoListID int       `json:"todo_list_id"`
	UserID     int       `json:"user_id"`
	Content    string    `json:"content"`
	Completed  bool      `json:"completed"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
