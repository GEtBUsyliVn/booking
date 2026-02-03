package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/GEtBUsyliVn/booking/config"
	_ "github.com/jackc/pgx/v5/stdlib" // драйвер
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

func NewDB(config *config.Config, log *zap.Logger) (*sqlx.DB, error) {
	c := config.Database
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", c.User, c.Password, c.Host, c.Port, c.Database)
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`SET TIME ZONE 'UTC'`)
	if err != nil {
		return nil, err
	}

	// проверка подключения
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err = db.PingContext(ctx); err != nil {
		return nil, err
	}
	var exists bool
	_ = db.QueryRowContext(ctx, `
    select exists(
        select 1 from information_schema.tables
        where table_schema='public' and table_name='rooms'
    )
`).Scan(&exists)
	//if err != nil {  }
	if !exists {
		log.Fatal("rooms table not found in connected database")
	}

	// пул соединений
	db.SetMaxOpenConns(c.MaxOpenConns)
	db.SetMaxIdleConns(c.MaxIdleConns)
	db.SetConnMaxLifetime(c.ConnMaxLifetime * time.Minute)

	return db, nil
}
