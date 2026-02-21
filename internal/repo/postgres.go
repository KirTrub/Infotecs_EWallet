package repo

import (
	"fmt"
	"log"
	"os"

	"github.com/KirTrub/Infotecs_EWallet/internal/models"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/necmettindev/randomstring"
)

type Config struct {
	Host     string
	Port     string
	Username string
	Password string
	DBName   string
	SSLMode  string
}



func NewPostgresDB(cfg Config) (*sqlx.DB, error) {
	db, err := sqlx.Open("postgres", fmt.Sprintf("host=%s port=%s user=%s dbname=%s password=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.Username, cfg.DBName, cfg.Password, cfg.SSLMode))
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}

func MigrateDB(db *sqlx.DB) error {
	driver, err := postgres.WithInstance(db.DB, &postgres.Config{})
	if err != nil {
		return err
	}
	wd, err := os.Getwd()
	if err != nil {
		return err
	}

	sourceURL := fmt.Sprintf("file://%s/internal/schema", wd)

	m, err := migrate.NewWithDatabaseInstance(
		sourceURL,
		"postgres",
		driver,
	)
	if err != nil {
		return err
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}
	log.Println("Migrations applied")
	return nil
}

func InitWallets(db *sqlx.DB) error {
	var count int

	if err := db.Get(&count, "SELECT count(*) FROM wallets"); err != nil {
		return err
	}

	if count == 0 {
		opts := randomstring.GenerationOptions{
			Length: 10,
		}
		var wallets = make([]models.Wallet, 0, 10)
		for range 10 {
			randstr, _ := randomstring.GenerateString(opts)
			wallets = append(wallets, models.Wallet{Id: randstr, Balance: 100.0})
		}

		insert := `INSERT INTO wallets (id, balance) VALUES (:id, :balance)`
		_, err := db.NamedExec(insert, wallets)

		if err != nil {
			return err
		}

		log.Println("Initilized 10 wallets")
	} else {
		log.Println("Wallets are already exists")
	}

	return nil
}

func PrepareDB(db *sqlx.DB) error {
	if err := MigrateDB(db); err != nil {
		return err
	}
	if err := InitWallets(db); err != nil {
		return err
	}
	return nil
}
