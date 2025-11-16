package database

import (
	"database/sql"
	"errors"
	"slavpanel/app/api/models"
	"slavpanel/app/foundation/errpkg"

	"github.com/sirupsen/logrus"
)

func (db *DB) GetUserByID(userID int) (models.User, error) {
	var user models.User
	query := `
        SELECT id, username, email, created_at
        FROM users
        WHERE id = ?;
    `
	err := db.Conn.QueryRow(query, userID).Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

func (db *DB) CreateUserRecord(user models.User, passHash []byte) error {
	query := "INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)"

	_, err := db.Conn.Exec(query, user.Username, user.Email, string(passHash))
	if err != nil {
		return errpkg.WrapWithContext(err, "db - CreateUserRecord", "exec failed")
	}
	return nil
}

func (db *DB) UserExists(email, username string) (bool, bool, bool, error) {
	var usernameExists, emailExists, bothExist bool

	queryEmail := "SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)"
	err := db.Conn.QueryRow(queryEmail, email).Scan(&emailExists)
	if err != nil {
		logrus.Errorln(errpkg.WrapWithContext(err, "db - UserExists", "error checking email existence"))
		return false, false, false, errors.New("error checking email existence")
	}

	queryUsername := "SELECT EXISTS(SELECT 1 FROM users WHERE username = ?)"
	err = db.Conn.QueryRow(queryUsername, username).Scan(&usernameExists)
	if err != nil {
		logrus.Errorln(errpkg.WrapWithContext(err, "db - UserExists", "error checking username existence"))
		return false, false, false, errors.New("error checking username existence")
	}

	if usernameExists && emailExists {
		queryBoth := "SELECT EXISTS(SELECT 1 FROM users WHERE username = ? AND email = ?)"
		err = db.Conn.QueryRow(queryBoth, username, email).Scan(&bothExist)
		if err != nil {
			logrus.Errorln(errpkg.WrapWithContext(err, "db - UserExists", "error checking combined existence"))
			return false, false, false, errors.New("error checking combined existence")
		}
	}

	return usernameExists, emailExists, bothExist, nil
}

func (db *DB) CheckEmailAndFetchPass(email string) (models.User, error) {
	var user models.User
	query := "SELECT id, email, password_hash, is_admin FROM users WHERE email = ?"
	err := db.Conn.QueryRow(query, email).Scan(&user.ID, &user.Email, &user.Password, &user.IsAdmin)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, errors.New("no such email")
		}
		logrus.Errorln(errpkg.WrapWithContext(err, "db - CheckEmailAndFetchPass", "error fetching user credentials"))
		return models.User{}, errors.New("internal server error")
	}
	return user, nil
}
