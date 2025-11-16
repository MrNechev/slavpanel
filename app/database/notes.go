package database

import (
	"database/sql"
	"slavpanel/app/api/models"

	"github.com/sirupsen/logrus"
)

// GetSectionsByUserID fetches all note sections for a user
func (db *DB) GetSectionsByUserID(userID int) ([]models.NoteSection, error) {
	query := `
        SELECT id, user_id, name, created_at, updated_at
        FROM note_sections
        WHERE user_id = ?;
    `

	rows, err := db.Conn.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sections []models.NoteSection
	for rows.Next() {
		var section models.NoteSection
		err := rows.Scan(&section.ID, &section.UserID, &section.Name, &section.CreatedAt, &section.UpdatedAt)
		if err != nil {
			return nil, err
		}
		sections = append(sections, section)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return sections, nil
}

// GetNotesByUserID fetches all notes for a user
func (db *DB) GetNotesByUserID(userID int) ([]models.Note, error) {
	query := `
        SELECT id, section_id, user_id, header, content, created_at, updated_at
        FROM notes
        WHERE user_id = ?;
    `

	rows, err := db.Conn.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []models.Note
	for rows.Next() {
		var note models.Note
		err := rows.Scan(&note.ID, &note.SectionID, &note.UserID, &note.Header, &note.Content, &note.CreatedAt, &note.UpdatedAt)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return notes, nil
}

func (db *DB) CreateNote(note models.Note) (int, error) {
	query := `
        INSERT INTO notes (section_id, user_id, header, content)
        VALUES (?, ?, ?, ?);
    `
	result, err := db.Conn.Exec(query, note.SectionID, note.UserID, note.Header, note.Content)
	if err != nil {
		return 0, err
	}
	insertID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(insertID), nil
}

func (db *DB) EditNote(note models.Note) error {
	query := `
        UPDATE notes
        SET header = ?, content = ?, updated_at = CURRENT_TIMESTAMP
        WHERE id = ? AND user_id = ?;
    `
	_, err := db.Conn.Exec(query, note.Header, note.Content, note.ID, note.UserID)
	return err
}

func (db *DB) DeleteNote(noteID int, userID int) error {
	query := `
        DELETE FROM notes
        WHERE id = ? AND user_id = ?;
    `
	_, err := db.Conn.Exec(query, noteID, userID)
	return err
}

// GetNoteByID retrieves a specific note by ID and user ID
func (db *DB) GetNoteByID(noteID int, userID int) (models.Note, error) {
	query := `
        SELECT id, section_id, user_id, header, content, created_at, updated_at
        FROM notes
        WHERE id = ? AND user_id = ?;
    `
	var note models.Note
	err := db.Conn.QueryRow(query, noteID, userID).Scan(
		&note.ID, &note.SectionID, &note.UserID, &note.Header, &note.Content, &note.CreatedAt, &note.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return note, nil
		}
		return note, err
	}
	return note, nil
}

func (db *DB) CreateSection(section models.NoteSection) (int, error) {
	query := `
        INSERT INTO note_sections (user_id, name)
        VALUES (?, ?);
    `
	result, err := db.Conn.Exec(query, section.UserID, section.Name)
	if err != nil {
		return 0, err
	}
	insertID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(insertID), nil
}

func (db *DB) EditSection(section models.NoteSection) error {
	query := `
        UPDATE note_sections
        SET name = ?, updated_at = CURRENT_TIMESTAMP
        WHERE id = ? AND user_id = ?;
    `
	_, err := db.Conn.Exec(query, section.Name, section.ID, section.UserID)
	return err
}

func (db *DB) DeleteSection(sectionID int, userID int) error {
	query := `
        DELETE FROM note_sections
        WHERE id = ? AND user_id = ?;
    `
	_, err := db.Conn.Exec(query, sectionID, userID)
	return err
}

// GetSectionByID retrieves a specific note section by ID and user ID
func (db *DB) GetSectionByID(sectionID int, userID int) (models.NoteSection, error) {
	query := `
        SELECT id, user_id, name, created_at, updated_at
        FROM note_sections
        WHERE id = ? AND user_id = ?;
    `
	var section models.NoteSection
	err := db.Conn.QueryRow(query, sectionID, userID).Scan(
		&section.ID, &section.UserID, &section.Name, &section.CreatedAt, &section.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return section, nil
		}
		return section, err
	}
	return section, nil
}

