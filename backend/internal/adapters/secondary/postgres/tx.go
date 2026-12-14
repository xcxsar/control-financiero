package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// RunInTx ejecuta fn dentro de una transacción SQL. Hace rollback ante cualquier
// error y devuelve el error de fn sin envolver para preservar errors.Is.
func RunInTx(ctx context.Context, db *sql.DB, opts *sql.TxOptions, fn func(tx *sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("postgres: iniciar transacción: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("postgres: confirmar transacción: %w", err)
	}
	return nil
}

// IsUniqueViolation detecta SQLSTATE 23505 (unique_violation).
func IsUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	return errors.As(err, &pgErr) && pgErr.SQLState() == "23505"
}

// IsForeignKeyViolation detecta SQLSTATE 23503 (foreign_key_violation).
func IsForeignKeyViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	return errors.As(err, &pgErr) && pgErr.SQLState() == "23503"
}
