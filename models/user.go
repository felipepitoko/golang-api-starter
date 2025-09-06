package models

import (
	"time"
)

// User representa a estrutura de um usuário no sistema.
// É uma representação do nosso "modelo" de dados.
type User struct {
	ID        int
	Nome      string
	Email     string
	CreatedAt time.Time
}
