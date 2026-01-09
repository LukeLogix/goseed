package database

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
	"gorm.io/plugin/dbresolver"

	"winner-spider/internal/config"
	"winner-spider/internal/model"
	"winner-spider/internal/pkg/logger"
)

// GormParams contains dependencies for GORM initialization
type GormParams struct {
	fx.In
	Config *config.Config
	Logger *zap.Logger
}

// GormResult contains GORM database instance
type GormResult struct {
	fx.Out
	DB *gorm.DB
}

// NewGormDB creates and configures a GORM database connection
func NewGormDB(params GormParams) (GormResult, error) {
	cfg := params.Config
	log := params.Logger

	if !cfg.Database.Enabled {
		log.Info("database disabled, skipping GORM initialization")
		return GormResult{}, nil
	}

	// Build master DSN
	masterDSN := buildDSN(cfg.Database.Master, cfg.Database.DBName)

	// Configure GORM logger
	gormLog := newGormLogger(cfg.App.Debug, log)

	// Open connection to master
	db, err := gorm.Open(mysql.Open(masterDSN), &gorm.Config{
		Logger:                                   gormLog,
		DisableForeignKeyConstraintWhenMigrating: true,
		PrepareStmt:                              true,
	})
	if err != nil {
		return GormResult{}, fmt.Errorf("failed to connect to master database: %w", err)
	}

	// Configure read-write separation if slaves are configured
	if len(cfg.Database.Slaves) > 0 {
		if err := configureReadWriteSeparation(db, cfg, log); err != nil {
			return GormResult{}, err
		}
	}

	// Configure connection pool
	if err := configureConnectionPool(db, log); err != nil {
		return GormResult{}, err
	}

	log.Info("GORM database connection established",
		zap.String("master", fmt.Sprintf("%s:%d", cfg.Database.Master.Host, cfg.Database.Master.Port)),
		zap.Int("slaves", len(cfg.Database.Slaves)),
	)

	return GormResult{DB: db}, nil
}

// buildDSN constructs a MySQL DSN string
func buildDSN(conn config.DBConnection, dbName string) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		conn.Username, conn.Password,
		conn.Host, conn.Port, dbName)
}

// configureReadWriteSeparation sets up read replicas using dbresolver
func configureReadWriteSeparation(db *gorm.DB, cfg *config.Config, log *zap.Logger) error {
	var replicas []gorm.Dialector
	for _, slave := range cfg.Database.Slaves {
		slaveDSN := buildDSN(slave, cfg.Database.DBName)
		replicas = append(replicas, mysql.Open(slaveDSN))
		log.Info("configured read replica",
			zap.String("host", slave.Host),
			zap.Int("port", slave.Port),
		)
	}

	resolver := dbresolver.Register(dbresolver.Config{
		Replicas: replicas,
		Policy:   dbresolver.RandomPolicy{},
	})

	if err := db.Use(resolver); err != nil {
		return fmt.Errorf("failed to configure read replicas: %w", err)
	}

	return nil
}

// configureConnectionPool sets up the connection pool parameters
func configureConnectionPool(db *gorm.DB, log *zap.Logger) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	log.Info("connection pool configured",
		zap.Int("maxIdleConns", 10),
		zap.Int("maxOpenConns", 100),
		zap.Duration("connMaxLifetime", time.Hour),
		zap.Duration("connMaxIdleTime", 10*time.Minute),
	)

	return nil
}

// AutoMigrate runs GORM auto migration for all models
func AutoMigrate(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	return db.AutoMigrate(model.AllModels()...)
}

// CloseDB closes the database connection
func CloseDB(db *gorm.DB, log *zap.Logger) error {
	if db == nil {
		return nil
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	log.Info("closing database connection")
	return sqlDB.Close()
}

// gormZapLogger adapts zap logger for GORM
type gormZapLogger struct {
	log                   *zap.Logger
	SlowThreshold         time.Duration
	IgnoreRecordNotFound  bool
	LogLevel              gormlogger.LogLevel
}

func newGormLogger(debug bool, log *zap.Logger) gormlogger.Interface {
	level := gormlogger.Warn
	if debug {
		level = gormlogger.Info
	}

	return &gormZapLogger{
		log:                  log.Named("gorm"),
		SlowThreshold:        200 * time.Millisecond,
		IgnoreRecordNotFound: true,
		LogLevel:             level,
	}
}

func (l *gormZapLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	newLogger := *l
	newLogger.LogLevel = level
	return &newLogger
}

func (l *gormZapLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= gormlogger.Info {
		l.log.Sugar().Infof(msg, data...)
	}
}

func (l *gormZapLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= gormlogger.Warn {
		l.log.Sugar().Warnf(msg, data...)
	}
}

func (l *gormZapLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= gormlogger.Error {
		l.log.Sugar().Errorf(msg, data...)
	}
}

func (l *gormZapLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	if l.LogLevel <= gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()

	fields := []zap.Field{
		zap.Duration("elapsed", elapsed),
		zap.Int64("rows", rows),
		zap.String("sql", sql),
	}

	// Extract request ID from context if available
	if requestID := ctx.Value("requestId"); requestID != nil {
		fields = append(fields, zap.Any("requestId", requestID))
	}

	switch {
	case err != nil && l.LogLevel >= gormlogger.Error:
		if !l.IgnoreRecordNotFound || err != gorm.ErrRecordNotFound {
			fields = append(fields, zap.Error(err))
			l.log.Error("query error", fields...)
		}
	case elapsed > l.SlowThreshold && l.SlowThreshold != 0 && l.LogLevel >= gormlogger.Warn:
		l.log.Warn("slow query", fields...)
	case l.LogLevel >= gormlogger.Info:
		l.log.Debug("query", fields...)
	}
}

// RegisterGormLifecycle registers GORM lifecycle hooks with fx
func RegisterGormLifecycle(lc fx.Lifecycle, db *gorm.DB, log *zap.Logger) {
	if db == nil {
		return
	}

	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			return CloseDB(db, log)
		},
	})
}

// ProvideDB provides GORM database for dependency injection
func ProvideDB() fx.Option {
	return fx.Options(
		fx.Provide(NewGormDB),
		fx.Invoke(RegisterGormLifecycle),
	)
}

// Module exports the database module
var Module = fx.Module("database",
	fx.Provide(NewGormDB),
	fx.Provide(NewRedisClient),
	fx.Invoke(RegisterGormLifecycle),
	fx.Invoke(RegisterRedisLifecycle),
)

// GetDB returns the GORM database instance (for health checks and utilities)
var globalDB *gorm.DB

func SetGlobalDB(db *gorm.DB) {
	globalDB = db
}

func GetDB() *gorm.DB {
	return globalDB
}

// WithContext returns a new DB with context
func WithContext(ctx context.Context) *gorm.DB {
	if globalDB == nil {
		logger.Error("database not initialized")
		return nil
	}
	return globalDB.WithContext(ctx)
}
