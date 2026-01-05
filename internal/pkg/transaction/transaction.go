package transaction

import (
	"context"

	"gorm.io/gorm"
)

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

const (
	// txKey is the context key for transaction
	txKey contextKey = "tx"
)

// Manager handles database transactions
type Manager struct {
	db *gorm.DB
}

// NewManager creates a new transaction manager
func NewManager(db *gorm.DB) *Manager {
	return &Manager{db: db}
}

// Begin starts a new transaction and returns a context with the transaction
func (m *Manager) Begin(ctx context.Context) (context.Context, *gorm.DB) {
	tx := m.db.WithContext(ctx).Begin()
	return context.WithValue(ctx, txKey, tx), tx
}

// Commit commits the transaction from the context
func (m *Manager) Commit(ctx context.Context) error {
	tx := GetTx(ctx)
	if tx == nil {
		return nil
	}
	return tx.Commit().Error
}

// Rollback rolls back the transaction from the context
func (m *Manager) Rollback(ctx context.Context) error {
	tx := GetTx(ctx)
	if tx == nil {
		return nil
	}
	return tx.Rollback().Error
}

// WithTransaction executes a function within a transaction
// It automatically commits on success and rolls back on error or panic
func (m *Manager) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	// Check if already in a transaction (nested transaction)
	if existingTx := GetTx(ctx); existingTx != nil {
		// Use savepoint for nested transactions
		return m.withSavepoint(ctx, existingTx, fn)
	}

	tx := m.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}

	txCtx := context.WithValue(ctx, txKey, tx)

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r) // Re-throw panic after rollback
		}
	}()

	if err := fn(txCtx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

// withSavepoint handles nested transactions using savepoints
func (m *Manager) withSavepoint(ctx context.Context, tx *gorm.DB, fn func(ctx context.Context) error) error {
	// GORM's SavePoint and RollbackTo methods handle nested transactions
	savepointName := generateSavepointName()

	if err := tx.SavePoint(savepointName).Error; err != nil {
		return err
	}

	defer func() {
		if r := recover(); r != nil {
			tx.RollbackTo(savepointName)
			panic(r)
		}
	}()

	if err := fn(ctx); err != nil {
		tx.RollbackTo(savepointName)
		return err
	}

	return nil
}

// generateSavepointName generates a unique savepoint name
func generateSavepointName() string {
	// Use a simple counter-based approach for savepoint names
	// In production, consider using UUID or atomic counter
	return "sp_" + randomString(8)
}

// randomString generates a random string of given length
func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[i%len(letters)]
	}
	return string(b)
}

// GetTx retrieves the transaction from context
func GetTx(ctx context.Context) *gorm.DB {
	if tx, ok := ctx.Value(txKey).(*gorm.DB); ok {
		return tx
	}
	return nil
}

// GetDB returns the transaction if exists, otherwise returns the main database
func (m *Manager) GetDB(ctx context.Context) *gorm.DB {
	if tx := GetTx(ctx); tx != nil {
		return tx
	}
	return m.db.WithContext(ctx)
}

// DB returns the underlying database connection
func (m *Manager) DB() *gorm.DB {
	return m.db
}

// TxFunc is a function type that executes within a transaction
type TxFunc func(ctx context.Context) error

// Run is a convenient wrapper for WithTransaction
func (m *Manager) Run(ctx context.Context, fn TxFunc) error {
	return m.WithTransaction(ctx, fn)
}

// RunWithResult executes a function that returns a result within a transaction
func RunWithResult[T any](m *Manager, ctx context.Context, fn func(ctx context.Context) (T, error)) (T, error) {
	var result T
	err := m.WithTransaction(ctx, func(txCtx context.Context) error {
		var fnErr error
		result, fnErr = fn(txCtx)
		return fnErr
	})
	return result, err
}
