package store

import (
	"errors"
	"time"

	"example.com/ginapp/internal/models"
	"example.com/ginapp/internal/logger"

	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// UserStore defines operations handlers expect from a persistence layer.
// This allows easy swapping of implementations for tests or other DBs.

type UserStore interface {
	GetAll(q string) ([]models.User, error)
	Create(u *models.User) error
	GetByID(id string) (*models.User, error)
	Update(u *models.User) error
	Delete(id string) error
	Close() error
}

// Store is a GORM-backed implementation.
type Store struct {
	db *gorm.DB
}

// NewSQListe opens/initializes a sqlite DB at path and runs migration.
func NewSQLite(path string) (*Store, error) {
	// Use silent logger by default to keep test output clean; tune as needed.
	gdb, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		logger.Get().Error("failed to open sqlite", zap.Error(err))
		return nil, err
	}
	// Run migrations.
	if err := gdb.AutoMigrate(&models.User{}); err != nil {
		logger.Get().Error("failed to migrate user table", zap.Error(err))
		return nil, err
	}
	logger.Get().Info("sqlite db initialized", zap.String("path", path))
	return &Store{db: gdb}, nil
}

func (s *Store) Close() error {
	// GORM uses DB/SQL under the hood; get sql DB to close
	sqlDB, err := s.db.DB()
	if err != nil {
		logger.Get().Error("failed to get sql db", zap.Error(err))
		return err
	}
	err = sqlDB.Close()
	if err != nil {
		logger.Get().Error("failed to close db", zap.Error(err))
		return err
	}
	logger.Get().Info("db closed")
	return nil
}

func (s *Store) GetAll(q string) ([]models.User, error) {
	var users []models.User
	query := s.db
	if q != "" {
		query = query.Where("name = ?", q)
	}
	if err := query.Find(&users).Error; err != nil {
		logger.Get().Error("failed to get users", zap.Error(err))
		return nil, err
	}
	logger.Get().Info("users fetched", zap.Any("users", users))
	return users, nil
}

func (s *Store) Create(u *models.User) error {
	if u == nil || u.ID == "" {
		logger.Get().Warn("invalid user for create")
		return errors.New("invalid user")
	}
	// ensure timestamps are set by GORM
	u.CreatedAt = time.Time{}
	u.UpdatedAt = time.Time{}
	err := s.db.Create(u).Error
	if err != nil {
		logger.Get().Error("failed to create user", zap.Error(err), zap.Any("user", u))
		return err
	}
	logger.Get().Info("user created", zap.Any("user", u))
	return nil
}

func (s *Store) GetByID(id string) (*models.User, error) {
	var u models.User
	err := s.db.First(&u, "id = ?", id).Error
	if err != nil {
		logger.Get().Error("failed to get user by id", zap.Error(err), zap.String("id", id))
		return nil, err
	}
	logger.Get().Info("user fetched by id", zap.Any("user", u))
	return &u, nil
}

func (s *Store) Update(u *models.User) error {
	if u == nil || u.ID == "" {
		logger.Get().Warn("invalid user for update")
		return errors.New("invalid user")
	}
	err := s.db.Model(&models.User{}).Where("id = ?", u.ID).Updates(u).Error
	if err != nil {
		logger.Get().Error("failed to update user", zap.Error(err), zap.Any("user", u))
		return err
	}
	logger.Get().Info("user updated", zap.Any("user", u))
	return nil
}

func (s *Store) Delete(id string) error {
	err := s.db.Delete(&models.User{}, "id = ?", id).Error
	if err != nil {
		logger.Get().Error("failed to delete user", zap.Error(err), zap.String("id", id))
		return err
	}
	logger.Get().Info("user deleted", zap.String("id", id))
	return nil
}
