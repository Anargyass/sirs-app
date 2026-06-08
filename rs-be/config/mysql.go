package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var mysqlDB *sql.DB

// InitMySQL opens the MySQL connection and configures the connection pool.
// Reads DB_DSN from environment. Fatals if not set or unreachable.
func InitMySQL() *sql.DB {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("FATAL: DB_DSN environment variable is not set")
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("FATAL: Failed to open MySQL connection: %v", err)
	}

	// Connection pooling — prevents DB crash under concurrent load
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatalf("FATAL: MySQL ping failed: %v", err)
	}

	fmt.Println("[MySQL] Connected successfully")
	mysqlDB = db
	return db
}

// GetDB returns the shared MySQL *sql.DB instance.
func GetDB() *sql.DB {
	return mysqlDB
}
