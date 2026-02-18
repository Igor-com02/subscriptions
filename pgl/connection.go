package pgl

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

// Подключение к бд
func ConnectSql(ctx context.Context) *pgx.Conn {
	pg_user := os.Getenv("POSTGRES_USER")
	pg_pass := os.Getenv("POSTGRES_PASSWORD")
	pg_host := os.Getenv("POSTGRES_HOST")
	pg_port := os.Getenv("POSTGRES_PORT")
	pg_db := os.Getenv("POSTGRES_DB")

	conn, err := pgx.Connect(ctx, "postgres://"+pg_user+":"+pg_pass+"@"+pg_host+":"+pg_port+"/"+pg_db+"?sslmode=disable")

	if err != nil {
		panic(err)
	}

	if err := conn.Ping(ctx); err != nil {
		panic(err)
	}

	log.Println("Connect to bd success")

	return conn
}