// Todo List functions
func (db *DB) GetTodoListsByUserID(userID int) ([]models.TodoList, error) {
	query := `
        SELECT id, user_id, name, created_at, updated_at
        FROM todo_lists
        WHERE user_id = ?;
    `
	rows, err := db.Conn.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todoLists []models.TodoList
	for rows.Next() {
		var todoList models.TodoList
		err := rows.Scan(&todoList.ID, &todoList.UserID, &todoList.Name, &todoList.CreatedAt, &todoList.UpdatedAt)
		if err != nil {
			return nil, err
		}
		todoLists = append(todoLists, todoList)
	}
	return todoLists, nil
}

func (db *DB) GetTodoItemsByUserID(userID int) ([]models.TodoItem, error) {
	query := `
        SELECT id, todo_list_id, user_id, content, completed, created_at, updated_at
        FROM todo_items
        WHERE user_id = ?;
    `
	rows, err := db.Conn.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.TodoItem
	for rows.Next() {
		var item models.TodoItem
		err := rows.Scan(&item.ID, &item.TodoListID, &item.UserID, &item.Content, &item.Completed, &item.CreatedAt, &item.UpdatedAt)
		if err != nil {
			return nil, err
		}
		logrus.Printf("Retrieved todo item - ID: %d, Content: '%s', Completed: %t", item.ID, item.Content, item.Completed)
		items = append(items, item)
	}
	logrus.Printf("Total todo items retrieved: %d", len(items))
	return items, nil
}

func (db *DB) CreateTodoList(todoList models.TodoList) (int, error) {
	query := `
        INSERT INTO todo_lists (user_id, name)
        VALUES (?, ?);
    `
	result, err := db.Conn.Exec(query, todoList.UserID, todoList.Name)
	if err != nil {
		return 0, err
	}
	insertID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(insertID), nil
}

func (db *DB) CreateTodoItem(item models.TodoItem) (int, error) {
	query := `
        INSERT INTO todo_items (todo_list_id, user_id, content, completed)
        VALUES (?, ?, ?, ?);
    `
	// Debug logging
	logrus.Printf("DB CreateTodoItem - TodoListID: %d, UserID: %d, Content: '%s', Completed: %t", item.TodoListID, item.UserID, item.Content, item.Completed)

	result, err := db.Conn.Exec(query, item.TodoListID, item.UserID, item.Content, item.Completed)
	if err != nil {
		logrus.Printf("DB error: %v", err)
		return 0, err
	}
	insertID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	logrus.Printf("Successfully inserted todo item with ID: %d", insertID)
	return int(insertID), nil
}

func (db *DB) UpdateTodoItem(item models.TodoItem) error {
	query := `
        UPDATE todo_items
        SET content = ?, completed = ?, updated_at = CURRENT_TIMESTAMP
        WHERE id = ? AND user_id = ?;
    `
	_, err := db.Conn.Exec(query, item.Content, item.Completed, item.ID, item.UserID)
	return err
}

func (db *DB) DeleteTodoList(todoListID int, userID int) error {
	query := `
        DELETE FROM todo_lists
        WHERE id = ? AND user_id = ?;
    `
	_, err := db.Conn.Exec(query, todoListID, userID)
	return err
}

func (db *DB) DeleteTodoItem(itemID int, userID int) error {
	query := `
        DELETE FROM todo_items
        WHERE id = ? AND user_id = ?;
    `
	_, err := db.Conn.Exec(query, itemID, userID)
	return err
}
