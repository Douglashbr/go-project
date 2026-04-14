package database

import (
	"gorm.io/gorm"
	"main.go/app/model"
)

type Migration struct {
	db *gorm.DB
}

func NewMigration(db *gorm.DB) *Migration {
	return &Migration{
		db: db,
	}
}

func (m *Migration) Run() {
	m.db.AutoMigrate(&model.User{})
}
