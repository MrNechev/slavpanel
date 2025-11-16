package database

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/sirupsen/logrus"

	"time"
)

type Config struct {
	User     string `mapstructure:"user"`
	Pass     string `mapstructure:"pass"`
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Database string `mapstructure:"database"`
}

type DB struct {
	ctx  Config
	Conn *sql.DB
}

func NewDB(conf Config) *DB {
	return &DB{ctx: conf}
}

func (db *DB) Connect() error {
	dbURL := fmt.Sprintf("%s:%s@(%s:%s)/%s?parseTime=true", db.ctx.User, db.ctx.Pass, db.ctx.Host, db.ctx.Port, db.ctx.Database)
	conn, err := sql.Open("mysql", dbURL)
	if err != nil {
		return fmt.Errorf("[database][connect] %v", err)
	}
	conn.SetMaxOpenConns(20)
	conn.SetMaxIdleConns(20)
	conn.SetConnMaxLifetime(time.Minute * 5)
	ctx, cancelFunc := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelFunc()
	err = conn.PingContext(ctx)
	if err != nil {
		return fmt.Errorf("[database][connect] %v", err)
	}
	db.Conn = conn

	return nil
}

func (db *DB) Close() {
	err := db.Conn.Close()
	if err != nil {
		logrus.Errorln("[database][close]", err)
	}
}
