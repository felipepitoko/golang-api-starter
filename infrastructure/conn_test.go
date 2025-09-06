package infrastructure

import (
	"context"
	"log"
	"testing"
)

// TestNewDBConnection is a unit test to verify that the database
// connection function works correctly.
func TestNewDBConnection(t *testing.T) {
	dbConn, err := NewDBConnection()
	if err != nil {
		// Se houver um erro, o t.Fatalf marca o teste como falho e encerra a execução.
		// A mensagem de erro é formatada e exibida.
		t.Fatalf("Falha ao conectar ao banco de dados: %v", err)
	}

	// O 'defer' garante que a conexão será fechada após o teste,
	// independentemente do resultado. Isso é crucial para liberar recursos.
	defer dbConn.Close(context.Background())

	// Testa se a conexão está realmente funcionando
	err = dbConn.Ping(context.Background())
	if err != nil {
		t.Fatalf("Falha ao fazer ping no banco: %v", err)
	}

	log.Println("Conexão bem-sucedida! O teste passou.")
}