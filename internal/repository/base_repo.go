package repository

import (
	"context"

	"gorm.io/gorm"
)

// BaseRepoer defines the interface for base repository operations
type BaseRepoer[T any] interface {
	Create(ctx context.Context, entity *T) error
	CreateBatch(ctx context.Context, entities []*T) error
	Update(ctx context.Context, entity *T) error
	UpdateFields(ctx context.Context, id uint64, fields map[string]interface{}) error
	Delete(ctx context.Context, id uint64) error
	DeleteSoft(ctx context.Context, id uint64) error
	FindByID(ctx context.Context, id uint64) (*T, error)
	FindAll(ctx context.Context) ([]*T, error)
	FindByIDs(ctx context.Context, ids []uint64) ([]*T, error)
	Count(ctx context.Context) (int64, error)
	Exists(ctx context.Context, id uint64) (bool, error)
}

// BaseRepo provides generic CRUD operations for any model
type BaseRepo[T any] struct {
	db *gorm.DB
}

// NewBaseRepo creates a new base repository
func NewBaseRepo[T any](db *gorm.DB) *BaseRepo[T] {
	return &BaseRepo[T]{db: db}
}

// DB returns the underlying GORM database instance
func (r *BaseRepo[T]) DB() *gorm.DB {
	return r.db
}

// WithContext returns a new repository with context
func (r *BaseRepo[T]) WithContext(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx)
}

// Create inserts a new entity
func (r *BaseRepo[T]) Create(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Create(entity).Error
}

// CreateBatch inserts multiple entities
func (r *BaseRepo[T]) CreateBatch(ctx context.Context, entities []*T) error {
	return r.db.WithContext(ctx).Create(entities).Error
}

// Update updates an existing entity
func (r *BaseRepo[T]) Update(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Save(entity).Error
}

// UpdateFields updates specific fields of an entity
func (r *BaseRepo[T]) UpdateFields(ctx context.Context, id uint64, fields map[string]interface{}) error {
	var entity T
	return r.db.WithContext(ctx).Model(&entity).Where("id = ?", id).Updates(fields).Error
}

// Delete permanently deletes an entity
func (r *BaseRepo[T]) Delete(ctx context.Context, id uint64) error {
	var entity T
	return r.db.WithContext(ctx).Unscoped().Delete(&entity, id).Error
}

// DeleteSoft soft deletes an entity (sets deleted_at)
func (r *BaseRepo[T]) DeleteSoft(ctx context.Context, id uint64) error {
	var entity T
	return r.db.WithContext(ctx).Delete(&entity, id).Error
}

// FindByID retrieves an entity by its ID
func (r *BaseRepo[T]) FindByID(ctx context.Context, id uint64) (*T, error) {
	var entity T
	err := r.db.WithContext(ctx).First(&entity, id).Error
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

// FindAll retrieves all entities
func (r *BaseRepo[T]) FindAll(ctx context.Context) ([]*T, error) {
	var entities []*T
	err := r.db.WithContext(ctx).Find(&entities).Error
	return entities, err
}

// FindByIDs retrieves entities by their IDs
func (r *BaseRepo[T]) FindByIDs(ctx context.Context, ids []uint64) ([]*T, error) {
	var entities []*T
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&entities).Error
	return entities, err
}

// Count returns the total count of entities
func (r *BaseRepo[T]) Count(ctx context.Context) (int64, error) {
	var count int64
	var entity T
	err := r.db.WithContext(ctx).Model(&entity).Count(&count).Error
	return count, err
}

// Exists checks if an entity with the given ID exists
func (r *BaseRepo[T]) Exists(ctx context.Context, id uint64) (bool, error) {
	var count int64
	var entity T
	err := r.db.WithContext(ctx).Model(&entity).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// Paginate retrieves paginated results
func (r *BaseRepo[T]) Paginate(ctx context.Context, page, pageSize int) ([]*T, int64, error) {
	var entities []*T
	var total int64

	db := r.db.WithContext(ctx)
	var entity T

	// Get total count
	if err := db.Model(&entity).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Find(&entities).Error; err != nil {
		return nil, 0, err
	}

	return entities, total, nil
}

// FindWithCondition retrieves entities with custom conditions
func (r *BaseRepo[T]) FindWithCondition(ctx context.Context, condition interface{}, args ...interface{}) ([]*T, error) {
	var entities []*T
	err := r.db.WithContext(ctx).Where(condition, args...).Find(&entities).Error
	return entities, err
}

// FirstWithCondition retrieves the first entity matching the condition
func (r *BaseRepo[T]) FirstWithCondition(ctx context.Context, condition interface{}, args ...interface{}) (*T, error) {
	var entity T
	err := r.db.WithContext(ctx).Where(condition, args...).First(&entity).Error
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

// Transaction executes a function within a transaction
func (r *BaseRepo[T]) Transaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(fn)
}
