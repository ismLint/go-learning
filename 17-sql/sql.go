package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

type Task struct {
	ID       int64
	Title    string
	Status   string
	Priority int16
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error load env: ", err)
	}

	var currentDB string

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	db, err := OpenDB(host, port, user, password, dbname)
	if err != nil {
		log.Fatal(err)
	}

	err = db.QueryRow("SELECT current_database()").Scan(&currentDB)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connected database: ", currentDB)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tasks, err := GetAllTasks(db, ctx)
	if err != nil {
		log.Fatal(err)
	}

	for _, task := range tasks {
		fmt.Printf(
			"ID: %d | TItle: %s | Status: %s | Priority: %d\n",
			task.ID,
			task.Title,
			task.Status,
			task.Priority,
		)
	}
}

func OpenDB(host, port, user,
	password, dbname string) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func GetAllTasks(db *sql.DB, ctx context.Context) ([]Task, error) {
	const query = `SELECT id, title, status, priority FROM tasks ORDER BY id;`

	rows, err := db.QueryContext(ctx, query)
	var tasks []Task
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var task Task
		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Status,
			&task.Priority,
		)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}
