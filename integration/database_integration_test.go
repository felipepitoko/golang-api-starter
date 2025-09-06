package integration

import (
	"context"
	"os"
	"testing"

	"my-first-go-server/infrastructure"
)

func TestMain(m *testing.M) {
	// Setup: Configurar ambiente de teste
	setupTestEnvironment()
	
	// Run tests
	code := m.Run()
	
	// Teardown: Limpar após testes
	teardownTestEnvironment()
	
	os.Exit(code)
}

func setupTestEnvironment() {
	// Configurar variáveis de ambiente para teste
	os.Setenv("POSTGRES_HOST", "localhost")
	os.Setenv("POSTGRES_PORT", "5433") // Porta diferente para teste
	os.Setenv("POSTGRES_USER", "test_user")
	os.Setenv("POSTGRES_PASSWORD", "test_password")
	os.Setenv("POSTGRES_DB", "test_db")
}

func teardownTestEnvironment() {
	// Limpar dados de teste se necessário
}

func TestDatabaseConnection(t *testing.T) {
	db, err := infrastructure.NewDBConnection()
	if err != nil {
		t.Fatalf("Falha na conexão: %v", err)
	}
	defer db.Close(context.Background())

	// Teste real com banco
	err = db.Ping(context.Background())
	if err != nil {
		t.Fatalf("Falha no ping: %v", err)
	}

	// Teste de operação real
	_, err = db.Exec(context.Background(), "SELECT 1")
	if err != nil {
		t.Fatalf("Falha na query: %v", err)
	}
}

func TestDatabaseOperations(t *testing.T) {
	db, err := infrastructure.NewDBConnection()
	if err != nil {
		t.Fatalf("Falha na conexão: %v", err)
	}
	defer db.Close(context.Background())

	// Criar tabela de teste
	_, err = db.Exec(context.Background(), `
		CREATE TABLE IF NOT EXISTS test_users (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			email VARCHAR(100) UNIQUE NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("Falha ao criar tabela: %v", err)
	}

	// Inserir dados
	_, err = db.Exec(context.Background(), 
		"INSERT INTO test_users (name, email) VALUES ($1, $2)",
		"João", "joao@test.com")
	if err != nil {
		t.Fatalf("Falha ao inserir: %v", err)
	}

	// Verificar dados
	var count int
	err = db.QueryRow(context.Background(), 
		"SELECT COUNT(*) FROM test_users WHERE email = $1", 
		"joao@test.com").Scan(&count)
	if err != nil {
		t.Fatalf("Falha na consulta: %v", err)
	}

	if count != 1 {
		t.Errorf("Esperava 1 usuário, encontrou %d", count)
	}

	// Limpar dados de teste
	_, err = db.Exec(context.Background(), "DROP TABLE test_users")
	if err != nil {
		t.Logf("Aviso: Falha ao limpar tabela: %v", err)
	}
}