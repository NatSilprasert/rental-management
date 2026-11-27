package database

import (
	"context"

	"gorm.io/gorm"
)

type txKey struct{}

// TxManager is the unit of work. Services wrap writes that must be atomic in
// WithTx, and every repository call that uses the ctx passed to fn joins the
// same transaction automatically (see Conn).
type TxManager struct {
	db *gorm.DB
}

func NewTxManager(db *gorm.DB) *TxManager { return &TxManager{db: db} }

// WithTx runs fn in a transaction. Returning an error (or panicking) rolls back.
// Nested calls reuse the outer transaction.
func (m *TxManager) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return fn(ctx)
	}
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// Conn returns the transaction stored in ctx if there is one, otherwise db
// bound to ctx. Repositories should always get their *gorm.DB through this.
func Conn(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx
	}
	return db.WithContext(ctx)
}
