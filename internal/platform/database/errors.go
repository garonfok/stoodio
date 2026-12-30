package database

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// MapNotFound returns notFound if the query found no row, and otherwise wraps
// err with msg. A nil err stays nil
func MapNotFound(err error, notFound error, msg string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound
	}
	return fmt.Errorf("%s: %w", msg, err)
}

// MapWriteError turns constraint violations into a module's own errors: a
// missing parent row (foreign key, 23503) and a duplicate (unique or primary
// key, 23505). Pass nil for a case that can't happen. A nil err stays nil
func MapWriteError(err error, missingParent error, duplicate error, msg string) error {
	if err == nil {
		return nil
	}
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch {
		case pgErr.Code == "23503" && missingParent != nil:
			return missingParent
		case pgErr.Code == "23505" && duplicate != nil:
			return duplicate
		}
	}
	return fmt.Errorf("%s: %w", msg, err)
}
