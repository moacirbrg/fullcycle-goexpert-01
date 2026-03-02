package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const (
	_apiURL      = "https://economia.awesomeapi.com.br/json/last/USD-BRL"
	_apiTimeout  = 200 * time.Millisecond
	_dbTimeout   = 10 * time.Millisecond
	_defaultPort = "8080"
)

func getPort() string {
	if port := os.Getenv("SERVER_PORT"); port != "" {
		return port
	}
	return _defaultPort
}

type ExchangeRate struct {
	USDBRL struct {
		Code       string `json:"code"`
		Codein     string `json:"codein"`
		Name       string `json:"name"`
		High       string `json:"high"`
		Low        string `json:"low"`
		VarBid     string `json:"varBid"`
		PctChange  string `json:"pctChange"`
		Bid        string `json:"bid"`
		Ask        string `json:"ask"`
		Timestamp  string `json:"timestamp"`
		CreateDate string `json:"create_date"`
	} `json:"USDBRL"`
}

type QuoteResponse struct {
	Bid string `json:"bid"`
}

func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./cotacoes.db")
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS cotacoes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			bid TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func fetchExchangeRate(ctx context.Context) (*ExchangeRate, error) {
	ctx, cancel := context.WithTimeout(ctx, _apiTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, _apiURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var rate ExchangeRate
	if err := json.NewDecoder(resp.Body).Decode(&rate); err != nil {
		return nil, err
	}

	return &rate, nil
}

func persistQuote(ctx context.Context, db *sql.DB, bid string) error {
	ctx, cancel := context.WithTimeout(ctx, _dbTimeout)
	defer cancel()

	_, err := db.ExecContext(ctx, "INSERT INTO cotacoes (bid) VALUES (?)", bid)
	return err
}

func handleQuote(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rate, err := fetchExchangeRate(r.Context())
		if err != nil {
			log.Printf("erro ao buscar cotação da API: %v", err)
			http.Error(w, "erro ao buscar cotação", http.StatusInternalServerError)
			return
		}

		bid := rate.USDBRL.Bid

		if err := persistQuote(r.Context(), db, bid); err != nil {
			log.Printf("erro ao persistir cotação no banco: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(QuoteResponse{Bid: bid}); err != nil {
			log.Printf("erro ao codificar resposta JSON: %v", err)
		}
	}
}

func run() error {
	db, err := initDB()
	if err != nil {
		return err
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/cotacao", handleQuote(db))

	port := getPort()
	log.Printf("Servidor iniciado na porta %s", port)
	return http.ListenAndServe(fmt.Sprintf(":%s", port), mux)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
