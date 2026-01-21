package seeders

import "gorm.io/gorm"

type Registry struct {
	db *gorm.DB
}

// Run implements [ISeederRegistry].
func (r *Registry) Run() {
	RunRoleSeeder(r.db)
	RunUserSeeder(r.db)
}

type ISeederRegistry interface {
	Run()
}

func NewSeederRegistry(db *gorm.DB) ISeederRegistry {
	return &Registry{db: db}
}
