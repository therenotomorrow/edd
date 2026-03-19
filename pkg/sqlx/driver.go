package sqlx

import (
	"github.com/jmoiron/sqlx"
	"github.com/uptrace/opentelemetry-go-extra/otelsql"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

const driverName = "postgres"

func Driver(config Config) (*sqlx.DB, error) {
	err := config.Validate()
	if err != nil {
		return nil, ErrInvalidConfig.Because(err)
	}

	stdb, err := otelsql.Open(driverName, config.DSN,
		otelsql.WithAttributes(semconv.DBSystemPostgreSQL),
		otelsql.WithDBName("db"),
	)
	if err != nil {
		return nil, ErrInvalidConfig.Because(err)
	}

	return sqlx.NewDb(stdb, driverName), nil
}

func Must(config Config) *sqlx.DB {
	driver, err := Driver(config)
	if err != nil {
		panic(err)
	}

	return driver
}
