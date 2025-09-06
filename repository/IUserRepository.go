package repository

import (
	"context"
	"my-first-go-server/models"
)

// UserRepository define o contrato para as operações de persistência de User.
// A interface desacopla a lógica de negócio da camada de dados.
type UserRepository interface {
	// CreateUser persiste um novo usuário no banco de dados.
	CreateUser(ctx context.Context, user *models.User) error

	// GetUserByID recupera um usuário pelo seu ID.
	GetUserByID(ctx context.Context, id int) (*models.User, error)
}
