package repository

import (
	"backend-initial-scafolding/config"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
)

type Database struct {
	DatabaseName       string
	DatabaseUser       string
	DatabasePassword   string
	DatabaseHost       string
	DatabasePort       string
	DatabaseConnection *pgxpool.Pool
}

func NewDatabase(cfg *config.Config) *Database {
	db := &Database{
		DatabaseName:     cfg.DatabaseName,
		DatabaseUser:     cfg.DatabaseUser,
		DatabasePassword: cfg.DatabasePassword,
		DatabaseHost:     cfg.DatabaseHost,
		DatabasePort:     cfg.DatabasePort,
	}
	db.Connect()
	return db
}

func (db *Database) Connect() *Database {
	if db.DatabaseConnection != nil {
		return db
	}

	dsn := fmt.Sprintf("postgres://%v:%v@%v:%v/%v?sslmode=disable",
		db.DatabaseUser,
		db.DatabasePassword,
		db.DatabaseHost,
		db.DatabasePort,
		db.DatabaseName,
	)

	var err error
	var poolConnection *pgxpool.Pool

	for i := 0; i < 10; i++ {
		log.Printf("Trying to connect to database (Try %d/10)", i+1)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		poolConnection, err = pgxpool.New(ctx, dsn)

		if err == nil {
			err = poolConnection.Ping(ctx)
			if err == nil {
				log.Println("Successfully connected to database")
				break
			}
		}

		log.Printf("Error connecting: %v, Retrying in 3 seconds...", err)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		log.Fatalf("could not connect to database after 10 attempts: %v", err)
	}
	db.DatabaseConnection = poolConnection
	return db
}
