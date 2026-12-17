package urlshorthener

import (
	"database/sql"
)

// TODO: sql library check
func initDB() (*sql.DB, error) {
	connStr := "user=postgres dbname=url_shortener password=yourpassword sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS urls (
			short_key VARCHAR(6) PRIMARY KEY,
			original_url TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT NOW()
		);
	`)
	return db, err
}
