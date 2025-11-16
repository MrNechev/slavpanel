package database

import (
	"log"
	"slavpanel/app/api/models"
	"time"
)

func (db *DB) GetRemindersByUserID(userID int) ([]models.Reminder, error) {
	query := `
        SELECT id, user_id, title, description, date, time, send_text, created_at, updated_at
        FROM reminders
        WHERE user_id = ?;
    `
	rows, err := db.Conn.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reminders []models.Reminder
	for rows.Next() {
		var reminder models.Reminder
		if err := rows.Scan(&reminder.ID, &reminder.UserID, &reminder.Title, &reminder.Description, &reminder.Date, &reminder.Time, &reminder.SendText, &reminder.CreatedAt, &reminder.UpdatedAt); err != nil {
			return nil, err
		}
		// Parse the Time string into ParsedTime
		reminder.ParsedTime, err = time.Parse("15:04:05", reminder.Time)
		if err != nil {
			log.Println("Error parsing time:", err)
			reminder.ParsedTime = time.Time{} // Zero value if parsing fails
		}
		reminders = append(reminders, reminder)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return reminders, nil
}

func (db *DB) CreateReminder(reminder models.Reminder) error {
	query := `
        INSERT INTO reminders (user_id, title, description, date, time, send_text)
        VALUES (?, ?, ?, ?, ?, ?);
    `
	_, err := db.Conn.Exec(query,
		reminder.UserID,
		reminder.Title,
		reminder.Description,
		reminder.Date.Format("2006-01-02"),
		reminder.Time, // Pass time as a string
		reminder.SendText,
	)
	return err
}

func (db *DB) GetDueReminders(duration time.Duration) ([]models.Reminder, error) {
	now := time.Now()
	endTime := now.Add(duration)

	query := `
        SELECT id, user_id, title, description, date, time, send_text, created_at, updated_at
        FROM reminders
        WHERE send_text = TRUE
          AND sent = FALSE
          AND CONCAT(date, ' ', time) <= ?
    `

	rows, err := db.Conn.Query(query, endTime.Format("2006-01-02 15:04:05"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reminders []models.Reminder
	for rows.Next() {
		var r models.Reminder
		var dateStr, timeStr string
		if err := rows.Scan(&r.ID, &r.UserID, &r.Title, &r.Description, &dateStr, &timeStr, &r.SendText, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		r.Date, _ = time.Parse("2006-01-02", dateStr)
		r.Time = timeStr
		parsedTime, _ := time.Parse("15:04:05", timeStr)
		r.ParsedTime = time.Date(r.Date.Year(), r.Date.Month(), r.Date.Day(), parsedTime.Hour(), parsedTime.Minute(), parsedTime.Second(), 0, time.Local)
		reminders = append(reminders, r)
	}

	return reminders, nil
}

func (db *DB) MarkReminderAsSent(reminderID int) error {
	_, err := db.Conn.Exec("UPDATE reminders SET sent = TRUE WHERE id = ?", reminderID)
	return err
}
