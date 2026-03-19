package schema

import (
	"context"

	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/ex"
)

func InitSchema(ctx context.Context, db sql.Database) error {
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS tickets
		(
		    ticket_id      UUID PRIMARY KEY,
		    status         VARCHAR(255)   NOT NULL,
		    price_amount   NUMERIC(10, 2) NOT NULL,
		    price_currency CHAR(3)        NOT NULL,
		    customer_email VARCHAR(255)   NOT NULL,
		    deleted_at     TIMESTAMP      NULL
		);
		
		CREATE TABLE IF NOT EXISTS shows
		(
		    show_id           UUID PRIMARY KEY,
		    dead_nation_id    UUID         NOT NULL,
		    number_of_tickets INT          NOT NULL,
		    start_time        TIMESTAMP    NOT NULL,
		    title             VARCHAR(255) NOT NULL,
		    venue             VARCHAR(255) NOT NULL,
		    UNIQUE (dead_nation_id)
		);
		
		CREATE TABLE IF NOT EXISTS bookings
		(
		    booking_id        UUID PRIMARY KEY,
		    show_id           UUID         NOT NULL,
		    number_of_tickets INT          NOT NULL,
		    customer_email    VARCHAR(255) NOT NULL,
		    FOREIGN KEY (show_id) REFERENCES shows (show_id)
		);
		
		CREATE TABLE IF NOT EXISTS read_model_ops_bookings
		(
		    booking_id UUID PRIMARY KEY,
		    payload    JSONB NOT NULL
		);
		
		CREATE TABLE IF NOT EXISTS events
		(
		    event_id      UUID PRIMARY KEY,
		    published_at  TIMESTAMP    NOT NULL,
		    event_name    VARCHAR(255) NOT NULL,
		    event_payload JSONB        NOT NULL
		);
		
		CREATE TABLE IF NOT EXISTS vip_bundles
		(
		    vip_bundle_id UUID PRIMARY KEY,
		    booking_id    UUID  NOT NULL UNIQUE,
		    payload       JSONB NOT NULL
		);
	`)

	return ex.Unexpected(err)
}
