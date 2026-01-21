package services

import (
	"user-service/repositories"
	services "user-service/services/users"
)

type IServiceRegistry interface {
	GetUser() services.IUserService
}

type Registry struct {
	repository repositories.IRepositoryRegistry
}

// GetUser implements [IServiceRegistry].
func (r *Registry) GetUser() services.IUserService {
	return services.NewUserService(r.repository)
}

func NewServiceRegistry(repository repositories.IRepositoryRegistry) IServiceRegistry {
	return &Registry{repository: repository}
}
