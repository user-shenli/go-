package repository

import (
	"gorm.io/gorm"
)

// Repository 统一仓库
type Repository struct {
	*TaskRepository
}

// NewRepository 创建仓库
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		TaskRepository: NewTaskRepository(db),
	}
}
