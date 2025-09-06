package repository

import (
	"context"
	"database/sql"
	"fmt"
	"my-first-go-server/models"
)

// postgresUserRepository é a implementação da interface UserRepository
// para um banco de dados PostgreSQL.
type postgresUserRepository struct {
	db *sql.DB
}

// NewPostgresUserRepository cria e retorna uma nova instância de postgresUserRepository.
// Ele injeta a dependência do banco de dados (db).
func NewPostgresUserRepository(db *sql.DB) UserRepository {
	return &postgresUserRepository{db: db}
}

// CreateUser implementa o método da interface.
func (r *postgresUserRepository) CreateUser(ctx context.Context, user *models.User) error {
	// Lógica de inserção no banco de dados.
	// Por exemplo:
	query := `INSERT INTO users (id, name, email, created_at) VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, query, user.ID, user.Nome, user.Email, user.CreatedAt)
	if err != nil {
		return fmt.Errorf("falha ao criar usuário: %w", err)
	}
	return nil
}

// GetUserByID implementa o método da interface.
func (r *postgresUserRepository) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	// Lógica de busca no banco de dados.
	// Por exemplo:
	var user models.User
	query := `SELECT id, name, email, created_at FROM users WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	err := row.Scan(&user.ID, &user.Nome, &user.Email, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("usuário não encontrado: %w", err)
		}
		return nil, fmt.Errorf("falha ao buscar usuário: %w", err)
	}
	return &user, nil
}
