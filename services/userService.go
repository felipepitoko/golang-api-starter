package service

import (
	"context"
	"fmt"
	"my-first-go-server/models"
	"my-first-go-server/repository" // Importamos o pacote do repositório
)

// UserService lida com a lógica de negócio relacionada a usuários.
type UserService struct {
	userRepo repository.UserRepository // O serviço depende da interface, não da implementação concreta.
}

// NewUserService cria e retorna uma nova instância do serviço.
// A interface do repositório é injetada aqui.
func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{userRepo: repo}
}

// RegisterUser lida com o registro de um novo usuário.
// Ele usa a interface do repositório para persistir os dados.
func (s *UserService) RegisterUser(ctx context.Context, name, email string) (*models.User, error) {
	// Aqui vai a lógica de negócio, como validação de dados, etc.
	if name == "" || email == "" {
		return nil, fmt.Errorf("nome e email são obrigatórios")
	}

	user := &models.User{
		Nome:  name,
		Email: email,
	}

	// Chama o método da interface do repositório.
	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("falha ao registrar usuário: %w", err)
	}

	return user, nil
}
