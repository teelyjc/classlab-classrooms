package database

import (
	"fmt"

	_ "github.com/jackc/pgx/stdlib"

	"github.com/jmoiron/sqlx"
	"github.com/teelyjc/classlab/internal/config"
)

type SQL struct {
	DB *sqlx.DB
}

func New(config *config.PostgreSQLConfig) (*SQL, error) {
	db, err := sqlx.Connect(
		"pgx",
		fmt.Sprintf(
			"postgresql://%s:%s@%s:%s/%s",
			config.User, config.Password, config.Host, config.Port, config.Database))
	if err != nil {
		return nil, err
	}

	return &SQL{
		DB: db,
	}, nil
}

func (p *SQL) ExecuteTx(fn func(*sqlx.Tx) error) (err error) {
	tx, err := p.DB.Beginx()
	if err != nil {
		return fmt.Errorf("cannot begin this transaction, %w", err)
	}

	defer func() {
		if r := recover(); err != nil {
			if rbErr := tx.Rollback(); err != nil {
				err = fmt.Errorf("unable to rollback transaction, %v: %w", err, rbErr)
			}
			panic(r)
		}
		if err != nil {
			if rbErr := tx.Rollback(); err != nil {
				err = fmt.Errorf("unable to rollback transaction from error, %v: %w", err, rbErr)
				return
			}
		}

		if cErr := tx.Commit(); cErr != nil {
			err = fmt.Errorf("unable to commit this transaction, %v: %w", err, cErr)
		}
	}()

	return fn(tx)
}
