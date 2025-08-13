package config

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
)

var Conn *pgx.Conn

func ConnectDatabase() {
	dsn := "postgres://melos:Melos@1234@localhost:5433/auth_app"

	var err error
	Conn, err = pgx.Connect(context.Background(), dsn)
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}

	fmt.Println("✅ Database connected!")
}
