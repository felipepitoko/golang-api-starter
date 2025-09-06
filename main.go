package main

import (
	"context"       // Para contexto de request
	"encoding/json" // Para serializar JSON
	"fmt"
	"log"
	"net/http"
	"os"   // Para acessar variáveis de ambiente
	"time" // Para tipos de dados de tempo

	"my-first-go-server/models"

	"github.com/jackc/pgx/v4"  // O driver do PostgreSQL
	"github.com/joho/godotenv" // Para ler o arquivo .env
)

var db *pgx.Conn // Variável global para a conexão com o banco de dados

func main() {
	// Carrega as variáveis de ambiente do arquivo .env
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar o arquivo .env: %s", err)
	}

	// Usa as variáveis de ambiente para criar a string de conexão
	databaseURL := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("POSTGRES_HOST"),
		os.Getenv("POSTGRES_PORT"),
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"),
	)

	// Tenta conectar ao banco de dados
	dbConn, err := pgx.Connect(context.Background(), databaseURL)
	if err != nil {
		log.Fatalf("Falha na conexão com o banco de dados: %s", err)
	}

	defer dbConn.Close(context.Background())
	db = dbConn

	log.Println("Conexão com o PostgreSQL estabelecida com sucesso!")

	// Define a porta do servidor
	const port = ":8081"

	// Rota para buscar todos os usuários
	http.HandleFunc("/users", getUsersHandler)
	http.HandleFunc("/bananas", getBananas)

	log.Printf("Iniciando servidor em http://localhost%s", port)

	// Inicia o servidor HTTP
	log.Fatal(http.ListenAndServe(port, nil))
}

func getBananas(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var bananas []models.Banana

	bananas = append(bananas, models.Banana{BananaID: 1, BananaDesc: "Banana Prata", CreatedAt: time.Now()})
	json.NewEncoder(w).Encode(bananas)
}

// Handler para a rota /users
func getUsersHandler(w http.ResponseWriter, r *http.Request) {
	// Define o cabeçalho Content-Type para JSON
	w.Header().Set("Content-Type", "application/json")

	rows, err := db.Query(context.Background(), "SELECT user_id, username, user_pwd, created_at FROM users")
	if err != nil {
		http.Error(w, "Erro ao buscar usuários: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		// Mapeia os dados da linha para a struct User
		if err := rows.Scan(&user.ID, &user.Nome, &user.Nome, &user.CreatedAt); err != nil {
			http.Error(w, "Erro ao ler linha: "+err.Error(), http.StatusInternalServerError)
			return
		}
		users = append(users, user)
	}

	// Serializa a lista de usuários para JSON
	json.NewEncoder(w).Encode(users)
}

