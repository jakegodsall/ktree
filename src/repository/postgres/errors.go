package postgres

import (
    "errors"

    "github.com/jackc/pgx/v5/pgconn"
)

// isDuplicate reports whether err is a primary key or unique constraint
// violation, i.e. the row already exists.
func isDuplicate(err error) bool {
    var pgErr *pgconn.PgError

    if !errors.As(err, &pgErr) {
        return false
    }

    return pgErr.Code == "23505"
}
