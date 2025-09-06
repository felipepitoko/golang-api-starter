package infrastructure

import (
	"context"
	"fmt"
	"log"
	"os"

	// Importe o driver do banco de dados.
	// O sublinhado evita o erro de "import not used".
	"github.com/jackc/pgx/v4"  // O driver do PostgreSQL
	"github.com/joho/godotenv" // Para ler o arquivo .env
)

// NewDBConnection estabelece e retorna uma nova conexão com o banco de dados.
// Este é o único local na sua aplicação que sabe como se conectar ao PostgreSQL.
func NewDBConnection() (*pgx.Conn, error) {
	log.Println("Conectando ao banco de dados...")

	// Tenta carregar .env se existir (opcional em containers)
	envPaths := []string{".env", "../.env", "../../.env"}
	envLoaded := false
	for _, path := range envPaths {
		if err := godotenv.Load(path); err == nil {
			envLoaded = true
			log.Printf("Arquivo .env carregado: %s", path)
			break
		}
	}
	if !envLoaded {
		log.Println("Nenhum arquivo .env encontrado, usando variáveis de ambiente do sistema")
	}

	// Usa as variáveis de ambiente para criar a string de conexão
	databaseURL := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnv("POSTGRES_HOST", "localhost"),
		getEnv("POSTGRES_PORT", "5432"),
		getEnv("POSTGRES_USER", "postgres"),
		getEnv("POSTGRES_PASSWORD", "123"),
		getEnv("POSTGRES_DB", "postgres"),
	)

	if os.Getenv("POSTGRES_PASSWORD") == "" {
		return nil, fmt.Errorf("POSTGRES_PASSWORD é obrigatório")
	}

	// Tenta conectar ao banco de dados
	dbConn, err := pgx.Connect(context.Background(), databaseURL)
	if err != nil {
		return nil, fmt.Errorf("falha na conexão com o banco de dados: %w", err)
	}

	// Testa a conexão
	err = dbConn.Ping(context.Background())
	if err != nil {
		dbConn.Close(context.Background())
		return nil, fmt.Errorf("falha ao fazer ping no banco: %w", err)
	}

	log.Println("Conexão com o banco de dados estabelecida com sucesso!")
	return dbConn, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}