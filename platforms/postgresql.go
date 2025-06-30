package platforms

import (
	"fmt"

	_ "github.com/jackc/pgx/stdlib"

	"github.com/jmoiron/sqlx"
	"github.com/teelyjc/classlab-students-platform/internal/config"
)

type PostgreSQLx struct {
	DB *sqlx.DB
}

func NewPostgreSQLx(config *config.PostgreSQLConfig) (*PostgreSQLx, error) {
	db, err := sqlx.Connect(
		"pgx",
		fmt.Sprintf(
			"postgresql://%s:%s@%s:%s/%s",
			config.User, config.Password, config.Host, config.Port, config.Database))
	if err != nil {
		return nil, err
	}

	return &PostgreSQLx{
		DB: db,
	}, nil
}
